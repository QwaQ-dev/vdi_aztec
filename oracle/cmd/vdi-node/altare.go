package main

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
	"github.com/QwaQ-dev/vdi_aztec/internal/signer"
)

// A different slot duration changes the meaning of round IDs. Keep this
// deployment separate from the original ten-minute signing locks and set 100.
const altareDir = "data/altare-15m-set200"
const altareSet = altareDir + "/operator_set.json"

func altareKey(i int) (string, error) {
	if key := os.Getenv(fmt.Sprintf("VDI_SK_%d", i)); key != "" {
		return key, nil
	}
	raw, err := os.ReadFile(fmt.Sprintf("%s/node%d.key", altareDir, i))
	return strings.TrimSpace(string(raw)), err
}

func prepareAltare() error {
	if strings.TrimSpace(os.Getenv("VDI_V2_NETWORK_DESCRIPTOR")) == "" {
		return errors.New("missing VDI_V2_NETWORK_DESCRIPTOR")
	}
	for _, name := range []string{"COINGECKO_API_KEY", "COINMARKETCAP_API_KEY", "TWELVE_DATA_API_KEY_1", "TWELVE_DATA_API_KEY_2", "TWELVE_DATA_API_KEY_3", "TWELVE_DATA_API_KEY_4", "TWELVE_DATA_API_KEY_5"} {
		if strings.TrimSpace(os.Getenv(name)) == "" {
			return fmt.Errorf("missing %s in oracle/.env or VPS environment", name)
		}
	}
	count := 0
	for i := 1; i <= 5; i++ {
		if os.Getenv(fmt.Sprintf("VDI_SK_%d", i)) != "" {
			count++
		}
	}
	// A published deployment must never silently generate replacement signers.
	_, pinErr := os.Stat("altare.operator_set.json")
	if pinErr != nil && !errors.Is(pinErr, os.ErrNotExist) {
		return pinErr
	}
	if pinErr == nil && count != 5 {
		return errors.New("published Altare set requires VDI_SK_1..5")
	}
	if count != 0 && count != 5 {
		return errors.New("provide all five VDI_SK_1..5 or none")
	}
	if _, err := os.Stat(altareDir); errors.Is(err, os.ErrNotExist) {
		if err := os.MkdirAll("data", 0700); err != nil {
			return err
		}
		tmp, err := os.MkdirTemp("data", ".init-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		if count == 0 {
			for i := 1; i <= 5; i++ {
				sk, err := rand.Int(rand.Reader, new(big.Int).Sub(attest.GrumpkinOrder, big.NewInt(1)))
				if err != nil {
					return err
				}
				sk.Add(sk, big.NewInt(1))
				if err = os.WriteFile(filepath.Join(tmp, fmt.Sprintf("node%d.key", i)), []byte(fmt.Sprintf("0x%064x\n", sk)), 0600); err != nil {
					return err
				}
			}
			fmt.Fprintln(os.Stderr, "Generated five local TEST keys; persist and protect "+altareDir)
		}
		if err = os.WriteFile(filepath.Join(tmp, "network"), []byte(os.Getenv("VDI_V2_NETWORK_DESCRIPTOR")), 0600); err != nil {
			return err
		}
		if err = os.Rename(tmp, altareDir); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	network, err := os.ReadFile(altareDir + "/network")
	if err != nil || string(network) != os.Getenv("VDI_V2_NETWORK_DESCRIPTOR") {
		return errors.New("missing or changed network descriptor; preserve existing data and migrate explicitly")
	}
	ops := make([]quorum.Operator, 0, 5)
	for i := 1; i <= 5; i++ {
		raw, err := altareKey(i)
		if err != nil {
			return fmt.Errorf("operator %d: restore signing key or supply VDI_SK_1..5", i)
		}
		sk, err := signer.ParseSecretKey(raw)
		if err != nil || sk.Sign() <= 0 || sk.Cmp(attest.GrumpkinOrder) >= 0 {
			return fmt.Errorf("invalid VDI_SK_%d", i)
		}
		ops = append(ops, quorum.Operator{ID: uint8(i), PK: attest.SchnorrPublicKey(sk), URL: fmt.Sprintf("http://127.0.0.1:908%d", i)})
	}
	set, err := quorum.NewSet(200, 3, ops)
	if err != nil {
		return err
	}
	data, err := quorum.MarshalSet(set)
	if err != nil {
		return err
	}
	if pinErr == nil {
		pinned, err := os.ReadFile("altare.operator_set.json")
		if err != nil {
			return err
		}
		if !bytes.Equal(bytes.TrimSpace(pinned), bytes.TrimSpace(data)) {
			return errors.New("VDI_SK_1..5 do not match published altare.operator_set.json")
		}
	}
	prior, err := os.ReadFile(altareSet)
	if errors.Is(err, os.ErrNotExist) {
		dbs, e := filepath.Glob(altareDir + "/*.db*")
		if e != nil || len(dbs) > 0 {
			return errors.New("missing registry for existing databases; restore registry")
		}
		return os.WriteFile(altareSet, data, 0600)
	}
	if err != nil {
		return err
	}
	if !bytes.Equal(prior, data) {
		return errors.New("signing keys differ from pinned registry; do not reuse an existing set ID for key rotation")
	}
	return nil
}
