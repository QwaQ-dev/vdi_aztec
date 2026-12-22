package quorum

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
)

// operator_set.json: the static, versioned registry of operators. Changing membership,
// keys, URLs or the threshold means publishing a new file with a new "id".
type setFile struct {
	ID        uint32      `json:"id"`
	Threshold int         `json:"threshold"`
	Operators []setFileOp `json:"operators"`
}

type setFileOp struct {
	ID  uint8  `json:"id"`
	PKX string `json:"pk_x"`
	PKY string `json:"pk_y"`
	URL string `json:"url"`
}

func ParseSet(data []byte) (*Set, error) {
	var f setFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadSet, err)
	}
	ops := make([]Operator, 0, len(f.Operators))
	for _, o := range f.Operators {
		x, err := parseHex(o.PKX)
		if err != nil {
			return nil, fmt.Errorf("%w: operator %d pk_x: %v", ErrBadSet, o.ID, err)
		}
		y, err := parseHex(o.PKY)
		if err != nil {
			return nil, fmt.Errorf("%w: operator %d pk_y: %v", ErrBadSet, o.ID, err)
		}
		ops = append(ops, Operator{ID: o.ID, PK: attest.Point{X: x, Y: y}, URL: o.URL})
	}
	return NewSet(f.ID, f.Threshold, ops)
}

func LoadSet(path string) (*Set, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadSet, err)
	}
	return ParseSet(data)
}

func MarshalSet(set *Set) ([]byte, error) {
	f := setFile{ID: set.ID, Threshold: set.Threshold}
	for _, o := range set.Operators() {
		f.Operators = append(f.Operators, setFileOp{ID: o.ID, PKX: fmt.Sprintf("0x%064x", o.PK.X), PKY: fmt.Sprintf("0x%064x", o.PK.Y), URL: o.URL})
	}
	return json.MarshalIndent(f, "", "  ")
}

func parseHex(s string) (*big.Int, error) {
	if len(s) > 2 && s[:2] == "0x" {
		s = s[2:]
	}
	v, ok := new(big.Int).SetString(s, 16)
	if !ok {
		return nil, fmt.Errorf("not a hex integer: %q", s)
	}
	return v, nil
}
