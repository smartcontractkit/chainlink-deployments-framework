package balance

import (
	"math/big"
	"strings"
)

// formatUnits is the inverse: base units -> human-readable decimal string with
// trailing zeros trimmed (5e17, 18 -> "0.5"; 2e18, 18 -> "2").
func formatUnits(v *big.Int, decimals uint8) string {
	if v == nil {
		return ""
	}
	neg := v.Sign() < 0
	s := new(big.Int).Abs(v).String()
	if decimals > 0 {
		if len(s) <= int(decimals) {
			s = strings.Repeat("0", int(decimals)-len(s)+1) + s // left-pad so there is an integer part
		}
		cut := len(s) - int(decimals)
		s = s[:cut] + "." + strings.TrimRight(s[cut:], "0")
		s = strings.TrimSuffix(s, ".")
	}
	if neg {
		s = "-" + s
	}

	return s
}
