package aggregator

import (
	"strings"
	"testing"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/config"
	"github.com/QwaQ-dev/vdi_aztec/internal/providers"
)

func TestAggregateNoDataExplainsRejectedQuotes(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	feed := config.Feed{ID: "TEST/USD", MaxAge: time.Minute, MinSources: 2}
	quotes := []Labeled{
		{Provider: "stale", Quote: providers.Quote{Price: 10, Timestamp: now.Add(-2 * time.Minute).Unix()}},
		{Provider: "invalid", Quote: providers.Quote{Price: 0, Timestamp: now.Unix()}},
		{Provider: "future", Quote: providers.Quote{Price: 11, Timestamp: now.Add(time.Minute).Unix()}},
	}
	got := Aggregate(feed, quotes, now)
	if got.Status != NoData {
		t.Fatalf("status=%s, want %s", got.Status, NoData)
	}
	for _, fragment := range []string{"received=3", "invalid=1", "stale=1", "future=1"} {
		if !strings.Contains(got.Note, fragment) {
			t.Fatalf("diagnostic %q does not contain %q", got.Note, fragment)
		}
	}
}
