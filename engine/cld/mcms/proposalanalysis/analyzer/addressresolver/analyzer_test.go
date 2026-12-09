package addressresolver

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/smartcontractkit/chainlink-deployments-framework/chain"
	"github.com/smartcontractkit/chainlink-deployments-framework/datastore"
	cldfdomain "github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/domain"
	"github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/mcms/proposalanalysis/analyzer"
	"github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/mcms/proposalanalysis/renderer"
	experimentalanalyzer "github.com/smartcontractkit/chainlink-deployments-framework/experimental/analyzer"
)

// Minimal decoded-proposal fakes. The framework's own implementations are
// unexported, and these interfaces are small.

type fakeProposal struct {
	batches []analyzer.DecodedBatchOperation
}

func (p fakeProposal) BatchOperations() analyzer.DecodedBatchOperations { return p.batches }

type fakeBatch struct {
	sel   uint64
	calls []analyzer.DecodedCall
}

func (b fakeBatch) ChainSelector() uint64        { return b.sel }
func (b fakeBatch) Calls() analyzer.DecodedCalls { return b.calls }

type fakeCall struct {
	to              string
	name            string
	inputs          []analyzer.DecodedParameter
	outputs         []analyzer.DecodedParameter
	contractType    string
	contractVersion string
}

func (c fakeCall) To() string                          { return c.to }
func (c fakeCall) Name() string                        { return c.name }
func (c fakeCall) Inputs() analyzer.DecodedParameters  { return c.inputs }
func (c fakeCall) Outputs() analyzer.DecodedParameters { return c.outputs }
func (c fakeCall) Data() []byte                        { return nil }
func (c fakeCall) AdditionalFields() json.RawMessage   { return nil }
func (c fakeCall) ContractType() string                { return c.contractType }
func (c fakeCall) ContractVersion() string             { return c.contractVersion }

type fakeParam struct {
	name  string
	ptype string
	value any
}

func (p fakeParam) Name() string  { return p.name }
func (p fakeParam) Type() string  { return p.ptype }
func (p fakeParam) Value() any    { return p.value }
func (p fakeParam) RawValue() any { return p.value }

func execCtx(ds datastore.DataStore) analyzer.ExecutionContext {
	return analyzer.NewExecutionContextNode(
		cldfdomain.NewDomain("", "ccv"), "prod_mainnet", chain.BlockChains{}, ds,
	)
}

// callRequest builds a call-level analyze request against ds, on baseSel.
func callRequest(t *testing.T, ds datastore.DataStore, call analyzer.DecodedCall,
) analyzer.AnalyzeRequest[analyzer.CallAnalyzerContext] {
	t.Helper()

	batch := fakeBatch{sel: baseSel, calls: []analyzer.DecodedCall{call}}

	return analyzer.AnalyzeRequest[analyzer.CallAnalyzerContext]{
		AnalyzerContext: analyzer.NewCallAnalyzerContextNode(
			fakeProposal{batches: []analyzer.DecodedBatchOperation{batch}}, batch,
		),
		AnalyzeEnvelope: analyzer.AnalyzeEnvelope{ExecutionContext: execCtx(ds)},
	}
}

// paramRequest builds a parameter-level analyze request against ds, on baseSel.
func paramRequest(t *testing.T, ds datastore.DataStore, call analyzer.DecodedCall,
) analyzer.AnalyzeRequest[analyzer.ParameterAnalyzerContext] {
	t.Helper()

	batch := fakeBatch{sel: baseSel, calls: []analyzer.DecodedCall{call}}

	return analyzer.AnalyzeRequest[analyzer.ParameterAnalyzerContext]{
		AnalyzerContext: analyzer.NewParameterAnalyzerContextNode(
			fakeProposal{batches: []analyzer.DecodedBatchOperation{batch}}, batch, call,
		),
		AnalyzeEnvelope: analyzer.AnalyzeEnvelope{ExecutionContext: execCtx(ds)},
	}
}

// annValues renders annotation values as "path → label" for compact assertions.
func annValues(anns analyzer.Annotations) []string {
	out := make([]string, 0, len(anns))
	for _, a := range anns {
		pv := a.Value().(analyzer.PathValue)
		if pv.Path == "" {
			out = append(out, pv.Value.(string))
		} else {
			out = append(out, pv.Path+" → "+pv.Value.(string))
		}
	}

	return out
}

