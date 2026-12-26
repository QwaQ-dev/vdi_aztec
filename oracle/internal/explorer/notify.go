package explorer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf16"
)

// Telegram delivers proposal notifications to one private chat.
type Telegram struct {
	Token  string
	ChatID string
	// BaseURL and Client are overridable for tests.
	BaseURL string
	Client  *http.Client
}

// Telegram counts message length in UTF-16 units, the limit is 4096.
const telegramLimit = 4000

func proposalMessage(p StoredProposal) string {
	var b strings.Builder
	line := func(label, v string) {
		if v != "" {
			fmt.Fprintf(&b, "%s: %s\n", label, v)
		}
	}
	b.WriteString("🆕 New feed proposal\n\n")
	line("Data", p.RequestedData)
	line("Category", p.Category)
	line("Type", p.SuggestedType)
	line("Unit", p.Unit)
	line("Interval", p.DesiredUpdateInterval)
	line("Contact", p.Contact)
	line("Project", p.ProjectURL)
	line("ID", p.ID)
	line("Created", time.Unix(p.CreatedAt, 0).UTC().Format(time.RFC3339))
	// Long texts go last so truncation never cuts the fields above.
	line("\nDescription", p.Description)
	line("\nUse case", p.UseCase)
	line("\nSources", strings.Join(p.SuggestedSources, "\n"))

	n := 0
	for i, r := range b.String() {
		if n += utf16.RuneLen(r); n > telegramLimit {
			return b.String()[:i] + "…\n(truncated, full text is in the database)"
		}
	}
	return b.String()
}

// send posts plain text (no parse_mode), so user input cannot inject markup.
// Errors never include the request URL, because it contains the bot token.
func (t *Telegram) send(ctx context.Context, text string) error {
	base, client := t.BaseURL, t.Client
	if base == "" {
		base = "https://api.telegram.org"
	}
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	body, err := json.Marshal(map[string]any{
		"chat_id": t.ChatID, "text": text,
		"link_preview_options": map[string]any{"is_disabled": true},
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/bot"+t.Token+"/sendMessage", bytes.NewReader(body))
	if err != nil {
		return errors.New("telegram: cannot build request (check the token)")
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return errors.New("telegram: " + strings.ReplaceAll(err.Error(), t.Token, "***"))
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(res.Body, 300))
		return fmt.Errorf("telegram: HTTP %d: %s", res.StatusCode, detail)
	}
	return nil
}

// deliverPending sends what is due. It stops at the first failure: the next messages
// would most likely fail the same way.
func deliverPending(ctx context.Context, s *Store, t *Telegram, log *slog.Logger) {
	items, err := s.PendingProposals(time.Now(), 10)
	if err != nil {
		log.Error("read proposal outbox", "err", err)
		return
	}
	for _, p := range items {
		if err := t.send(ctx, proposalMessage(p)); err != nil {
			delay := min(30*time.Second<<min(p.Attempts, 7), time.Hour)
			log.Warn("proposal notification failed", "id", p.ID, "retry_in", delay, "err", err)
			if err := s.MarkNotifyFailed(p.ID, time.Now().Add(delay), err.Error()); err != nil {
				log.Error("update proposal outbox", "err", err)
			}
			return
		}
		if err := s.MarkNotified(p.ID, time.Now()); err != nil {
			log.Error("update proposal outbox", "err", err)
			return
		}
	}
}

// RunNotifier delivers queued proposals until ctx is cancelled.
func RunNotifier(ctx context.Context, s *Store, t *Telegram, every time.Duration, log *slog.Logger) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		deliverPending(ctx, s, t, log)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
