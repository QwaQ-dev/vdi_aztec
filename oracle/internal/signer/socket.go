package signer

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math/big"
	"net"
	"net/http"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attestv2"
)

// UnixDigestSigner calls a local key service. It never falls back to a software key.
func UnixDigestSigner(path string) func(context.Context, *big.Int) (attestv2.Signature, error) {
	dialer := net.Dialer{}
	client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }, Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) { return dialer.DialContext(ctx, "unix", path) }}}
	return func(ctx context.Context, d *big.Int) (attestv2.Signature, error) {
		var sig attestv2.Signature
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://signer/v2/sign-digest", bytes.NewReader(d.FillBytes(make([]byte, 32))))
		if err != nil {
			return sig, err
		}
		req.Header.Set("Content-Type", "application/octet-stream")
		resp, err := client.Do(req)
		if err != nil {
			return sig, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return sig, errors.New("signing service rejected request")
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, int64(len(sig)+1)))
		if err != nil {
			return sig, err
		}
		if len(body) != len(sig) {
			return sig, errors.New("invalid signature response length")
		}
		copy(sig[:], body)
		return sig, nil
	}
}
