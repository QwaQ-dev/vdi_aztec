package signer

import (
	"errors"
	"math/big"
	"strings"
)

func ParseSecretKey(s string) (*big.Int, error) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "0x")
	if s == "" {
		return nil, errors.New("signer: empty secret key")
	}
	sk, ok := new(big.Int).SetString(s, 16)
	if !ok {
		return nil, errors.New("signer: secret key is not hex")
	}
	return sk, nil
}
