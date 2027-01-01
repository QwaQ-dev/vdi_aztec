package providers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestHTTPJSONKeepsPartialSuccess(t *testing.T) {
	values := map[string]string{
		"VDI_HTTPJSON_URL":       "",
		"VDI_HTTPJSON_PATH":      "price",
		"VDI_HTTPJSON_SYMBOLS":   "",
		"VDI_HTTPJSON_HEADERS":   "",
		"VDI_HTTPJSON_TIMESTAMP": "timestamp",
	}
	old := map[string]string{}
	present := map[string]bool{}
	for k := range values {
		old[k], present[k] = os.LookupEnv(k)
	}
	defer func() {
		for k := range values {
			if present[k] {
				_ = os.Setenv(k, old[k])
			} else {
				_ = os.Unsetenv(k)
			}
		}
	}()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/AAPL" {
			_, _ = w.Write([]byte(`{"price":123.45,"timestamp":1700000000}`))
			return
		}
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer server.Close()
	_ = os.Setenv("VDI_HTTPJSON_URL", server.URL+"/{symbol}")
	_ = os.Setenv("VDI_HTTPJSON_PATH", "price")
	_ = os.Setenv("VDI_HTTPJSON_TIMESTAMP", "timestamp")
	_ = os.Setenv("VDI_HTTPJSON_SYMBOLS", "")
	_ = os.Setenv("VDI_HTTPJSON_HEADERS", "")

	got, err := (&httpJSON{}).FetchPrices(context.Background(), []string{"AAPL", "UNKNOWN"})
	if err != nil {
		t.Fatalf("partial batch should succeed, got error: %v", err)
	}
	if len(got) != 1 || got["AAPL"].Price != 123.45 || got["AAPL"].Decimal != "123.45" {
		t.Fatalf("unexpected partial result: %#v", got)
	}
}

func TestHTTPJSONDoesNotSubstituteRetrievalTimeForInvalidSourceTime(t *testing.T) {
	for _, body := range []string{`{"price":1}`, `{"price":1,"timestamp":null}`, `{"price":1,"timestamp":"invalid"}`} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(body)) }))
		t.Setenv("VDI_HTTPJSON_URL", server.URL)
		t.Setenv("VDI_HTTPJSON_PATH", "price")
		t.Setenv("VDI_HTTPJSON_TIMESTAMP", "timestamp")
		got, err := (&httpJSON{}).FetchPrices(context.Background(), []string{"TEST"})
		server.Close()
		if err == nil || len(got) != 0 {
			t.Fatal("accepted quote without a valid source timestamp")
		}
	}
}
