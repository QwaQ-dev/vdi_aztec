package main

import (
	"bytes"
	"os"
	"testing"
)

func TestConsumerPoliciesCurrent(t *testing.T) {
	t.Chdir("../..")
	noir, sdk := generate()
	for path, want := range map[string][]byte{noirPath: noir, sdkPath: sdk} {
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s out of sync: run go run ./cmd/gen-consumer-feeds from oracle/", path)
		}
	}
}
