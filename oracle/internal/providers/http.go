package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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

func getJson(ctx context.Context, url string, headers map[string]string, out any) error {
	const maxAttempts = 3
	var lastErr error

	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			delay := time.Duration(1<<attempt) * 500 * time.Millisecond
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		retry, err := doOnce(ctx, url, headers, out)
		if err == nil {
			return nil
		}
		lastErr = err
		if !retry {
			return err
		}
	}

	return fmt.Errorf("after %d attempts: %w", maxAttempts, lastErr)
}

func doOnce(ctx context.Context, url string, headers map[string]string, out any) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, nil
	}
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	res, err := httpClient.Do(req)
	if err != nil {
		return true, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return true, err
	}

	if res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500 {
		return true, fmt.Errorf("status %d: %s", res.StatusCode, body)
	}

	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("status %d: %s", res.StatusCode, body)
	}

	return false, json.Unmarshal(body, out)
}