// This mirrors the real applyChainUpdates shape: addresses nested inside an
// array of structs, which a signer currently cannot identify at all.
func TestParameterAnalyzer_ResolvesNestedAddresses(t *testing.T) {
	t.Parallel()

	pool := "0x1111111111111111111111111111111111111111"
	remote := "0x2222222222222222222222222222222222222222"
	unknown := "0x9999999999999999999999999999999999999999"

	ds := store(t,
		ref(t, baseSel, pool, "BurnMintTokenPool", "1.6.0", "CLLCCIP"),
		ref(t, solanaSel, remote, "Router", "1.2.0", ""),
	)

	param := fakeParam{name: "updates", ptype: "tuple[]", value: experimentalanalyzer.ArrayField{
		Elements: []experimentalanalyzer.FieldValue{
			experimentalanalyzer.StructField{Fields: []experimentalanalyzer.NamedField{
				{Name: "localPool", Value: experimentalanalyzer.AddressField{Value: pool}},
				{Name: "remoteRouter", Value: experimentalanalyzer.AddressField{Value: remote}},
				{Name: "thirdParty", Value: experimentalanalyzer.AddressField{Value: unknown}},
			}},
		},
	}}

	call := fakeCall{to: pool, name: "applyChainUpdates",
		inputs: []analyzer.DecodedParameter{param}}

	a := &ParameterAnalyzer{resolver: NewResolver()}
	req := paramRequest(t, ds, call)
	require.True(t, a.CanAnalyze(context.Background(), req, param))

	anns, err := a.Analyze(context.Background(), req, param)
	require.NoError(t, err)

	for _, ann := range anns {
		assert.Equal(t, AnnotationAddress, ann.Name())
	}

	// Paths are relative to the parameter. The local pool resolves plainly, the
	// remote router is labelled with its chain, and the third-party address is
	// left alone rather than guessed at.
	assert.Equal(t, []string{
		"[0].localPool → BurnMintTokenPool 1.6.0 (CLLCCIP)",
		"[0].remoteRouter → Router 1.2.0 on solana-mainnet",
	}, annValues(anns))
}

// A `bytes` parameter carrying an ABI-encoded address is how a remote pool or
// token address reaches the decoder. Before the fix it rendered as a 32-byte
// padded hex word with no label at all.
func TestParameterAnalyzer_ResolvesABIEncodedBytesAddress(t *testing.T) {
	t.Parallel()

	pool := "0x8481657529CDFBF4A8A6FE240bf556CCAf935f5b"
	encoded := mustDecodeHex(t, "0000000000000000000000008481657529cdfbf4a8a6fe240bf556ccaf935f5b")

	ds := store(t, ref(t, baseSel, pool, "SiloedLockReleaseTokenPool", "2.0.0", ""))

	param := fakeParam{name: "remotePoolAddress", ptype: "bytes",
		value: experimentalanalyzer.BytesField{Value: encoded}}
	call := fakeCall{to: "0x9999999999999999999999999999999999999999",
		name: "addRemotePool", inputs: []analyzer.DecodedParameter{param}}

	anns, err := (&ParameterAnalyzer{resolver: NewResolver()}).Analyze(
		context.Background(), paramRequest(t, ds, call), param)
	require.NoError(t, err)
	assert.Equal(t, []string{"SiloedLockReleaseTokenPool 2.0.0"}, annValues(anns))
}

// Remote contracts are looked up on the chain their entry names. A local one in
// the same entry, such as the router in a source chain config, stays unflagged.
func TestParameterAnalyzer_EntryChain(t *testing.T) {
	t.Parallel()

	router := "0x1111111111111111111111111111111111111111"
	offRamp := "0x2222222222222222222222222222222222222222"
	onRamp := "0x3333333333333333333333333333333333333333"

	ds := store(t,
		ref(t, baseSel, router, "Router", "1.2.0", ""),
		ref(t, ethSel, offRamp, "OffRamp", "2.0.0", ""),
		ref(t, solanaSel, onRamp, "OnRamp", "2.0.0", ""),
	)

	param := fakeParam{name: "updates", ptype: "tuple[]", value: experimentalanalyzer.ArrayField{
		Elements: []experimentalanalyzer.FieldValue{
			experimentalanalyzer.StructField{Fields: []experimentalanalyzer.NamedField{
				{Name: "DestChainSelector", Value: experimentalanalyzer.ChainSelectorField{Value: ethSel}},
				{Name: "Router", Value: experimentalanalyzer.AddressField{Value: router}},
				{Name: "OffRamp", Value: experimentalanalyzer.AddressField{Value: offRamp}},
				{Name: "OnRamp", Value: experimentalanalyzer.AddressField{Value: onRamp}},
			}},
		},
	}}
	call := fakeCall{to: router, name: "applyUpdates", inputs: []analyzer.DecodedParameter{param}}

	anns, err := (&ParameterAnalyzer{resolver: NewResolver()}).Analyze(
		context.Background(), paramRequest(t, ds, call), param)
	require.NoError(t, err)

	assert.Equal(t, []string{
		"[0].Router → Router 1.2.0",
		"[0].OffRamp → OffRamp 2.0.0 on ethereum-mainnet",
		"[0].OnRamp → \u26a0\ufe0f OnRamp 2.0.0 on solana-mainnet, not ethereum-mainnet",
	}, annValues(anns))
}

