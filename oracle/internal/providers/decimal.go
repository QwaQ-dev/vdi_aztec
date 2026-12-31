package providers

import (
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"strings"
)

func parseDecimalRaw(raw json.RawMessage) (float64, string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, "", errors.New("missing decimal value")
	}
	decimal := strings.TrimSpace(string(raw))
	if len(decimal) > 1 && decimal[0] == '"' {
		if err := json.Unmarshal(raw, &decimal); err != nil {
			return 0, "", err
		}
	}
	decimal = strings.TrimSpace(decimal)
	price, err := strconv.ParseFloat(decimal, 64)
	if err != nil {
		return 0, "", err
	}
	if math.IsNaN(price) || math.IsInf(price, 0) {
		return 0, "", errors.New("decimal must be finite")
	}
	return price, decimal, nil
}
