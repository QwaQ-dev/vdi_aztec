package aggregator

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/config"
	"github.com/QwaQ-dev/vdi_aztec/internal/providers"
)

type Labeled struct {
	Provider string
	providers.Quote
}

func Collect(ctx context.Context, feeds []config.Feed) (map[string][]Labeled, map[string]error) {
	bySrc := map[string][]string{}
	for _, f := range feeds {
		for prov, sym := range f.Sources {
			bySrc[prov] = append(bySrc[prov], sym)
		}
	}
	// A provider receives each symbol only once even when multiple feed IDs
	// reference it. Stable ordering makes requests and diagnostics reproducible.
	for provider, symbols := range bySrc {
		seen := make(map[string]struct{}, len(symbols))
		unique := make([]string, 0, len(symbols))
		for _, symbol := range symbols {
			if _, ok := seen[symbol]; ok {
				continue
			}
			seen[symbol] = struct{}{}
			unique = append(unique, symbol)
		}
		sort.Strings(unique)
		bySrc[provider] = unique
	}

	var (
		mu   sync.Mutex
		wg   sync.WaitGroup
		got  = map[string]map[string]providers.Quote{}
		errs = map[string]error{}
	)

	for name, syms := range bySrc {
		wg.Add(1)
		go func() {
			defer wg.Done()

			p, ok := providers.Get(name)
			if !ok {
				mu.Lock()
				errs[name] = fmt.Errorf("provider %q is not registered", name)
				mu.Unlock()
				return
			}

			started := time.Now()
			slog.Debug("provider collection started", "provider", name, "requested_symbols", len(syms), "symbols", syms)
			q, err := p.FetchPrices(ctx, syms)
			if err == nil && len(q) == 0 {
				err = fmt.Errorf("provider returned no quotes for %d requested symbols", len(syms))
			}
			missing := make([]string, 0)
			for _, symbol := range syms {
				if _, ok := q[symbol]; !ok {
					missing = append(missing, symbol)
				}
			}
			if err != nil {
				slog.Warn("provider collection completed with errors", "provider", name, "requested", len(syms), "returned", len(q), "missing", missing, "duration", time.Since(started), "error", err)
			} else {
				slog.Debug("provider collection completed", "provider", name, "requested", len(syms), "returned", len(q), "missing", missing, "duration", time.Since(started))
			}

			mu.Lock()
			defer mu.Unlock()

			recordProviderResult(got, errs, name, q, err)
		}()
	}

	wg.Wait()

	out := map[string][]Labeled{}
	for _, f := range feeds {
		for prov, sym := range f.Sources {
			if q, ok := got[prov][sym]; ok {
				out[f.ID] = append(out[f.ID], Labeled{Provider: prov, Quote: q})
			}
		}
	}

	return out, errs
}

// recordProviderResult retains partial quotes even when the provider also
// reports failures for other requested symbols.
func recordProviderResult(
	got map[string]map[string]providers.Quote,
	errs map[string]error,
	name string,
	quotes map[string]providers.Quote,
	err error,
) {
	if len(quotes) > 0 {
		got[name] = quotes
	}
	if err != nil {
		errs[name] = err
	}
}