// An entry can name the batch's own chain. An address that is not on that chain
// is still flagged.
func TestParameterAnalyzer_EntryChainIsBatchChain(t *testing.T) {
	t.Parallel()

	onRamp := "0x3333333333333333333333333333333333333333"
	ds := store(t, ref(t, solanaSel, onRamp, "OnRamp", "2.0.0", ""))

	param := fakeParam{name: "updates", ptype: "tuple[]", value: experimentalanalyzer.ArrayField{
		Elements: []experimentalanalyzer.FieldValue{
			experimentalanalyzer.StructField{Fields: []experimentalanalyzer.NamedField{
				{Name: "DestChainSelector", Value: experimentalanalyzer.ChainSelectorField{Value: baseSel}},
				{Name: "OnRamp", Value: experimentalanalyzer.AddressField{Value: onRamp}},
			}},
		},
	}}
	call := fakeCall{to: "0x9999999999999999999999999999999999999999",
		name: "applyUpdates", inputs: []analyzer.DecodedParameter{param}}

	anns, err := (&ParameterAnalyzer{resolver: NewResolver()}).Analyze(
		context.Background(), paramRequest(t, ds, call), param)
	require.NoError(t, err)

	assert.Equal(t, []string{
		"[0].OnRamp → \u26a0\ufe0f OnRamp 2.0.0 on solana-mainnet, not ethereum-mainnet-base-1",
	}, annValues(anns))
}

// A typed Go struct, as the Solana decoder emits it, names its chain the same way.
func TestParameterAnalyzer_EntryChainTypedStruct(t *testing.T) {
	t.Parallel()

	offRamp := "0x2222222222222222222222222222222222222222"
	ds := store(t, ref(t, ethSel, offRamp, "OffRamp", "2.0.0", ""))

	param := fakeParam{name: "args", ptype: "struct", value: experimentalanalyzer.YamlField{
		Value: typedEntry{RemoteChainSelector: ethSel, Router: offRamp},
	}}
	call := fakeCall{to: "0x9999999999999999999999999999999999999999",
		name: "configure", inputs: []analyzer.DecodedParameter{param}}

	anns, err := (&ParameterAnalyzer{resolver: NewResolver()}).Analyze(
		context.Background(), paramRequest(t, ds, call), param)
	require.NoError(t, err)

	assert.Equal(t, []string{"Router → OffRamp 2.0.0 on ethereum-mainnet"}, annValues(anns))
}

// An address in a `bytes` value is looked up on the entry's chain through its
// 20-byte form, in the same way as on the batch's chain.
func TestParameterAnalyzer_EntryChainABIEncodedBytes(t *testing.T) {
	t.Parallel()

	pool := "0x8481657529CDFBF4A8A6FE240bf556CCAf935f5b"
	encoded := mustDecodeHex(t, "0000000000000000000000008481657529cdfbf4a8a6fe240bf556ccaf935f5b")

	tests := []struct {
		name string
		refs []datastore.AddressRef
		want string
	}{
		{
			name: "on the entry chain",
			refs: []datastore.AddressRef{ref(t, ethSel, pool, "BurnMintTokenPool", "2.0.0", "")},
			want: "[0].RemotePoolAddress → BurnMintTokenPool 2.0.0 on ethereum-mainnet",
		},
		{
			name: "only on another chain",
			refs: []datastore.AddressRef{ref(t, arbSel, pool, "BurnMintTokenPool", "2.0.0", "")},
			want: "[0].RemotePoolAddress → \u26a0\ufe0f BurnMintTokenPool 2.0.0 on ethereum-mainnet-arbitrum-1, not ethereum-mainnet",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			param := fakeParam{name: "updates", ptype: "tuple[]", value: experimentalanalyzer.ArrayField{
				Elements: []experimentalanalyzer.FieldValue{
					experimentalanalyzer.StructField{Fields: []experimentalanalyzer.NamedField{
						{Name: "RemoteChainSelector", Value: experimentalanalyzer.ChainSelectorField{Value: ethSel}},
						{Name: "RemotePoolAddress", Value: experimentalanalyzer.BytesField{Value: encoded}},
					}},
				},
			}}
			call := fakeCall{to: "0x9999999999999999999999999999999999999999",
				name: "applyChainUpdates", inputs: []analyzer.DecodedParameter{param}}

			anns, err := (&ParameterAnalyzer{resolver: NewResolver()}).Analyze(
				context.Background(), paramRequest(t, store(t, tt.refs...), call), param)
			require.NoError(t, err)
			assert.Equal(t, []string{tt.want}, annValues(anns))
		})
	}
}

