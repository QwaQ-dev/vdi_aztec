// vdi-typed-node runs the live typed Attestation V2 feed quorum alongside the
// existing numeric vdi-node. Every operator runs one instance with its own key.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attestv2"
	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
	"github.com/QwaQ-dev/vdi_aztec/internal/signer"
	"github.com/QwaQ-dev/vdi_aztec/internal/store"
	"github.com/QwaQ-dev/vdi_aztec/internal/typedfeeds"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load(".env")
	defaultNetwork := os.Getenv("VDI_V2_NETWORK_DESCRIPTOR")
	if defaultNetwork == "" {
		defaultNetwork = `{"ecosystem":"aztec","network":"testnet","deployment":"vdi-test"}`
	}
	id := flag.Uint("id", 0, "operator ID in operator_set.json")
	setPath := flag.String("set", "operator_set.json", "legacy operator registry with URLs and Grumpkin public keys")
	network := flag.String("network-descriptor", defaultNetwork, "canonical V2 network descriptor JSON (must be identical on every operator)")
	listen := flag.String("listen", ":8086", "typed V2 HTTP API address")
	ttl := flag.Duration("ttl", 5*time.Minute, "V2 attestation lifetime")
	maxAge := flag.Duration("max-age", 2*time.Minute, "maximum local observation age before signing")
	tick := flag.Duration("tick", 30*time.Second, "V2 round slot length")
	peerTimeout := flag.Duration("peer-timeout", 5*time.Second, "per-operator signature request timeout")
	dbPath := flag.String("db", "vdi-typed.sqlite", "SQLite database path for V2 signing locks and certificates")
	flag.Parse()
	var logLevel slog.LevelVar
	logLevel.Set(slog.LevelInfo)
	switch strings.ToLower(strings.TrimSpace(os.Getenv("VDI_LOG_LEVEL"))) {
	case "debug":
		logLevel.Set(slog.LevelDebug)
	case "warn", "warning":
		logLevel.Set(slog.LevelWarn)
	case "error":
		logLevel.Set(slog.LevelError)
	case "info", "":
	default:
		fmt.Fprintf(os.Stderr, "unknown VDI_LOG_LEVEL=%q; using info\n", os.Getenv("VDI_LOG_LEVEL"))
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: &logLevel}))
	slog.SetDefault(log)
	if *id == 0 || *id > 255 {
		log.Error("-id required (1..255)")
		os.Exit(2)
	}
	sk, e := signer.ParseSecretKey(os.Getenv("VDI_OPERATOR_SK"))
	if e != nil {
		log.Error("VDI_OPERATOR_SK", "err", e)
		os.Exit(1)
	}
	legacy, e := quorum.LoadSet(*setPath)
	if e != nil {
		log.Error("operator set", "err", e)
		os.Exit(1)
	}
	ops := legacy.Operators()
	sort.Slice(ops, func(i, j int) bool { return ops[i].ID < ops[j].ID })
	vops := make([]attestv2.Operator, len(ops))
	ids := make([]uint8, len(ops))
	peers := make([]typedfeeds.Peer, 0, len(ops))
	for i, o := range ops {
		vops[i] = attestv2.Operator{PublicKey: o.PK}
		ids[i] = o.ID
		if o.ID != uint8(*id) {
			peers = append(peers, typedfeeds.Peer{ID: o.ID, URL: o.URL})
		}
	}
	networkID, e := attestv2.NetworkID(*network)
	if e != nil {
		log.Error("network descriptor", "err", e)
		os.Exit(1)
	}
	set := attestv2.OperatorSet{ID: legacy.ID, NetworkID: networkID, Threshold: uint16(legacy.Threshold), AllowedSuites: []uint8{attestv2.SuiteGrumpkin}, Operators: vops}
	st, e := store.Open(*dbPath)
	if e != nil {
		log.Error("open V2 database", "err", e)
		os.Exit(1)
	}
	defer st.Close()
	if e = st.InitTyped(); e != nil {
		log.Error("initialize V2 database", "err", e)
		os.Exit(1)
	}
	runtime := &typedfeeds.Runtime{OperatorID: uint8(*id), SecretKey: sk, Set: set, OperatorIDs: ids, Peers: peers, NetworkDescriptor: *network, TTL: *ttl, MaxAge: *maxAge, Tick: *tick, PeerTimeout: *peerTimeout, Store: st}
	if e = runtime.Validate(); e != nil {
		log.Error("typed V2 runtime config", "err", e)
		os.Exit(1)
	}
	srv := &http.Server{Addr: *listen, Handler: runtime.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go runtime.RunScheduler(ctx, func(msg string, err error) { log.Warn(msg, "err", err) })
	go func() {
		log.Info("typed V2 feed quorum listening", "addr", *listen, "operator", *id, "set", legacy.ID, "threshold", legacy.Threshold)
		if e := srv.ListenAndServe(); e != nil && !errors.Is(e, http.ErrServerClosed) {
			log.Error("server", "err", e)
			stop()
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdown)
}
