package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/aggregator"
	"github.com/QwaQ-dev/vdi_aztec/internal/config"
	"github.com/QwaQ-dev/vdi_aztec/internal/providers"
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
	}

	log.Println("VDI finished.")
}