// A plain top-level address parameter needs no path prefix.
func TestParameterAnalyzer_TopLevelAddressHasNoPath(t *testing.T) {
	t.Parallel()

	addr := "0x1111111111111111111111111111111111111111"
	ds := store(t, ref(t, baseSel, addr, "RBACTimelock", "1.0.0", "RMNMCMS"))

	param := fakeParam{name: "administrator", ptype: "address",
		value: experimentalanalyzer.AddressField{Value: addr}}
	call := fakeCall{to: "0x9999999999999999999999999999999999999999",
		name: "proposeAdministrator", inputs: []analyzer.DecodedParameter{param}}

	anns, err := (&ParameterAnalyzer{resolver: NewResolver()}).Analyze(
		context.Background(), paramRequest(t, ds, call), param)
	require.NoError(t, err)
	assert.Equal(t, []string{"RBACTimelock 1.0.0 (RMNMCMS)"}, annValues(anns))
}

func TestParameterAnalyzer_SkipsUnknownAddress(t *testing.T) {
	t.Parallel()

	ds := store(t, ref(t, baseSel, "0x1111111111111111111111111111111111111111", "Router", "1.2.0", ""))

	param := fakeParam{name: "who", ptype: "address",
		value: experimentalanalyzer.AddressField{Value: "0x8888888888888888888888888888888888888888"}}
	call := fakeCall{to: "0x9999999999999999999999999999999999999999", name: "doThing",
		inputs: []analyzer.DecodedParameter{param}}

	anns, err := (&ParameterAnalyzer{resolver: NewResolver()}).Analyze(
		context.Background(), paramRequest(t, ds, call), param)
	require.NoError(t, err)
	assert.Empty(t, anns)
}

// Real CCV prod_mainnet record whose qualifier merely restates the address.
func TestTargetAnalyzer_ResolvesTargetAndDropsNoisyQualifier(t *testing.T) {
	t.Parallel()

	target := "0x6f6C373d09C07425BaAE72317863d7F6bb731e37"
	ds := store(t, ref(t, baseSel, target, "TokenAdminRegistry", "1.5.0",
		"0x6f6C373d09C07425BaAE72317863d7F6bb731e37-TokenAdminRegistry"))

	call := fakeCall{to: target, name: "proposeAdministrator"}

	a := &TargetAnalyzer{resolver: NewResolver()}
	req := callRequest(t, ds, call)
	require.True(t, a.CanAnalyze(context.Background(), req, call))

	anns, err := a.Analyze(context.Background(), req, call)
	require.NoError(t, err)
	require.Len(t, anns, 1)
	assert.Equal(t, AnnotationTarget, anns[0].Name())
	assert.Equal(t, "TokenAdminRegistry 1.5.0", anns[0].Value())
}

func TestTargetAnalyzer_SkipsUnknownTarget(t *testing.T) {
	t.Parallel()

	ds := store(t, ref(t, baseSel, "0x1111111111111111111111111111111111111111", "Router", "1.2.0", ""))
	call := fakeCall{to: "0x9999999999999999999999999999999999999999", name: "doThing"}

	anns, err := (&TargetAnalyzer{resolver: NewResolver()}).Analyze(
		context.Background(), callRequest(t, ds, call), call)
	require.NoError(t, err)
	assert.Empty(t, anns)
}

