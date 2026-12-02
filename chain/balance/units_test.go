package balance

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_formatUnits(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		value    *big.Int
		decimals uint8
		want     string
	}{
		{
			name:     "nil",
			value:    nil,
			decimals: 18,
			want:     "",
		},
		{
			name:     "zero",
			value:    big.NewInt(0),
			decimals: 18,
			want:     "0",
		},
		{
			name:     "one base unit",
			value:    big.NewInt(1),
			decimals: 18,
			want:     "0.000000000000000001",
		},
		{
			name:     "half a token",
			value:    big.NewInt(500_000_000_000_000_000),
			decimals: 18,
			want:     "0.5",
		},
		{
			name:     "whole tokens drop the fraction",
			value:    new(big.Int).Mul(big.NewInt(2), big.NewInt(1e18)),
			decimals: 18,
			want:     "2",
		},
		{
			name:     "integer and fraction",
			value:    big.NewInt(1_500_000_000_000_000_000),
			decimals: 18,
			want:     "1.5",
		},
		{
			name:     "trailing zeros are trimmed",
			value:    big.NewInt(1_230_000_000_000_000_000),
			decimals: 18,
			want:     "1.23",
		},
		{
			name:     "value as long as decimals",
			value:    big.NewInt(123_456_789_012_345_678),
			decimals: 18,
			want:     "0.123456789012345678",
		},
		{
			name:     "negative",
			value:    big.NewInt(-500_000_000_000_000_000),
			decimals: 18,
			want:     "-0.5",
		},
		{
			name:     "fewer decimals (9)",
			value:    big.NewInt(1_500_000_000),
			decimals: 9,
			want:     "1.5",
		},
		{
			name:     "zero decimals",
			value:    big.NewInt(123),
			decimals: 0,
			want:     "123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := formatUnits(tt.value, tt.decimals)

			require.Equal(t, tt.want, got)
		})
	}
}
