package attest

import "math/big"

func Pack31(payload []byte) []*big.Int {
	var out []*big.Int
	for i := 0; i < len(payload); i += 31 {
		end := i + 31
		if end > len(payload) {
			end = len(payload)
		}
		out = append(out, new(big.Int).SetBytes(payload[i:end]))
	}
	return out
}
