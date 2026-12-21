// vdi-devnet starts a complete local 3-of-5 VDI quorum in one process: five operators with
// their own keys, databases and HTTP servers, simulated prices (no internet needed), and a
// consumer that verifies every new attestation against the operator set.
//
//	go run ./cmd/vdi-devnet                       # 5 operators, 3 feeds, 10s slots
//	go run ./cmd/vdi-devnet -down 2,3             # operators 2 and 3 never start: still works
//	go run ./cmd/vdi-devnet -down 2,3,4           # three down: no quorum, nothing certified
//
// Then, from another terminal:
//
//	curl localhost:18081/v1/attestations/BTC/USD/latest
//	curl localhost:18081/v1/status
package main

import (
	"context"
	"crypto/rand"
	"flag"
	"fmt"
	"hash/fnv"
	"log/slog"
	"math"
	"math/big"
	mrand "math/rand"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/node"
	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
	"github.com/QwaQ-dev/vdi_aztec/internal/store"
	"github.com/QwaQ-dev/vdi_aztec/pkg/vdiclient"
)

// devSource simulates an operator's view of the market: one slowly moving "true" price per
// feed that all operators share, plus small independent noise per operator.
type devSource struct {
	rng      *mrand.Rand
	mu       sync.Mutex
	noiseBps float64
}

func basePrice(feed string) float64 {
	h := fnv.New32a()
	h.Write([]byte(feed))
	return 10 + float64(h.Sum32()%90000)
}

func (s *devSource) Observe(_ context.Context, feed string) (node.Observation, error) {
	now := time.Now()
	t := float64(now.Unix())
	h := fnv.New32a()
	h.Write([]byte(feed))
	phase := float64(h.Sum32() % 628)
	market := basePrice(feed) * (1 + 0.004*math.Sin(t/45+phase/100))

	s.mu.Lock()
	noise := (s.rng.Float64()*2 - 1) * s.noiseBps / 10000
	s.mu.Unlock()

	v, err := attest.PriceToValue(market*(1+noise), 8)
	if err != nil {
		return node.Observation{}, err
	}
	return node.Observation{Value: v, Decimals: 8, ObservedAt: uint64(now.Unix()) - 1, SourceCount: 3, SpreadBps: uint32(s.noiseBps)}, nil
}

func newKey() *big.Int {
	max := new(big.Int).Sub(attest.GrumpkinOrder, big.NewInt(1))
	sk, err := rand.Int(rand.Reader, max)
	if err != nil {
		panic(err)
	}
	return sk.Add(sk, big.NewInt(1))
}

