package typedfeeds

import (
	"context"
	"testing"
	"time"
)

func TestFetchDrandRejectsCanceledContextBeforeNetworkIO(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := FetchDrandAtRound(ctx, "DRAND/MAINNET", 123); err == nil {
		t.Fatal("expected canceled context error")
	}
}

func TestFetchDrandRejectsUnknownNetwork(t *testing.T) {
	if _, err := FetchDrandAtRound(context.Background(), "DRAND/UNKNOWN", 123); err == nil {
		t.Fatal("expected unknown network error")
	}
}

func TestBeaconBoundToQuarterHour(t *testing.T) {
	slot := time.Unix(1800000000, 0)
	for _, period := range []time.Duration{3 * time.Second, 30 * time.Second} {
		genesis := slot.Unix() - 3600
		round, err := slotBeacon(slot, period, genesis, 0)
		if err != nil || round != uint64((time.Hour-5*time.Second)/period)+1 {
			t.Fatal(round, err)
		}
		if _, err = slotBeacon(slot, period, genesis, round); err != nil {
			t.Fatal(err)
		}
		for _, wrong := range []uint64{round - 1, round + 1} {
			if _, err = slotBeacon(slot, period, genesis, wrong); err == nil {
				t.Fatal("accepted wrong beacon")
			}
		}
		if _, err = slotBeacon(slot.Add(15*time.Minute), period, genesis, round); err == nil {
			t.Fatal("accepted prior slot")
		}
	}
}
