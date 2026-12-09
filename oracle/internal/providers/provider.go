package providers

import (
	"context"
	"fmt"
	"os"
	"sort"
)

type Quote struct {
	Price     float64
	Timestamp int64
}

type Provider interface {
	Name() string
	Env() []string
	FetchPrices(ctx context.Context, symbols []string) (map[string]Quote, error)
}

var registry = map[string]Provider{}

func Register(p Provider) {
	if _, dup := registry[p.Name()]; dup {
		panic("provider registered twice: " + p.Name())
	}
	registry[p.Name()] = p
}

func Get(name string) (Provider, bool) {
	p, ok := registry[name]
	return p, ok
}

func Names() []string {
	out := make([]string, 0, len(registry))

	for n := range registry {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func CheckEnv() []string {
	var missing []string
	for _, p := range registry {
		for _, e := range p.Env() {
			if os.Getenv(e) == "" {
				missing = append(missing, fmt.Sprintf("%s: %s", p.Name(), e))
			}
		}
	}

	sort.Strings(missing)
	return missing
}