// The renderer already prints contract type and version on the call line, so the
// target annotation must appear only when it adds something.
func TestTargetAnalyzer_SuppressesRedundantAnnotation(t *testing.T) {
	t.Parallel()

	addr := "0x1111111111111111111111111111111111111111"

	tests := []struct {
		name         string
		ref          datastore.AddressRef
		contractType string
		contractVer  string
		want         string // "" means no annotation expected
	}{
		{
			name:         "identical to call line is suppressed",
			ref:          ref(t, baseSel, addr, "BurnMintTokenPool", "1.6.0", ""),
			contractType: "BurnMintTokenPool", contractVer: "1.6.0",
			want: "",
		},
		{
			name:         "leading v on the call line still counts as equal",
			ref:          ref(t, baseSel, addr, "OnRamp", "1.5.0", ""),
			contractType: "OnRamp", contractVer: "v1.5.0",
			want: "",
		},
		{
			name:         "uppercase V prefix also counts as equal",
			ref:          ref(t, baseSel, addr, "OnRamp", "1.5.0", ""),
			contractType: "OnRamp", contractVer: "V1.5.0",
			want: "",
		},
		{
			name:         "surrounding whitespace does not defeat the comparison",
			ref:          ref(t, baseSel, addr, "OnRamp", "1.5.0", ""),
			contractType: " OnRamp ", contractVer: " v1.5.0 ",
			want: "",
		},
		{
			name:         "qualifier is new information",
			ref:          ref(t, baseSel, addr, "BurnMintTokenPool", "1.6.0", "CLLCCIP"),
			contractType: "BurnMintTokenPool", contractVer: "1.6.0",
			want: "BurnMintTokenPool 1.6.0 (CLLCCIP)",
		},
		{
			// The qualifier is the token address. It tells this pool apart from
			// the other pools of the same type and version, so it must show.
			name: "qualifier with a different address is new information",
			ref: ref(t, baseSel, addr, "BurnMintTokenPool", "1.6.0",
				"0x8c413322B8DEE6a48830Bb7C9aE6c82e5bAf0205"),
			contractType: "BurnMintTokenPool", contractVer: "1.6.0",
			want: "BurnMintTokenPool 1.6.0 (0x8c413322B8DEE6a48830Bb7C9aE6c82e5bAf0205)",
		},
		{
			name:         "differing version is worth surfacing",
			ref:          ref(t, baseSel, addr, "BurnMintTokenPool", "1.6.0", ""),
			contractType: "BurnMintTokenPool", contractVer: "1.5.0",
			want: "BurnMintTokenPool 1.6.0",
		},
		{
			name:         "unresolved call line is worth surfacing",
			ref:          ref(t, baseSel, addr, "BurnMintTokenPool", "1.6.0", ""),
			contractType: "", contractVer: "",
			want: "BurnMintTokenPool 1.6.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			call := fakeCall{to: addr, name: "doThing",
				contractType: tt.contractType, contractVersion: tt.contractVer}

			anns, err := (&TargetAnalyzer{resolver: NewResolver()}).Analyze(
				context.Background(), callRequest(t, store(t, tt.ref), call), call)
			require.NoError(t, err)

			if tt.want == "" {
				assert.Empty(t, anns)

				return
			}

			require.Len(t, anns, 1)
			assert.Equal(t, tt.want, anns[0].Value())
		})
	}
}

// A cross-chain target must never be suppressed, since the call line cannot show
// that the contract lives on a different chain.
func TestTargetAnalyzer_CrossChainNeverSuppressed(t *testing.T) {
	t.Parallel()

	addr := "0x1111111111111111111111111111111111111111"
	ds := store(t, ref(t, solanaSel, addr, "BurnMintTokenPool", "1.6.0", ""))

	call := fakeCall{to: addr, name: "doThing",
		contractType: "BurnMintTokenPool", contractVersion: "1.6.0"}

	anns, err := (&TargetAnalyzer{resolver: NewResolver()}).Analyze(
		context.Background(), callRequest(t, ds, call), call)
	require.NoError(t, err)
	require.Len(t, anns, 1)
	assert.Equal(t, "BurnMintTokenPool 1.6.0 on solana-mainnet", anns[0].Value())
}

// The registry picks an analyzer's level by type switch, so each must satisfy
// exactly one analyzer interface.
func TestAnalyzers_RegisterAtDistinctLevels(t *testing.T) {
	t.Parallel()

	as := Analyzers()
	require.Len(t, as, 2)

	_, isParam := as[0].(analyzer.ParameterAnalyzer)
	assert.True(t, isParam)
	_, isCall := as[1].(analyzer.CallAnalyzer)
	assert.True(t, isCall)

	assert.Equal(t, ParameterAnalyzerID, as[0].ID())
	assert.Equal(t, TargetAnalyzerID, as[1].ID())
	assert.Empty(t, as[0].Dependencies())
	assert.Empty(t, as[1].Dependencies())
}

