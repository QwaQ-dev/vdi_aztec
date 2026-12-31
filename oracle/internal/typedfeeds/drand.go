package typedfeeds

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/drand/drand/v2/common"
	drandclient "github.com/drand/go-clients/client"
	drandhttp "github.com/drand/go-clients/client/http"
)

const (
	DrandMainnetChainHash  = "8990e7a9aaed2ffed73dbd7092123d6f289930540d7651336225dc172e51b2ce"
	DrandQuicknetChainHash = "52db9ba70e0cc0f6eaf7803dd07447a1f5477735fd3f661792ba94600c84e971"
)

type DrandObservation struct {
	FeedID            string `json:"feed_id"`
	Network           string `json:"network"`
	ChainHash         string `json:"chain_hash"`
	Round             uint64 `json:"round"`
	Randomness        string `json:"randomness"`
	Signature         string `json:"signature"`
	PreviousSignature string `json:"previous_signature,omitempty"`
	ObservedAt        uint64 `json:"observed_at"`
	Source            string `json:"source"`
	// Verified is false until a configured drand BLS verifier checks the beacon
	// against the chain public key and scheme. Fetching a signature is not proof verification.
	Verified bool `json:"verified"`
}

// FetchDrand retrieves the latest signed beacon and preserves all proof fields.
func FetchDrand(ctx context.Context, feedID string) (DrandObservation, error) {
	return FetchDrandAtRound(ctx, feedID, 0)
}

// FetchDrandAtRound pins peer observations to the exact beacon round proposed
// by the leader. A zero round means discover the latest round first.
func FetchDrandAtRound(ctx context.Context, feedID string, expectedRound uint64) (DrandObservation, error) {
	return fetchDrand(ctx, feedID, expectedRound, time.Time{})
}

// Select the same already-published beacon on every operator, independent of
// network latency. A caller asking for a historical round cannot relabel it.
func slotBeacon(slot time.Time, period time.Duration, genesis int64, requested uint64) (uint64, error) {
	if period < time.Second || slot.Unix()-5 < genesis {
		return 0, errors.New("invalid drand schedule")
	}
	target := common.CurrentRound(slot.Unix()-5, period, genesis)
	if requested != 0 && requested != target {
		return 0, fmt.Errorf("drand round %d not scheduled for slot (want %d)", requested, target)
	}
	return target, nil
}

func fetchDrand(ctx context.Context, feedID string, expectedRound uint64, slot time.Time) (DrandObservation, error) {
	var network, hash string
	switch feedID {
	case "DRAND/MAINNET":
		network = "mainnet"
		hash = DrandMainnetChainHash
	case "DRAND/QUICKNET":
		network = "quicknet"
		hash = DrandQuicknetChainHash
	default:
		return DrandObservation{}, fmt.Errorf("unknown drand feed %q", feedID)
	}
	if err := ctx.Err(); err != nil {
		return DrandObservation{}, fmt.Errorf("drand request context already canceled: %w", err)
	}

	chainHash, err := hex.DecodeString(hash)
	if err != nil {
		return DrandObservation{}, fmt.Errorf("drand: invalid configured chain hash: %w", err)
	}

	// Get(ctx, 0) asks the official client for the latest known round. For
	// quorum signing, peers pass the leader's non-zero round and all fetch the
	// exact same beacon. The client performs the chain-info lookup and BLS
	// verification itself, so do not fetch /public/{round} separately first.
	verifyCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	started := time.Now()
	upstreams := drandhttp.ForURLs(verifyCtx, nil, []string{"https://api.drand.sh", "https://drand.cloudflare.com"}, chainHash)
	if len(upstreams) == 0 {
		return DrandObservation{}, errors.New("drand: no HTTP upstream clients could be initialized")
	}
	verifiedClient, err := drandclient.New(drandclient.From(upstreams...), drandclient.WithChainHash(chainHash), drandclient.WithSetupCtx(verifyCtx))
	if err != nil {
		return DrandObservation{}, fmt.Errorf("drand BLS verifier setup: %w", err)
	}
	defer verifiedClient.Close()

	info, err := verifiedClient.Info(verifyCtx)
	if err != nil || info == nil || info.Period < time.Second {
		return DrandObservation{}, errors.New("drand schedule unavailable")
	}
	if !slot.IsZero() {
		expectedRound, err = slotBeacon(slot, info.Period, info.GenesisTime, expectedRound)
		if err != nil {
			return DrandObservation{}, err
		}
	}
	verified, err := verifiedClient.Get(verifyCtx, expectedRound)
	if err != nil {
		if ctx.Err() != nil {
			return DrandObservation{}, fmt.Errorf("drand fetch/verification canceled by caller (requested_round=%d): %w", expectedRound, ctx.Err())
		}
		return DrandObservation{}, fmt.Errorf("drand BLS verification failed (requested_round=%d, duration=%s): %w", expectedRound, time.Since(started).Round(time.Millisecond), err)
	}
	if verified == nil || verified.GetRound() == 0 || len(verified.GetRandomness()) == 0 || len(verified.GetSignature()) == 0 {
		return DrandObservation{}, fmt.Errorf("drand returned incomplete verified beacon (requested_round=%d)", expectedRound)
	}
	if expectedRound > 0 && verified.GetRound() != expectedRound {
		return DrandObservation{}, fmt.Errorf("drand returned round %d, expected pinned round %d", verified.GetRound(), expectedRound)
	}

	slog.Debug("drand beacon verified", "feed", feedID, "round", verified.GetRound(), "requested_round", expectedRound, "duration", time.Since(started), "randomness_bytes", len(verified.GetRandomness()), "signature_bytes", len(verified.GetSignature()))
	return DrandObservation{
		FeedID:            feedID,
		Network:           network,
		ChainHash:         hash,
		Round:             verified.GetRound(),
		Randomness:        hex.EncodeToString(verified.GetRandomness()),
		Signature:         hex.EncodeToString(verified.GetSignature()),
		PreviousSignature: hex.EncodeToString(verified.GetPreviousSignature()),
		ObservedAt:        uint64(common.TimeOfRound(info.Period, info.GenesisTime, verified.GetRound())),
		Source:            "drand-verified-http",
		Verified:          true,
	}, nil
}
