package addressresolver

import (
	"encoding/hex"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	experimentalanalyzer "github.com/smartcontractkit/chainlink-deployments-framework/experimental/analyzer"
)

func paths(cands []candidate) []string {
	out := make([]string, 0, len(cands))
	for _, c := range cands {
		out = append(out, c.path+"="+c.addr)
	}

	return out
}

func TestCollectAddresses_TopLevel(t *testing.T) {
	t.Parallel()

	addr := "0x6f6C373d09C07425BaAE72317863d7F6bb731e37"
	got := collectAddresses(experimentalanalyzer.AddressField{Value: addr}, "")

	assert.Equal(t, []string{"=" + addr}, paths(got))
}

// The seed path names the enclosing parameter, which is how a call-level
// annotation says which argument an address came from.
func TestCollectAddresses_SeedPathNamesParameter(t *testing.T) {
	t.Parallel()

	addr := "0x6f6C373d09C07425BaAE72317863d7F6bb731e37"

	got := collectAddresses(experimentalanalyzer.AddressField{Value: addr}, "administrator")
	assert.Equal(t, []string{"administrator=" + addr}, paths(got))

	nested := experimentalanalyzer.ArrayField{Elements: []experimentalanalyzer.FieldValue{
		experimentalanalyzer.StructField{Fields: []experimentalanalyzer.NamedField{
			{Name: "remotePool", Value: experimentalanalyzer.AddressField{Value: addr}},
		}},
	}}
	assert.Equal(t,
		[]string{"updates[0].remotePool=" + addr},
		paths(collectAddresses(nested, "updates")),
	)
}

// applyChainUpdates-shaped calldata: an array of structs, each holding an
// address and a nested array of addresses. These nested addresses are exactly
// what a signer currently cannot identify.
func TestCollectAddresses_NestedStructsAndArrays(t *testing.T) {
	t.Parallel()

	pool := "0x1111111111111111111111111111111111111111"
	remoteA := "0x2222222222222222222222222222222222222222"
	remoteB := "0x3333333333333333333333333333333333333333"

	value := experimentalanalyzer.ArrayField{
		Elements: []experimentalanalyzer.FieldValue{
			experimentalanalyzer.StructField{
				Fields: []experimentalanalyzer.NamedField{
					{Name: "remotePool", Value: experimentalanalyzer.AddressField{Value: pool}},
					{Name: "remoteTokens", Value: experimentalanalyzer.ArrayField{
						Elements: []experimentalanalyzer.FieldValue{
							experimentalanalyzer.AddressField{Value: remoteA},
							experimentalanalyzer.AddressField{Value: remoteB},
						},
					}},
					// Scalars must not be collected as addresses.
					{Name: "rate", Value: experimentalanalyzer.SimpleField{Value: "10800"}},
				},
			},
		},
	}

	assert.Equal(t, []string{
		"[0].remotePool=" + pool,
		"[0].remoteTokens[0]=" + remoteA,
		"[0].remoteTokens[1]=" + remoteB,
	}, paths(collectAddresses(value, "")))
}

// Only the EVM decoder emits AddressField; Solana, Aptos and Canton values
// arrive as YAML/simple values, so the walk must reach into those too.
func TestCollectAddresses_YamlAndSimple(t *testing.T) {
	t.Parallel()

	solana := "41FGToCmdaWa1dgZLKFAjvmx6e6AjVTX7SVRibvsMGVB"
	canton := "0x7458a84ed556551b1c65cfb75e34970b312b1e33211fc30ee3e20616e4eb5714"

	value := experimentalanalyzer.YamlField{Value: map[string]any{
		"pool": solana,
		"nested": []any{
			map[string]any{"admin": canton},
			"short", // below the address length floor
		},
	}}

	// Order is asserted exactly, not as a set: map keys are visited in sorted
	// order so the rendered annotations are stable between runs.
	want := []string{
		"nested[0].admin=" + canton,
		"pool=" + solana,
	}
	assert.Equal(t, want, paths(collectAddresses(value, "")))

	// Go randomises map iteration, so a single pass could pass by luck.
	for range 50 {
		assert.Equal(t, want, paths(collectAddresses(value, "")))
	}
}

// A map with many keys makes accidental ordering vanishingly unlikely, so this
// pins the sort rather than the hash seed.
func TestCollectAddresses_MapOrderIsDeterministic(t *testing.T) {
	t.Parallel()

	m := map[string]any{}
	want := make([]string, 0, 12)

	for i := range 12 {
		// Distinct, address-shaped values, one per key.
		addr := "0x" + strconv.Itoa(i) + "111111111111111111111111111111111111111"
		key := "k" + string(rune('a'+i))
		m[key] = addr
		want = append(want, key+"="+addr)
	}

	value := experimentalanalyzer.YamlField{Value: m}

	for range 20 {
		assert.Equal(t, want, paths(collectAddresses(value, "")))
	}
}

