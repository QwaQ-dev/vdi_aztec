// vdi-node is a V2-only operator. It exposes only the V2 typed-feed API and
// runs the V2 scheduler.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attestv2"
	"github.com/QwaQ-dev/vdi_aztec/internal/config"
	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
	"github.com/QwaQ-dev/vdi_aztec/internal/signer"
	"github.com/QwaQ-dev/vdi_aztec/internal/store"
	"github.com/QwaQ-dev/vdi_aztec/internal/typedfeeds"
	"github.com/joho/godotenv"

	_ "github.com/QwaQ-dev/vdi_aztec/internal/providers"
)

func main() {
	if err := godotenv.Load(".env"); err != nil && !os.IsNotExist(err) {
		fmt.Fprintln(os.Stderr, "invalid .env file")
		os.Exit(1)
	}
	if len(os.Args) == 2 && os.Args[1] == "-altare-init" {
		if err := prepareAltare(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	defaultNetwork := os.Getenv("VDI_V2_NETWORK_DESCRIPTOR")

	socket := flag.String("signer-socket", os.Getenv("VDI_SIGNER_SOCKET"), "Unix socket for the V2 signing service")
	reference := flag.Bool("local-reference-signer", false, "use the test-only in-process signer")
	feedsPath := flag.String("feeds", "feeds.yaml", "V2 feed registry YAML")
	id := flag.Uint("id", 0, "operator ID in operator_set.json")
	setPath := flag.String("set", "operator_set.json", "operator registry with peer URLs and public keys")
	network := flag.String("network-descriptor", defaultNetwork, "canonical V2 network descriptor; identical on all operators")
	listen := flag.String("listen", ":8081", "V2 operator API address")
	dbPath := flag.String("db", "vdi-v2.sqlite", "SQLite database for V2 certificates and anti-equivocation")
	ttl := flag.Duration("ttl", 40*time.Minute, "V2 attestation lifetime")
	maxAge := flag.Duration("max-age", 6*time.Minute, "maximum observation age accepted for signing")
	tick := flag.Duration("tick", time.Minute, "V2 round slot length")
	peerTimeout := flag.Duration("peer-timeout", 8*time.Second, "per-operator signature request timeout")
	flag.Parse()

	var level slog.LevelVar
	level.Set(slog.LevelInfo)
	switch strings.ToLower(strings.TrimSpace(os.Getenv("VDI_LOG_LEVEL"))) {
	case "debug":
		level.Set(slog.LevelDebug)
	case "warn", "warning":
		level.Set(slog.LevelWarn)
	case "error":
		level.Set(slog.LevelError)
	case "", "info":
	default:
		fmt.Fprintf(os.Stderr, "unknown VDI_LOG_LEVEL=%q; using info\n", os.Getenv("VDI_LOG_LEVEL"))
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: &level}))
	slog.SetDefault(log)
	fail := func(message string, err error) {
		log.Error(message, "error", err)
		os.Exit(1)
	}
	if *id == 0 || *id > 255 {
		fail("invalid operator id", errors.New("-id must be in 1..255"))
	}
	if *reference && *network == "" {
		*network = `{"ecosystem":"aztec","network":"testnet","deployment":"vdi-test"}`
	}
	if strings.TrimSpace(*network) == "" {
		fail("missing V2 network descriptor", errors.New("set -network-descriptor or VDI_V2_NETWORK_DESCRIPTOR"))
	}

	var secret *big.Int
	var externalSign func(context.Context, *big.Int) (attestv2.Signature, error)
	if *reference && *socket == "" {
		var err error
		raw := os.Getenv("VDI_OPERATOR_SK")
		if *setPath == altareSet {
			raw, err = altareKey(int(*id))
			if err != nil {
				fail("load Altare operator key", err)
			}
			for i := 1; i <= 5; i++ {
				os.Unsetenv(fmt.Sprintf("VDI_SK_%d", i))
			}
		}
		secret, err = signer.ParseSecretKey(raw)
		if err != nil {
			fail("load local test key", err)
		}
	} else if !*reference && *socket != "" && os.Getenv("VDI_OPERATOR_SK") == "" {
		externalSign = signer.UnixDigestSigner(*socket)
	} else {
		fail("invalid signer configuration", errors.New("provide -signer-socket without a private key, or use -local-reference-signer for testing only"))
	}
	legacySet, err := quorum.LoadSet(*setPath)
	if err != nil {
		fail("load operator set", err)
	}
	if legacySet.Size() < 3 || legacySet.Threshold < 2 {
		fail("invalid operator set", fmt.Errorf("operator set size=%d threshold=%d", legacySet.Size(), legacySet.Threshold))
	}
	feeds, err := config.LoadFeeds(*feedsPath)
	if err != nil {
		fail("load V2 feeds", err)
	}
	if len(feeds) == 0 {
		fail("empty V2 feed registry", errors.New("at least one enabled feed is required"))
	}

	ops := legacySet.Operators()
	sort.Slice(ops, func(i, j int) bool { return ops[i].ID < ops[j].ID })
	v2Ops := make([]attestv2.Operator, len(ops))
	operatorIDs := make([]uint8, len(ops))
	peers := make([]typedfeeds.Peer, 0, len(ops)-1)
	for i, op := range ops {
		v2Ops[i] = attestv2.Operator{PublicKey: op.PK}
		operatorIDs[i] = op.ID
		if op.ID != uint8(*id) {
			peers = append(peers, typedfeeds.Peer{ID: op.ID, URL: op.URL})
		}
	}
	networkID, err := attestv2.NetworkID(*network)
	if err != nil {
		fail("validate V2 network descriptor", err)
	}
	set := attestv2.OperatorSet{ID: legacySet.ID, NetworkID: networkID, Threshold: uint16(legacySet.Threshold), AllowedSuites: []uint8{attestv2.SuiteGrumpkin}, Operators: v2Ops}

	st, err := store.Open(*dbPath)
	if err != nil {
		fail("open V2 database", err)
	}
	defer st.Close()
	if err := st.InitTyped(); err != nil {
		fail("initialize V2 database", err)
	}

	runtime := &typedfeeds.Runtime{
		OperatorID: uint8(*id), SecretKey: secret, ExternalSign: externalSign, Set: set, OperatorIDs: operatorIDs,
		Peers: peers, NetworkDescriptor: *network, NumericFeeds: feeds,
		TTL: *ttl, MaxAge: *maxAge, Tick: *tick, PeerTimeout: *peerTimeout, Store: st,
	}
	if err := runtime.Validate(); err != nil {
		fail("validate V2 runtime", err)
	}

	srv := &http.Server{Addr: *listen, Handler: runtime.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go runtime.RunScheduler(ctx, func(message string, err error) { log.Error(message, "error", err) })
	go func() {
		log.Info("V2-only operator listening", "addr", *listen, "operator", *id, "operator_set", set.ID, "threshold", set.Threshold, "numeric_feeds", len(feeds), "total_v2_feeds", len(runtime.SchedulerFeeds()))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("V2 HTTP server failed", "error", err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil {
		log.Warn("V2 HTTP shutdown failed", "error", err)
	}
}
