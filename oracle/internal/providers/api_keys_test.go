package providers

import (
	"strings"
	"testing"
)

func TestProviderAPIKeyUsesAssignedSlot(t *testing.T) {
	t.Setenv("VDI_PROVIDER_KEY_SLOT", "2")
	t.Setenv("1_FINNHUB_API_KEY", "finnhub-one")
	t.Setenv("2_FINNHUB_API_KEY", "finnhub-two")
	t.Setenv("FINNHUB_API_KEY", "legacy")

	if got := providerAPIKey("FINNHUB_API_KEY"); got != "finnhub-two" {
		t.Fatalf("selected key = %q, want slot 2 key", got)
	}
}

func TestProviderAPIKeyDoesNotFallBackWhenSlotIsConfigured(t *testing.T) {
	t.Setenv("VDI_PROVIDER_KEY_SLOT", "3")
	t.Setenv("3_TWELVE_DATA_API_KEY", "")
	t.Setenv("TWELVE_DATA_API_KEY", "legacy-twelve")

	if got := providerAPIKey("TWELVE_DATA_API_KEY"); got != "" {
		t.Fatalf("selected key = %q, want empty when assigned slot is missing", got)
	}
}

func TestProviderAPIKeyUsesLegacyKeyWithoutSlot(t *testing.T) {
	t.Setenv("VDI_PROVIDER_KEY_SLOT", "")
	t.Setenv("TWELVE_DATA_API_KEY", "standalone-key")

	if got := providerAPIKey("TWELVE_DATA_API_KEY"); got != "standalone-key" {
		t.Fatalf("selected key = %q, want standalone key", got)
	}
}

func TestProviderAPIKeyUsesIndependentTwelveDataSlot(t *testing.T) {
	t.Setenv("VDI_PROVIDER_KEY_SLOT", "1")
	t.Setenv("TWELVE_DATA_KEY_SLOT", "5")
	t.Setenv("1_TWELVE_DATA_API_KEY", "twelve-one")
	t.Setenv("5_TWELVE_DATA_API_KEY", "twelve-five")
	t.Setenv("1_FINNHUB_API_KEY", "finnhub-one")
	t.Setenv("5_FINNHUB_API_KEY", "finnhub-five")

	if got := providerAPIKey("TWELVE_DATA_API_KEY"); got != "twelve-five" {
		t.Fatalf("Twelve Data key = %q, want slot 5 key", got)
	}
	if got := providerAPIKey("FINNHUB_API_KEY"); got != "finnhub-one" {
		t.Fatalf("Finnhub key = %q, want global slot 1 key", got)
	}
}

func TestProviderKeyErrorUsesProviderSpecificSlot(t *testing.T) {
	t.Setenv("VDI_PROVIDER_KEY_SLOT", "1")
	t.Setenv("TWELVE_DATA_KEY_SLOT", "4")
	err := providerKeyError("twelve-data", "TWELVE_DATA_API_KEY")
	if err == nil || !strings.Contains(err.Error(), "4_TWELVE_DATA_API_KEY") {
		t.Fatalf("error = %v, want missing slot 4 key", err)
	}
}