// A `bytes` parameter carrying an address reaches us as raw bytes: an
// ABI-encoded address is a 32-byte word, and a packed one is 20 bytes. Both
// must be collected so the resolver can label them.
func TestCollectAddresses_BytesFieldAddresses(t *testing.T) {
	t.Parallel()

	encoded := mustDecodeHex(t, "0000000000000000000000008481657529cdfbf4a8a6fe240bf556ccaf935f5b")
	raw := mustDecodeHex(t, "8481657529cdfbf4a8a6fe240bf556ccaf935f5b")

	value := experimentalanalyzer.StructField{
		Fields: []experimentalanalyzer.NamedField{
			{Name: "remotePoolAddress", Value: experimentalanalyzer.BytesField{Value: encoded}},
			{Name: "remoteTokenAddress", Value: experimentalanalyzer.BytesField{Value: raw}},
		},
	}

	assert.Equal(t, []string{
		"remotePoolAddress=0x0000000000000000000000008481657529cdfbf4a8a6fe240bf556ccaf935f5b",
		"remoteTokenAddress=0x8481657529cdfbf4a8a6fe240bf556ccaf935f5b",
	}, paths(collectAddresses(value, "")))
}

func TestCollectAddresses_IgnoresNonAddressKinds(t *testing.T) {
	t.Parallel()

	value := experimentalanalyzer.StructField{
		Fields: []experimentalanalyzer.NamedField{
			{Name: "sel", Value: experimentalanalyzer.ChainSelectorField{Value: baseSel}},
			{Name: "blob", Value: experimentalanalyzer.BytesField{Value: []byte{1, 2, 3}}},
			// A long blob is not hex-encoded and scanned; only address-length
			// byte fields are considered.
			{Name: "message", Value: experimentalanalyzer.BytesField{Value: make([]byte, 64)}},
			{Name: "n", Value: experimentalanalyzer.SimpleField{Value: "42"}},
		},
	}

	assert.Empty(t, collectAddresses(value, ""))
}

func mustDecodeHex(t *testing.T, s string) []byte {
	t.Helper()

	b, err := hex.DecodeString(s)
	require.NoError(t, err)

	return b
}

func TestCollectAddresses_NilAndUnknown(t *testing.T) {
	t.Parallel()

	assert.Empty(t, collectAddresses(nil, ""))
	assert.Empty(t, collectAddresses(12345, ""))
}

// Deeply self-nested values must terminate rather than recurse forever.
func TestCollectAddresses_DepthBounded(t *testing.T) {
	t.Parallel()

	var v any = experimentalanalyzer.AddressField{
		Value: "0x1111111111111111111111111111111111111111",
	}
	for range maxWalkDepth + 10 {
		v = experimentalanalyzer.ArrayField{Elements: []experimentalanalyzer.FieldValue{v.(experimentalanalyzer.FieldValue)}}
	}

	assert.Empty(t, collectAddresses(v, ""), "value past the depth bound is dropped")
}

func TestDedupe(t *testing.T) {
	t.Parallel()

	addr := "0x1111111111111111111111111111111111111111"
	got := dedupe([]candidate{
		{path: "a", addr: addr},
		{path: "a", addr: addr},
		// Same address at a different location is a distinct finding.
		{path: "b", addr: addr},
		// Hex casing must not defeat dedupe.
		{path: "b", addr: "0X1111111111111111111111111111111111111111"},
	})

	assert.Equal(t, []string{"a=" + addr, "b=" + addr}, paths(got))
}

// Dedupe must apply the same normalisation as lookup: hex folds case, base58
// does not. Lower-casing everything would merge two distinct Solana addresses.
func TestDedupe_Base58IsCaseSensitive(t *testing.T) {
	t.Parallel()

	lower := "41fgtocmdawa1dgzlkfajvmx6e6ajvtx7svribvsmgvb"
	mixed := "41FGToCmdaWa1dgZLKFAjvmx6e6AjVTX7SVRibvsMGVB"

	got := dedupe([]candidate{
		{path: "pool", addr: mixed},
		{path: "pool", addr: lower},
	})

	assert.Equal(t, []string{"pool=" + mixed, "pool=" + lower}, paths(got),
		"base58 addresses differing only by case are distinct")
}