func main() {
	var (
		basePort = flag.Int("base-port", 18080, "operator i listens on base-port+i")
		feedsArg = flag.String("feeds", "BTC/USD,ETH/USD", "comma-separated feed ids")
		tick     = flag.Duration("tick", 10*time.Second, "slot length")
		dir      = flag.String("dir", "", "directory for databases and operator_set.json (default: a temp dir)")
		down     = flag.String("down", "", "comma-separated operator ids that are NOT started")
		noise    = flag.Float64("noise-bps", 3, "per-operator observation noise")
		setID    = flag.Uint("set-id", 100, "operator set id")
	)
	flag.Parse()
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	if *dir == "" {
		d, err := os.MkdirTemp("", "vdi-devnet-*")
		if err != nil {
			log.Error("temp dir", "err", err)
			os.Exit(1)
		}
		*dir = d
	}
	isDown := map[uint8]bool{}
	for _, p := range strings.Split(*down, ",") {
		if p = strings.TrimSpace(p); p != "" {
			id, err := strconv.Atoi(p)
			if err != nil || id < 1 || id > 5 {
				log.Error("bad -down value", "value", p)
				os.Exit(1)
			}
			isDown[uint8(id)] = true
		}
	}

	// keys and the operator set
	sks := map[uint8]*big.Int{}
	var ops []quorum.Operator
	for id := uint8(1); id <= 5; id++ {
		sks[id] = newKey()
		ops = append(ops, quorum.Operator{
			ID: id, PK: attest.SchnorrPublicKey(sks[id]),
			URL: fmt.Sprintf("http://127.0.0.1:%d", *basePort+int(id)),
		})
	}
	set, err := quorum.NewSet(uint32(*setID), 3, ops)
	if err != nil {
		log.Error("operator set", "err", err)
		os.Exit(1)
	}
	setJSON, _ := quorum.MarshalSet(set)
	setPath := filepath.Join(*dir, "operator_set.json")
	if err := os.WriteFile(setPath, setJSON, 0o644); err != nil {
		log.Error("write operator set", "err", err)
		os.Exit(1)
	}

	var policies []quorum.Policy
	var feeds []string
	for _, f := range strings.Split(*feedsArg, ",") {
		if f = strings.TrimSpace(f); f != "" {
			feeds = append(feeds, f)
			policies = append(policies, quorum.Policy{
				Feed: f, Decimals: 8, TTL: 4 * *tick, Tick: *tick, MaxReportAge: 2 * *tick,
				MaxClockSkew: 30 * time.Second, MaxLocalDeviationBps: 50,
			})
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	quiet := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	var servers []*http.Server
	var endpoints []string
	for _, o := range ops {
		if isDown[o.ID] {
			continue
		}
		st, err := store.Open(filepath.Join(*dir, fmt.Sprintf("operator%d.db", o.ID)))
		if err != nil {
			log.Error("database", "err", err)
			os.Exit(1)
		}
		defer st.Close()
		n, err := node.New(node.Config{
			ID: o.ID, SecretKey: sks[o.ID], Set: set, Store: st,
			Source:   &devSource{rng: mrand.New(mrand.NewSource(time.Now().UnixNano() + int64(o.ID))), noiseBps: *noise},
			Policies: policies, Log: quiet,
		})
		if err != nil {
			log.Error("node", "err", err)
			os.Exit(1)
		}
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *basePort+int(o.ID)))
		if err != nil {
			log.Error("listen", "err", err)
			os.Exit(1)
		}
		srv := &http.Server{Handler: n.FullHandler(), ReadHeaderTimeout: 5 * time.Second}
		servers = append(servers, srv)
		endpoints = append(endpoints, o.URL)
		go srv.Serve(ln)
		go n.Run(ctx)
	}

	fmt.Printf("\nVDI devnet: 3-of-5 quorum, operator set %d, slots of %s\n", set.ID, *tick)
	fmt.Printf("  data dir:      %s\n  operator set:  %s\n", *dir, setPath)
	for _, o := range ops {
		state := "up"
		if isDown[o.ID] {
			state = "DOWN"
		}
		fmt.Printf("  operator %d:    %-26s %s\n", o.ID, o.URL, state)
	}
	fmt.Printf("\n  curl %s/v1/attestations/%s/latest\n  curl %s/v1/status\n\n", ops[0].URL, feeds[0], ops[0].URL)

	// the consumer: trusts only operator_set.json, verifies everything
	client := &vdiclient.Client{Set: set, Endpoints: endpoints}
	last := map[string]uint64{}
	tk := time.NewTicker(time.Second)
	defer tk.Stop()
	for {
		select {
		case <-ctx.Done():
			shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			for _, s := range servers {
				_ = s.Shutdown(shutdown)
			}
			cancel()
			return
		case <-tk.C:
		}
		for _, f := range feeds {
			a, err := client.Latest(ctx, f)
			if err != nil || a.RoundID == last[f] {
				continue
			}
			last[f] = a.RoundID
			var ids []uint8
			for _, s := range a.Signatures {
				ids = append(ids, s.SignerID)
			}
			v, _ := new(big.Float).SetString(a.Value)
			price, _ := new(big.Float).Quo(v, big.NewFloat(1e8)).Float64()
			fmt.Printf("%s  %-8s round %d  value %.4f  verified, signers %v of 5 (need %d)\n",
				time.Now().Format("15:04:05"), f, a.RoundID, price, ids, set.Threshold)
		}
	}
}
