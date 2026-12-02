package cast_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/smartcontractkit/chainlink-deployments-framework/internal/cast"
)

type testChain struct {
	name string
}

func TestAs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   any
		want    testChain
		wantErr string
	}{
		{
			name:  "value",
			input: testChain{name: "value"},
			want:  testChain{name: "value"},
		},
		{
			name:  "pointer is dereferenced",
			input: &testChain{name: "pointer"},
			want:  testChain{name: "pointer"},
		},
		{
			name:    "nil pointer",
			input:   (*testChain)(nil),
			wantErr: "unexpected nil",
		},
		{
			name:    "unrelated type",
			input:   "not a chain",
			wantErr: "unexpected type string; want cast_test.testChain",
		},
		{
			name:    "nil interface",
			input:   nil,
			wantErr: "unexpected type <nil>; want cast_test.testChain",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := cast.As[testChain](tt.input)
			if tt.wantErr == "" {
				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			} else {
				require.ErrorContains(t, err, tt.wantErr)
				require.Equal(t, testChain{}, got)
			}
		})
	}
}