func TestCollectAddresses_EntryChain(t *testing.T) {
	t.Parallel()

	const (
		addr1 = "0x1111111111111111111111111111111111111111"
		addr2 = "0x2222222222222222222222222222222222222222"
		addr3 = "0x3333333333333333333333333333333333333333"
	)

	tests := []struct {
		name   string
		value  any
		chains map[string]uint64 // address to the chain selector it was found under
	}{
		{
			name: "typed selector",
			value: experimentalanalyzer.StructField{Fields: []experimentalanalyzer.NamedField{
				{Name: "DestChainSelector", Value: experimentalanalyzer.ChainSelectorField{Value: ethSel}},
				{Name: "Router", Value: experimentalanalyzer.AddressField{Value: addr1}},
			}},
			chains: map[string]uint64{addr1: ethSel},
		},
		{
			name: "selector decoded as a plain number",
			value: experimentalanalyzer.StructField{Fields: []experimentalanalyzer.NamedField{
				{Name: "remoteChainSelector", Value: experimentalanalyzer.SimpleField{Value: "5009297550715157269"}},
				{Name: "router", Value: experimentalanalyzer.AddressField{Value: addr1}},
			}},
			chains: map[string]uint64{addr1: ethSel},
		},
		{
			name: "no selector",
			value: experimentalanalyzer.StructField{Fields: []experimentalanalyzer.NamedField{
				{Name: "Router", Value: experimentalanalyzer.AddressField{Value: addr1}},
			}},
			chains: map[string]uint64{addr1: 0},
		},
		{
			name: "selector that is not a number",
			value: experimentalanalyzer.StructField{Fields: []experimentalanalyzer.NamedField{
				{Name: "DestChainSelector", Value: experimentalanalyzer.SimpleField{Value: "unknown"}},
				{Name: "Router", Value: experimentalanalyzer.AddressField{Value: addr1}},
			}},
			chains: map[string]uint64{addr1: 0},
		},
		{
			name: "nearest struct wins and a sibling entry is not affected",
			value: experimentalanalyzer.ArrayField{Elements: []experimentalanalyzer.FieldValue{
				experimentalanalyzer.StructField{Fields: []experimentalanalyzer.NamedField{
					{Name: "DestChainSelector", Value: experimentalanalyzer.ChainSelectorField{Value: ethSel}},
					{Name: "Router", Value: experimentalanalyzer.AddressField{Value: addr1}},
					{Name: "Config", Value: experimentalanalyzer.StructField{Fields: []experimentalanalyzer.NamedField{
						{Name: "Router", Value: experimentalanalyzer.AddressField{Value: addr2}},
					}}},
				}},
				experimentalanalyzer.StructField{Fields: []experimentalanalyzer.NamedField{
					{Name: "Router", Value: experimentalanalyzer.AddressField{Value: addr3}},
				}},
			}},
			chains: map[string]uint64{addr1: ethSel, addr2: ethSel, addr3: 0},
		},
		{
			name: "typed Go struct, as the Solana decoder emits it",
			value: experimentalanalyzer.YamlField{Value: []typedEntry{
				{RemoteChainSelector: ethSel, Router: addr1},
				{Router: addr2},
			}},
			chains: map[string]uint64{addr1: ethSel, addr2: 0},
		},
		{
			name: "typed Go struct whose selector is a pointer or a string",
			value: experimentalanalyzer.YamlField{Value: []any{
				typedPtrEntry{DestChainSelector: ptr(ethSel), Router: addr1},
				typedStringEntry{DestChainSelector: "5009297550715157269", Router: addr2},
			}},
			chains: map[string]uint64{addr1: ethSel, addr2: ethSel},
		},
		{
			name: "nested typed struct selector overrides its parent",
			value: experimentalanalyzer.YamlField{Value: typedOuter{
				RemoteChainSelector: ethSel,
				Router:              addr1,
				Inner:               typedEntry{RemoteChainSelector: solanaSel, Router: addr2},
			}},
			chains: map[string]uint64{addr1: ethSel, addr2: solanaSel},
		},
		{
			name: "maps reached through reflection",
			value: experimentalanalyzer.YamlField{Value: typedMapOuter{
				RemoteChainSelector: ethSel,
				Router:              addr1,
				Items: []map[string]any{
					{"remoteChainSelector": solanaSel, "router": addr2},
					{"router": addr3},
				},
			}},
			chains: map[string]uint64{addr1: ethSel, addr2: solanaSel, addr3: ethSel},
		},
		{
			name: "raw map",
			value: experimentalanalyzer.YamlField{Value: map[string]any{
				"remoteChainSelector": ethSel,
				"router":              addr1,
			}},
			chains: map[string]uint64{addr1: ethSel},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := map[string]uint64{}
			for _, c := range collectAddresses(tt.value, "") {
				got[c.addr] = c.chain
			}

			assert.Equal(t, tt.chains, got)
		})
	}
}

type typedEntry struct {
	RemoteChainSelector uint64
	Router              string
}

type typedPtrEntry struct {
	DestChainSelector *uint64
	Router            string
}

type typedStringEntry struct {
	DestChainSelector string
	Router            string
}

type typedOuter struct {
	RemoteChainSelector uint64
	Router              string
	Inner               typedEntry
}

type typedMapOuter struct {
	RemoteChainSelector uint64
	Router              string
	Items               []map[string]any
}

func ptr[T any](v T) *T { return &v }

// A selector that points to itself must not hang the walk.
func TestCollectAddresses_CyclicSelector(t *testing.T) {
	t.Parallel()

	var cycle any
	cycle = &cycle

	done := make(chan []candidate, 1)

	go func() {
		done <- collectAddresses(experimentalanalyzer.YamlField{Value: map[string]any{
			"remoteChainSelector": cycle,
			"router":              "0x1111111111111111111111111111111111111111",
		}}, "")
	}()

	select {
	case got := <-done:
		require.Len(t, got, 1)
		assert.Zero(t, got[0].chain, "a selector that cannot be read names no chain")
	case <-time.After(5 * time.Second):
		t.Fatal("collectAddresses did not return for a selector that points to itself")
	}
}
