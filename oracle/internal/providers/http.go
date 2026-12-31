package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"time"
)

var httpClient = &http.Client{Timeout: 10 * time.Second}

func requireEnv(name string) (string, error) {
	v := os.Getenv(name)
	if v == "" {
		return "", fmt.Errorf("missing env %s", name)
	}

	return v, nil
}

func getJson(ctx context.Context, rawURL string, headers map[string]string, out any) error {
	const maxAttempts = 3
	parsed, _ := url.Parse(rawURL)
	host, path := "unknown", "unknown"
	if parsed != nil {
		host, path = parsed.Host, parsed.Path
	}
	started := time.Now()
	slog.Debug("provider HTTP request started", "host", host, "path", path, "max_attempts", maxAttempts)
	var lastErr error

	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			delay := time.Duration(1<<attempt) * 500 * time.Millisecond
			slog.Warn("provider HTTP retry", "host", host, "path", path, "attempt", attempt+1, "delay", delay, "previous_error", lastErr)
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		retry, err := doOnce(ctx, rawURL, headers, out)
		if err == nil {
			slog.Debug("provider HTTP request succeeded", "host", host, "path", path, "attempt", attempt+1, "duration", time.Since(started))
			return nil
		}
		lastErr = err
		if !retry {
			slog.Warn("provider HTTP request rejected", "host", host, "path", path, "attempt", attempt+1, "duration", time.Since(started), "error", err)
			return err
		}
	}

	wrapped := fmt.Errorf("after %d attempts: %w", maxAttempts, lastErr)
	slog.Error("provider HTTP request exhausted retries", "host", host, "path", path, "attempts", maxAttempts, "duration", time.Since(started), "error", wrapped)
	return wrapped
}

func doOnce(ctx context.Context, rawURL string, headers map[string]string, out any) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return false, errors.New("invalid provider request URL")
	}
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	started := time.Now()
	res, err := httpClient.Do(req)
	if err != nil {
		var transportErr *url.Error
		if errors.As(err, &transportErr) {
			err = transportErr.Err
		} // Drop the URL, which may contain an API token.
		slog.Warn("provider HTTP transport error", "host", req.URL.Host, "path", req.URL.Path, "duration", time.Since(started), "error", err)
		return true, err
	}
	defer res.Body.Close()

	const maxResponseBytes = 8 << 20
	body, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes+1))
	if err != nil {
		return true, err
	}

	if len(body) > maxResponseBytes {
		return false, errors.New("provider response exceeds 8 MiB")
	}

	// A 429 is a quota signal, not a transient transport failure. Retrying it
	// immediately multiplies pressure on shared API keys across operator nodes.
	// Let the next scheduled collection attempt handle it instead.
	if res.StatusCode == http.StatusTooManyRequests {
		err := fmt.Errorf("provider HTTP status %d", res.StatusCode)
		slog.Warn("provider HTTP rate limited; retry skipped", "host", req.URL.Host, "path", req.URL.Path, "status", res.StatusCode, "duration", time.Since(started), "response_bytes", len(body), "retry_after", res.Header.Get("Retry-After"))
		return false, err
	}
	if res.StatusCode >= 500 {
		err := fmt.Errorf("provider HTTP status %d", res.StatusCode)
		slog.Warn("provider HTTP response retryable", "host", req.URL.Host, "path", req.URL.Path, "status", res.StatusCode, "duration", time.Since(started), "response_bytes", len(body))
		return true, err
	}

	if res.StatusCode != http.StatusOK {
		err := fmt.Errorf("provider HTTP status %d", res.StatusCode)
		slog.Warn("provider HTTP response rejected", "host", req.URL.Host, "path", req.URL.Path, "status", res.StatusCode, "duration", time.Since(started), "response_bytes", len(body))
		return false, err
	}
	slog.Debug("provider HTTP response received", "host", req.URL.Host, "path", req.URL.Path, "status", res.StatusCode, "duration", time.Since(started), "response_bytes", len(body))

	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(out); err != nil {
		return false, err
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return false, errors.New("trailing data in provider JSON response")
	}
	return false, nil
}
