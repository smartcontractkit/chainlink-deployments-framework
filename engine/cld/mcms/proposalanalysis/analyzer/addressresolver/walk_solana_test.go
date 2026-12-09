package addressresolver

import (
	"context"
	"testing"

	solanago "github.com/gagliardetto/solana-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	timelockbindings "github.com/smartcontractkit/chainlink-ccip/chains/solana/gobindings/v0_1_0/timelock"

	"github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/mcms/proposalanalysis/analyzer"
	experimentalanalyzer "github.com/smartcontractkit/chainlink-deployments-framework/experimental/analyzer"
)

// transferOwnership returns a real generated Solana instruction. The decoder
// reports each field of such an instruction as YamlField{Value: <field>}, with
// the Go value as it is: a pointer to a public key, a pointer to a byte array,
// and a list of account metas.
func transferOwnership() (inst *timelockbindings.TransferOwnership, owner, config, authority solanago.PublicKey) {
	owner = solanago.TokenProgramID
	config = solanago.SystemProgramID
	authority = solanago.MustPublicKeyFromBase58("41FGToCmdaWa1dgZLKFAjvmx6e6AjVTX7SVRibvsMGVB")

	return timelockbindings.NewTransferOwnershipInstruction([32]uint8{1, 2, 3}, owner, config, authority),
		owner, config, authority
}

func TestCollectAddresses_TypedSolanaValues(t *testing.T) {
	t.Parallel()

	inst, owner, config, authority := transferOwnership()
	nilKey := (*solanago.PublicKey)(nil)

	type nested struct {
		Keys    solanago.PublicKeySlice
		ByName  map[string]*solanago.PublicKey
		private solanago.PublicKey
	}

	tests := []struct {
		name  string
		value any
		seed  string
		want  []string
	}{
		{
			name:  "pointer to a public key",
			value: experimentalanalyzer.YamlField{Value: inst.ProposedOwner},
			seed:  "ProposedOwner",
			want:  []string{"ProposedOwner=" + owner.String()},
		},
		{
			name:  "account metas of an instruction",
			value: experimentalanalyzer.YamlField{Value: inst.AccountMetaSlice},
			seed:  "AccountMetaSlice",
			want: []string{
				"AccountMetaSlice[0].PublicKey=" + config.String(),
				"AccountMetaSlice[1].PublicKey=" + authority.String(),
			},
		},
		{
			name:  "slice of public keys",
			value: experimentalanalyzer.YamlField{Value: solanago.PublicKeySlice{owner, authority}},
			want:  []string{"[0]=" + owner.String(), "[1]=" + authority.String()},
		},
		{
			// A 32-byte array that is not a public key, such as a timelock ID,
			// must not be read as an address.
			name:  "byte array is not an address",
			value: experimentalanalyzer.YamlField{Value: inst.TimelockId},
			want:  []string{},
		},
		{
			name:  "nil pointer",
			value: experimentalanalyzer.YamlField{Value: nilKey},
			want:  []string{},
		},
		{
			// Map keys are visited in sorted order, and unexported fields are
			// skipped because the decoder reports them as "unknown".
			name: "struct with a slice and a map",
			value: experimentalanalyzer.YamlField{Value: &nested{
				Keys:    solanago.PublicKeySlice{owner},
				ByName:  map[string]*solanago.PublicKey{"b": &authority, "a": &config},
				private: owner,
			}},
			want: []string{
				"Keys[0]=" + owner.String(),
				"ByName.a=" + config.String(),
				"ByName.b=" + authority.String(),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, paths(collectAddresses(tt.value, tt.seed)))
		})
	}
}

// A cycle must stop at the depth limit instead of looping.
func TestCollectAddresses_TypedValueCycleStops(t *testing.T) {
	t.Parallel()

	type node struct {
		Next *node
	}

	n := &node{}
	n.Next = n

	assert.Empty(t, collectAddresses(experimentalanalyzer.YamlField{Value: n}, ""))
}

// This follows a real instruction through the analyzer: the known account and
// the known new owner get labels, and the unknown authority does not.
func TestParameterAnalyzer_ResolvesTypedSolanaValues(t *testing.T) {
	t.Parallel()

	inst, owner, config, _ := transferOwnership()

	ds := store(t,
		ref(t, solanaSel, owner.String(), "Timelock", "1.0.0", "ops"),
		ref(t, solanaSel, config.String(), "TimelockConfig", "1.0.0", ""),
	)

	tests := []struct {
		name  string
		param fakeParam
		want  []string
	}{
		{
			name:  "new owner",
			param: fakeParam{name: "ProposedOwner", value: experimentalanalyzer.YamlField{Value: inst.ProposedOwner}},
			want:  []string{"Timelock 1.0.0 (ops) on solana-mainnet"},
		},
		{
			name:  "accounts",
			param: fakeParam{name: "AccountMetaSlice", value: experimentalanalyzer.YamlField{Value: inst.AccountMetaSlice}},
			want:  []string{"[0].PublicKey → TimelockConfig 1.0.0 on solana-mainnet"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			call := fakeCall{to: owner.String(), name: "transferOwnership",
				inputs: []analyzer.DecodedParameter{tt.param}}

			anns, err := (&ParameterAnalyzer{resolver: NewResolver()}).Analyze(
				context.Background(), paramRequest(t, ds, call), tt.param)
			require.NoError(t, err)
			assert.Equal(t, tt.want, annValues(anns))
		})
	}
}
