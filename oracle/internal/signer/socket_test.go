package signer

import (
	"bytes"
	"context"
	"io"
	"math/big"
	"net"
	"net/http"
	"path/filepath"
	"testing"
)

func TestUnixDigestSigner(t *testing.T) {
	for _, size := range []int{63, 64, 65} {
		path := filepath.Join(t.TempDir(), "key.sock")
		listener, err := net.Listen("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		digest := big.NewInt(42)
		response := bytes.Repeat([]byte{17}, size)
		srv := http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(r.Body)
			if err != nil || r.Method != "POST" || r.URL.Path != "/v2/sign-digest" || !bytes.Equal(body, digest.FillBytes(make([]byte, 32))) {
				t.Error("incorrect signing request")
			}
			w.Write(response)
		})}
		go srv.Serve(listener)
		sig, err := UnixDigestSigner(path)(context.Background(), digest)
		srv.Close()
		if size == 64 {
			if err != nil || !bytes.Equal(sig[:], response) {
				t.Fatalf("unexpected response: %v", err)
			}
		} else if err == nil {
			t.Fatalf("accepted %d-byte response", size)
		}
	}
}
