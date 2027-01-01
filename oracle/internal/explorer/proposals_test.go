package explorer

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFeedProposals(t *testing.T) {
	st, err := OpenStore(filepath.Join(t.TempDir(), "p.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	a := &API{p: &Poller{cfg: Config{Store: st, Log: log}},
		attemptLimit: &rateLimiter{max: 7, window: time.Hour},
		cooldown:     &rateLimiter{max: 1, window: 10 * time.Minute}}
	post := func(body string) int {
		r := httptest.NewRequest(http.MethodPost, "/api/feed-proposals", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.createProposal(w, r)
		return w.Code
	}
	ok := `{"category":"real_world_data","requested_data":"X","description":"d","use_case":"u","unit":null}`
	if got := post(ok); got != 201 {
		t.Fatalf("first proposal: got %d", got)
	}
	for body, want := range map[string]int{
		ok:                                   409, // duplicate
		strings.Replace(ok, `"X"`, `"Y"`, 1): 429, // cooldown
		strings.Replace(ok, `"unit":null`, `"status":"approved"`, 1): 400,
		strings.Replace(ok, `"unit":null`, `"honeypot":"bot"`, 1):    400,
		strings.Replace(ok, "real_world_data", "nope", 1):            400,
	} {
		if got := post(body); got != want {
			t.Errorf("%s: got %d, want %d", body, got, want)
		}
	}
	post(ok) // the seventh and last allowed attempt
	if got := post(ok); got != 429 {
		t.Errorf("rate limit: got %d", got)
	}

	status := 500
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
	defer srv.Close()
	tg := &Telegram{Token: "t", ChatID: "1", BaseURL: srv.URL}
	deliverPending(context.Background(), st, tg, log)
	later := time.Now().Add(2 * time.Hour)
	if items, _ := st.PendingProposals(later, 10); len(items) != 1 || items[0].Attempts != 1 {
		t.Fatalf("failed delivery must stay queued: %+v", items)
	}
	status = 200
	if _, err := st.db.Exec("UPDATE feed_proposals SET notify_next_at = 0"); err != nil {
		t.Fatal(err)
	}
	deliverPending(context.Background(), st, tg, log)
	if items, _ := st.PendingProposals(later, 10); len(items) != 0 {
		t.Fatalf("delivered proposal still queued: %+v", items)
	}
}
