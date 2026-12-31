package main

import (
	"fmt"
	"os"
	"testing"

	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
)

func TestAltareBootstrap(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, k := range []string{"VDI_V2_NETWORK_DESCRIPTOR", "COINGECKO_API_KEY", "COINMARKETCAP_API_KEY"} {
		t.Setenv(k, "test")
	}
	for i := 1; i <= 5; i++ {
		t.Setenv(fmt.Sprintf("VDI_SK_%d", i), "")
		t.Setenv(fmt.Sprintf("TWELVE_DATA_API_KEY_%d", i), fmt.Sprint(i))
	}
	if err := prepareAltare(); err != nil {
		t.Fatal(err)
	}
	set, err := quorum.LoadSet(altareSet)
	if err != nil {
		t.Fatal(err)
	}
	if set.ID != 200 || set.Size() != 5 || set.Threshold != 3 {
		t.Fatal("wrong set")
	}
	if _, err = set.Commitment(); err != nil {
		t.Fatal(err)
	}
	if err = prepareAltare(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VDI_SK_1", "ff")
	if prepareAltare() == nil {
		t.Fatal("accepted partial set")
	}
	for i := 1; i <= 5; i++ {
		t.Setenv(fmt.Sprintf("VDI_SK_%d", i), fmt.Sprintf("%x", i+100))
	}
	if prepareAltare() == nil {
		t.Fatal("replaced pinned keys")
	}
	t.Chdir(t.TempDir())
	if err = prepareAltare(); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(altareDir + "/node1.key"); !os.IsNotExist(err) {
		t.Fatal("unexpected generated key")
	}
	pin, err := os.ReadFile(altareSet)
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	if err := os.WriteFile("altare.operator_set.json", pin, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VDI_SK_1", "abc")
	if prepareAltare() == nil {
		t.Fatal("accepted keys not matching published set")
	}
	t.Setenv("VDI_SK_1", "65")
	if err := prepareAltare(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VDI_V2_NETWORK_DESCRIPTOR", "another")
	if prepareAltare() == nil {
		t.Fatal("network drift")
	}
}
