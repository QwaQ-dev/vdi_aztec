package node

import (
	"fmt"
	"math/big"
)

func hexInt(x *big.Int) string { return fmt.Sprintf("0x%064x", x) }

func parseHexInt(s string) (*big.Int, error) {
	if len(s) > 2 && s[:2] == "0x" {
		s = s[2:]
	}
	v, ok := new(big.Int).SetString(s, 16)
	if !ok {
		return nil, fmt.Errorf("not a hex integer: %q", s)
	}
	return v, nil
}
