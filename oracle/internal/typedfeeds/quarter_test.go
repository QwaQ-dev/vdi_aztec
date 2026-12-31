package typedfeeds

import (
	"context"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/aggregator"
	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/attestv2"
	"github.com/QwaQ-dev/vdi_aztec/internal/config"
	"github.com/QwaQ-dev/vdi_aztec/internal/providers"
	"github.com/QwaQ-dev/vdi_aztec/internal/store"
)

// Exercise the actual scheduler, HTTP peers and SQLite on two UTC slots.
// Only upstream observations are fixtures; the drand fixture isn't a BLS test.
func TestQuarterHourAllFeeds(t *testing.T) {
	feeds, err := config.LoadFeeds("../../feeds.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var unix atomic.Int64
	unix.Store(1800000000)
	clock := func() time.Time { return time.Unix(unix.Load(), 0) }
	catalog, err := NewDefaultRegistry(feeds, clock, 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.List()) != 25 {
		t.Fatalf("unexpected catalog: %d", len(catalog.List()))
	}
	cfg := map[string]config.Feed{}
	for _, f := range feeds {
		cfg[f.ID] = f
	}
	registry := NewFeedRegistry()
	for _, def := range catalog.List() {
		err = registry.Register(def, func(context.Context) (V2Value, error) {
			now := clock()
			switch def.Category {
			case CategoryMarket:
				return MarketStatusV2(MarketObservation{FeedID: def.ID, Status: Open, Source: "fixture", ObservedAt: uint64(now.Unix())})
			case CategoryRandom:
				hash, size, prev := DrandQuicknetChainHash, 48, ""
				if def.ID == "DRAND/MAINNET" {
					hash, size, prev = DrandMainnetChainHash, 96, strings.Repeat("00", 96)
				}
				return DrandV2(DrandObservation{FeedID: def.ID, Network: def.ID, ChainHash: hash, Round: uint64(now.Unix() / 30), ObservedAt: uint64(now.Unix() - 10), Verified: true, Source: "fixture", Randomness: strings.Repeat("01", 32), Signature: strings.Repeat("02", size), PreviousSignature: prev}, true)
			default:
				f := cfg[def.ID]
				var quotes []aggregator.Labeled
				for name := range f.Sources {
					quotes = append(quotes, aggregator.Labeled{Provider: name, Quote: providers.Quote{Price: 1.25, Decimal: "1.25", Timestamp: now.Unix()}})
				}
				return aggregateNumeric(f, quotes, nil, now)
			}
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	const network = "quarter-test"
	nid, _ := attestv2.NetworkID(network)
	set := attestv2.OperatorSet{ID: 101, NetworkID: nid, Threshold: 3, AllowedSuites: []uint8{attestv2.SuiteGrumpkin}}
	ids := []uint8{1, 2, 3, 4, 5}
	servers := make([]*httptest.Server, len(ids))
	for i := range ids {
		set.Operators = append(set.Operators, attestv2.Operator{PublicKey: attest.SchnorrPublicKey(big.NewInt(int64(i + 101)))})
		servers[i] = httptest.NewUnstartedServer(http.NotFoundHandler())
	}
	nodes := make([]*Runtime, len(ids))
	for i, id := range ids {
		db, err := store.Open(t.TempDir() + "/state.db")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() })
		if err = db.InitTyped(); err != nil {
			t.Fatal(err)
		}
		n := &Runtime{OperatorID: id, OperatorIDs: ids, SecretKey: big.NewInt(int64(i + 101)), Set: set, NetworkDescriptor: network, Clock: clock, Tick: 15 * time.Minute, TTL: 40 * time.Minute, MaxAge: 6 * time.Minute, Registry: registry, NumericFeeds: feeds, Store: db, PeerTimeout: 25 * time.Second}
		for j, server := range servers {
			if i != j {
				n.Peers = append(n.Peers, Peer{ID: ids[j], URL: "http://" + server.Listener.Addr().String()})
			}
		}
		if err = n.Validate(); err != nil {
			t.Fatal(err)
		}
		nodes[i] = n
		servers[i].Config.Handler = n.Handler()
		servers[i].Start()
		defer servers[i].Close()
	}
	for slot := 0; slot < 2; slot++ {
		unix.Store(1800000000 + int64(slot)*900)
		round := uint64(unix.Load() / 900)
		var wg sync.WaitGroup
		for _, n := range nodes {
			wg.Add(1)
			go func() {
				defer wg.Done()
				n.runRound(context.Background(), round, func(msg string, e error) { t.Errorf("%s: %v", msg, e) })
			}()
		}
		wg.Wait()
		for _, def := range catalog.List() {
			leader := nodes[0].Leader(def.ID, round)
			row, err := nodes[leader-1].Store.TypedByRound(def.ID, round)
			if err != nil || row["signers"] != 3 || row["issued_at"] != uint64(unix.Load()) {
				t.Fatalf("slot %d %s: %v signers=%v", slot, def.ID, err, row["signers"])
			}
		}
	}
}
