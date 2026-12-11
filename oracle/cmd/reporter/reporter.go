package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/aggregator"
	"github.com/QwaQ-dev/vdi_aztec/internal/config"
	"github.com/QwaQ-dev/vdi_aztec/internal/providers"
	"github.com/QwaQ-dev/vdi_aztec/internal/signer"
	"github.com/QwaQ-dev/vdi_aztec/internal/store"
	"github.com/joho/godotenv"
)

const (
	attestationTTL = 15 * time.Minute
	collectTimeout = 15 * time.Second
)

func main() {
	once := flag.Bool("once", false, "run a single pass and exit")
	flag.Parse()

	log.Println("Starting VDI...")

	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf("Failed to load .env: %v", err)
	}

	if missing := providers.CheckEnv(); len(missing) > 0 {
		for _, m := range missing {
			log.Printf("missing key: %s", m)
		}
	}

	dbPath := envOr("VDI_DB", "vdi.db")
	tick := envDuration("VDI_TICK", 5*time.Minute)

	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	defer st.Close()

	sk, err := signer.ParseSecretKey(os.Getenv("VDI_OPERATOR_SK"))
	if err != nil {
		log.Fatalf("opertator key: %v", err)
	}

	sg, err := signer.New(signer.Config{
		SecretKey:     sk,
		OperatorSetID: 1,
		TTL:           attestationTTL,
		Rounds:        st,
	})

	if err != nil {
		log.Fatalf("signer: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	runOnce(ctx, st, sg)

	if *once {
		log.Println("VDI finished")
		return
	}

	log.Printf("running every %s, db=%s", tick, dbPath)

	t := time.NewTicker(tick)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("VDI stopped")
		case <-t.C:
			runOnce(ctx, st, sg)
		}
	}
}

// runOnce collects prices and signs and stores one fresh attestation per feed.
//
// Every pass publishes: the API always serves the latest stored attestation, and it is
// only useful while it is valid (TTL), so we do not skip passes on "price did not move".
func runOnce(ctx context.Context, st *store.Store, sg *signer.Signer) {
	cctx, cancel := context.WithTimeout(ctx, collectTimeout)
	defer cancel()

	quotes, errs := aggregator.Collect(cctx, config.Feeds)
	for name, err := range errs {
		log.Printf("provider: %s failed: %s", name, err)
	}

	now := time.Now()

	for _, f := range config.Feeds {
		r := aggregator.Aggregate(f, quotes[f.ID], now)

		if r.Status != aggregator.OK {
			log.Printf("%s: skipped, status=%s", f.ID, r.Status)
			continue
		}

		att, err := sg.Sign(f, r, now)
		if err != nil {
			log.Printf("%s: sign: %v", f.ID, err)
			continue
		}

		log.Printf("%s: round=%d price=%.4f spread=%.3f%% sources=%v saved",
			f.ID, att.RoundID, r.Price, r.SpreadPct, r.Used)
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envDuration(key string, def time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < time.Second {
		log.Fatalf("%s: bad duration %q (use e.g. 5m, 90s)", key, v)
	}
	return d
}
