package aggregator

import (
	"context"
	"fmt"
	"sync"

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

			q, err := p.FetchPrices(ctx, syms)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				errs[name] = err
				return
			}
			got[name] = q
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