// End-to-end: attach the annotations the way the engine does, then render with
// the real markdown renderer, proving a signer sees the resolved name next to
// each parameter's raw value.
func TestRendersResolvedNamesInlineInMarkdown(t *testing.T) {
	t.Parallel()

	registry := "0xb7314aAA9a76BbF3c2Ec982c007c655817cf1202"
	token := "0xc11d8e60259144b4F81ecb2a3c62274E4E0CC7b5"
	admin := "0x33981eBc7443fb13e93465095Da29eA9E8786b7B"
	pool := "0x8481657529CDFBF4A8A6FE240bf556CCAf935f5b"

	ds := store(t,
		ref(t, baseSel, registry, "TokenAdminRegistry", "1.5.0", ""),
		ref(t, baseSel, token, "BurnMintERC20WithDrip", "1.5.0", "TEST"),
		ref(t, baseSel, admin, "RBACTimelock", "1.0.0", "RMNMCMS"),
		ref(t, baseSel, pool, "SiloedLockReleaseTokenPool", "2.0.0", ""),
	)

	inputs := []analyzer.DecodedParameter{
		fakeParam{name: "localToken", ptype: "address",
			value: experimentalanalyzer.AddressField{Value: token}},
		fakeParam{name: "administrator", ptype: "address",
			value: experimentalanalyzer.AddressField{Value: admin}},
		fakeParam{name: "remotePoolAddress", ptype: "bytes",
			value: experimentalanalyzer.BytesField{
				Value: mustDecodeHex(t, "0000000000000000000000008481657529cdfbf4a8a6fe240bf556ccaf935f5b"),
			}},
	}
	call := fakeCall{to: registry, name: "proposeAdministrator", inputs: inputs,
		contractType: "TokenAdminRegistry", contractVersion: "1.5.0"}

	resolver := NewResolver()
	paramAnalyzer := &ParameterAnalyzer{resolver: resolver}

	// Build parameter nodes, annotating each as the engine's runState does.
	params := make(analyzer.AnalyzedParameters, 0, len(inputs))
	for _, in := range inputs {
		anns, err := paramAnalyzer.Analyze(context.Background(), paramRequest(t, ds, call), in)
		require.NoError(t, err)

		node := analyzer.NewAnalyzedParameterNode(in.Name(), in.Type(), in.Value())
		node.AddAnnotations(anns...)
		params = append(params, node)
	}

	callAnns, err := (&TargetAnalyzer{resolver: resolver}).Analyze(
		context.Background(), callRequest(t, ds, call), call)
	require.NoError(t, err)

	callNode := analyzer.NewAnalyzedCallNode(
		call.To(), call.Name(), params, nil, nil,
		call.ContractType(), call.ContractVersion(), nil,
	)
	callNode.AddAnnotations(callAnns...)

	proposalNode := analyzer.NewAnalyzedProposalNode(analyzer.AnalyzedBatchOperations{
		analyzer.NewAnalyzedBatchOperationNode(baseSel, analyzer.AnalyzedCalls{callNode}),
	})

	md, err := renderer.NewMarkdownRenderer()
	require.NoError(t, err)

	var out bytes.Buffer
	require.NoError(t, md.RenderTo(&out, renderer.RenderRequest{
		Domain: "ccv", EnvironmentName: "staging_testnet",
	}, proposalNode))

	rendered := out.String()
	t.Log("\n" + rendered)

	// Next to the address it names, and the raw address is still shown.
	assert.Contains(t, rendered, "<code>"+token+"</code> <sub>BurnMintERC20WithDrip 1.5.0 (TEST)</sub>")
	assert.Contains(t, rendered, "<code>"+admin+"</code> <sub>RBACTimelock 1.0.0 (RMNMCMS)</sub>")

	// A bytes parameter carrying an ABI-encoded address is labelled too.
	assert.Contains(t, rendered, "<code>0x0000000000000000000000008481657529cdfbf4a8a6fe240bf556ccaf935f5b</code> <sub>SiloedLockReleaseTokenPool 2.0.0</sub>")

	// The target repeats the call line here, so it must not add a line.
	assert.NotContains(t, rendered, "target:")
}
