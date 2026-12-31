package providers

import (
	"fmt"
	"os"
	"strings"
)

// providerAPIKey resolves the credential assigned to this operator. When a
// slot is configured it is authoritative: falling back to a shared unnumbered
// key would silently make two operators use the same credential after a
// deployment mistake. Twelve Data has an independent slot selector so its
// five credentials do not need to match Finnhub's slot topology.
func providerKeySlot(legacyEnv string) string {
	// Twelve Data has its own slot assignment so its five credentials can be
	// distributed independently from Finnhub (which may still have only three
	// credentials shared by the five local operators).
	if legacyEnv == "TWELVE_DATA_API_KEY" {
		if slot := strings.TrimSpace(os.Getenv("TWELVE_DATA_KEY_SLOT")); slot != "" {
			return slot
		}
	}
	return strings.TrimSpace(os.Getenv("VDI_PROVIDER_KEY_SLOT"))
}

func providerAPIKey(legacyEnv string) string {
	slot := providerKeySlot(legacyEnv)
	if slot != "" {
		return strings.TrimSpace(os.Getenv(slot + "_" + legacyEnv))
	}
	return strings.TrimSpace(os.Getenv(legacyEnv))
}

func providerKeyMissing(legacyEnv string) bool {
	return providerAPIKey(legacyEnv) == ""
}

func providerKeyError(provider, legacyEnv string) error {
	slot := providerKeySlot(legacyEnv)
	if slot != "" {
		return fmt.Errorf("%s requires %s_%s for configured key slot %s", provider, slot, legacyEnv, slot)
	}
	return fmt.Errorf("%s requires %s", provider, legacyEnv)
}
