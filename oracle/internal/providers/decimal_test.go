package providers

import (
	"encoding/json"
	"testing"
)

func TestParseDecimalRawPreservesSourceDigits(t *testing.T) {
	price, decimal, err := parseDecimalRaw(json.RawMessage(`12345.67890123456789`))
	if err != nil {
		t.Fatal(err)
	}
	if price <= 0 || decimal != "12345.67890123456789" {
		t.Fatalf("got price=%v decimal=%q", price, decimal)
	}
	_, decimal, err = parseDecimalRaw(json.RawMessage(`"0.000000012345"`))
	if err != nil || decimal != "0.000000012345" {
		t.Fatalf("quoted decimal = %q, err=%v", decimal, err)
	}
}
