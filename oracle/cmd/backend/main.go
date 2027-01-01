// vdi-explorer-backend serves the data behind the VDI Explorer website: it polls the
// operators' public APIs, verifies every certificate against the operator set, stores the
// verified history, and answers /api/v2/*.
//
//	go run ./cmd/backend -operator-set operator_set.json -listen :8090
//
// Its only secret is the optional Telegram bot token (feed proposals); it holds no signing keys.
// Every status it reports is measured;
// what it cannot observe is "Unknown".
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attestv2"
	"github.com/QwaQ-dev/vdi_aztec/internal/explorer"
	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
	"github.com/joho/godotenv"
)

func main() {
	if values, err := godotenv.Read(".env"); err == nil {
		for _, k := range []string{"VDI_V2_NETWORK_DESCRIPTOR", "VDI_TELEGRAM_BOT_TOKEN", "VDI_TELEGRAM_CHAT_ID"} {
			if _, ok := os.LookupEnv(k); !ok {
				os.Setenv(k, values[k])
			}
		}
	}
	var (
		setPath     = flag.String("operator-set", "operator_set.json", "operator set registry (public keys and URLs)")
		v2Network   = flag.String("v2-network-descriptor", os.Getenv("VDI_V2_NETWORK_DESCRIPTOR"), "canonical V2 network descriptor; must exactly match every V2 operator")
		listen      = flag.String("listen", ":8090", "address of the Explorer API")
		dbPath      = flag.String("db", "explorer.db", "SQLite file for verified history and heartbeats")
		pollEvery   = flag.Duration("poll", 10*time.Second, "how often operators are polled")
		nodeTimeout = flag.Duration("node-timeout", 2*time.Second, "per-request timeout towards an operator")
		tick        = flag.Duration("tick", 5*time.Minute, "slot length, used until an operator reports its own")
		cors        = flag.String("cors-origin", "*", "allowed browser origin (set the site's origin in production)")
		retention   = flag.Duration("retention", 30*24*time.Hour, "how long certificates are kept (0 = forever)")
		static      = flag.String("static", "", "directory with the built frontend (empty = API only)")
		trustProxy  = flag.Bool("trust-proxy", false, "take client IPs from X-Forwarded-For (only behind a reverse proxy)")
	)
	flag.Parse()
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	die := func(msg string, err error) {
		log.Error(msg, "err", err)
		os.Exit(1)
	}

	set, err := quorum.LoadSet(*setPath)
	if err != nil {
		die("operator set", err)
	}
	var v2Set *attestv2.OperatorSet
	if strings.TrimSpace(*v2Network) != "" {
		networkID, err := attestv2.NetworkID(*v2Network)
		if err != nil {
			die("V2 network descriptor", err)
		}
		operators := set.Operators()
		vs := &attestv2.OperatorSet{ID: set.ID, NetworkID: networkID, Threshold: uint16(set.Threshold), AllowedSuites: []uint8{attestv2.SuiteGrumpkin}}
		for _, op := range operators {
			vs.Operators = append(vs.Operators, attestv2.Operator{PublicKey: op.PK})
		}
		if err := vs.Validate(); err != nil {
			die("V2 operator set", err)
		}
		v2Set = vs
	}
	st, err := explorer.OpenStore(*dbPath)
	if err != nil {
		die("database", err)
	}
	defer st.Close()
	p, err := explorer.NewPoller(explorer.Config{
		Set: set, V2Set: v2Set, Store: st, PollEvery: *pollEvery, NodeTimeout: *nodeTimeout, Tick: *tick,
		Retention: *retention, Log: log,
	})
	if err != nil {
		die("poller", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go p.Run(ctx)

	handler := explorer.NewAPI(p, *cors, explorer.TrustProxy(*trustProxy))

	// Secrets come from the environment, never from flags or the frontend.
	tg := &explorer.Telegram{Token: os.Getenv("VDI_TELEGRAM_BOT_TOKEN"), ChatID: os.Getenv("VDI_TELEGRAM_CHAT_ID")}
	if tg.Token != "" && tg.ChatID != "" {
		go explorer.RunNotifier(ctx, st, tg, 15*time.Second, log)
	} else {
		log.Warn("Telegram is not configured: proposals are saved, notifications stay queued")
	}
	if *static != "" {
		mux := http.NewServeMux()
		mux.Handle("/api/", handler)
		mux.Handle("/v2/", handler)
		mux.Handle("/health", handler)
		mux.Handle("/", http.FileServer(http.Dir(*static)))
		handler = mux
	}

	srv := &http.Server{
		Addr: *listen, Handler: handler,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second,
	}
	go func() {
		log.Info("explorer api listening", "addr", *listen, "operators", set.Size(), "threshold", set.Threshold, "set", set.ID, "v2_enabled", v2Set != nil)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			die("http server", err)
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdown)
}
