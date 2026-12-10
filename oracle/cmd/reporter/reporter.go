package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/aggregator"
	"github.com/QwaQ-dev/vdi_aztec/internal/config"
	"github.com/QwaQ-dev/vdi_aztec/internal/providers"
	"github.com/QwaQ-dev/vdi_aztec/internal/signer"
	"github.com/joho/godotenv"
)

func main() {
	log.Println("Starting VDI...")

	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf("Failed to load .env: %v", err)
	}

	if missing := providers.CheckEnv(); len(missing) > 0 {
		for _, m := range missing {
			log.Printf("missing key: %s", m)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	log.Println("Collecting quotes...")

	quotes, errs := aggregator.Collect(ctx, config.Feeds)

	for name, err := range errs {
		log.Printf("provider %s failed: %v", name, err)
	}

	now := time.Now()

	sk, err := signer.ParseSecretKey(os.Getenv("VDI_OPERATOR_SK"))
	if err != nil {
		log.Fatalf("operator key: %v", err)
	}

	sg, err := signer.New(signer.Config{SecretKey: sk, OperatorSetID: 1, TTL: 15 * time.Minute})
	if err != nil {
		log.Fatalf("signer: %v", err)
	}

	for _, f := range config.Feeds {
		r := aggregator.Aggregate(f, quotes[f.ID], now)

		fmt.Printf(
			"%-10s %-22s %12.4f spread=%.3f%% used=%v\n",
			r.FeedID,
			r.Status,
			r.Price,
			r.SpreadPct,
			r.Used,
		)

		if r.Status != aggregator.OK {
			continue
		}

		att, err := sg.Sign(f, r, now)
		if err != nil {
			log.Printf("sign: %s: %v", f.ID, err)
			continue
		}

		out, _ := json.Marshal(att)
		fmt.Println(string(out))
	}

	log.Println("VDI finished.")
}
