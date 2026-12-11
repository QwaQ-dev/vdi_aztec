package env

import (
	"log"
	"os"
	"time"
)

func EnvOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func EnvDuration(key string, def time.Duration) time.Duration {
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
