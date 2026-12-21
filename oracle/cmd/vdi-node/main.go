// vdi-node is one operator of the 3-of-5 VDI quorum.
//
//	VDI_OPERATOR_SK=0x... go run ./cmd/vdi-node -id 1 -set operator_set.json -listen :8081 -db node1.db
//
// Every operator runs its own copy with its own key, database and URL (the URL must match
// operator_set.json). Keys come from `go run ./cmd/genkey`; the secret stays in the
// environment, the public key (PUBKEY_X / PUBKEY_Y) goes into operator_set.json.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/QwaQ-dev/vdi_aztec/internal/config"
	"github.com/QwaQ-dev/vdi_aztec/internal/node"
	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
	"github.com/QwaQ-dev/vdi_aztec/internal/signer"
	"github.com/QwaQ-dev/vdi_aztec/internal/store"
)

func main() {
	var (
		id        = flag.Uint("id", 0, "this operator's id in operator_set.json")
		setPath   = flag.String("set", "operator_set.json", "operator set registry")
		listen    = flag.String("listen", ":8081", "address for the operator API (and the public API too, unless -public is set)")
		public    = flag.String("public", "", "separate address for the public read API; if set, -listen serves only /p2p")
		dbPath    = flag.String("db", "vdi-node.db", "SQLite database (one per operator, never shared)")
		tick      = flag.Duration("tick", 5*time.Minute, "slot length; round_id = issued_at / tick")
		ttl       = flag.Duration("ttl", 20*time.Minute, "attestation lifetime (keep >= 4 ticks to survive 2 skipped slots)")
		maxAge    = flag.Duration("max-report-age", 10*time.Minute, "oldest accepted observation")
		skew      = flag.Duration("max-clock-skew", 30*time.Second, "tolerated clock difference between operators")
		deviation = flag.Uint("max-local-deviation-bps", 50, "refuse to sign a value further than this from our own observation")
		cacheTTL  = flag.Duration("source-cache", 20*time.Second, "how long provider quotes are reused across feeds")
	)
	flag.Parse()
	_ = godotenv.Load(".env") // optional

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	fail := func(msg string, err error) {
		log.Error(msg, "err", err)
		os.Exit(1)
	}

	if *id == 0 || *id > 255 {
		fail("flag -id is required (1..255)", errors.New("missing id"))
	}
	sk, err := signer.ParseSecretKey(os.Getenv("VDI_OPERATOR_SK"))
	if err != nil {
		fail("VDI_OPERATOR_SK", err)
	}
	set, err := quorum.LoadSet(*setPath)
	if err != nil {
		fail("operator set", err)
	}
	st, err := store.Open(*dbPath)
	if err != nil {
		fail("database", err)
	}
	defer st.Close()

	var policies []quorum.Policy
	for _, f := range config.Feeds {
		policies = append(policies, quorum.Policy{
			Feed: f.ID, Decimals: uint8(f.Decimals),
			TTL: *ttl, Tick: *tick, MaxReportAge: *maxAge, MaxClockSkew: *skew,
			MaxLocalDeviationBps: uint32(*deviation),
		})
	}

	n, err := node.New(node.Config{
		ID: uint8(*id), SecretKey: sk, Set: set, Store: st,
		Source:   node.NewAggregatorSource(config.Feeds, *cacheTTL),
		Policies: policies, Log: log,
	})
	if err != nil {
		fail("node", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	newServer := func(addr string, h http.Handler) *http.Server {
		return &http.Server{
			Addr: addr, Handler: h,
			ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second,
			IdleTimeout: 60 * time.Second,
		}
	}
	var servers []*http.Server
	if *public == "" {
		servers = append(servers, newServer(*listen, n.FullHandler()))
	} else {
		servers = append(servers, newServer(*listen, n.Handler()), newServer(*public, n.PublicHandler()))
	}
	for _, srv := range servers {
		go func() {
			log.Info("listening", "addr", srv.Addr, "operator", *id, "set", set.ID, "threshold", set.Threshold, "feeds", len(policies))
			if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				fail("http server", err)
			}
		}()
	}

	n.Run(ctx) // blocks until SIGINT / SIGTERM

	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, srv := range servers {
		_ = srv.Shutdown(shutdown)
	}
}
