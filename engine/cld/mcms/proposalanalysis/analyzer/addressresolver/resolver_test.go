package addressresolver

import (
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/smartcontractkit/chainlink-deployments-framework/datastore"
)

// These are real chain selectors, so cross-chain labels resolve to real chain
// names.
const (
	ethSel    uint64 = 5009297550715157269  // ethereum-mainnet
	baseSel   uint64 = 15971525489660198786 // ethereum-mainnet-base-1
	arbSel    uint64 = 4949039107694359620  // ethereum-mainnet-arbitrum-1
	solanaSel uint64 = 124615329519749607   // solana-mainnet
	aptosSel  uint64 = 4741433654826277614  // aptos-mainnet
)

func ref(t *testing.T, sel uint64, addr, ctype, version, qualifier string) datastore.AddressRef {
	t.Helper()

	var v *semver.Version
	if version != "" {
		parsed, err := semver.NewVersion(version)
		require.NoError(t, err)
		v = parsed
	}

	return datastore.AddressRef{
		Address:       addr,
		ChainSelector: sel,
		Type:          datastore.ContractType(ctype),
		Version:       v,
		Qualifier:     qualifier,
	}
}

func store(t *testing.T, refs ...datastore.AddressRef) datastore.DataStore {
	t.Helper()

	ds := datastore.NewMemoryDataStore()
	for _, r := range refs {
		require.NoError(t, ds.Addresses().Add(r))
	}

	return ds.Seal()
}

func TestResolve_SameChain(t *testing.T) {
	t.Parallel()

	addr := "0x6f6C373d09C07425BaAE72317863d7F6bb731e37"
	ds := store(t, ref(t, baseSel, addr, "TokenAdminRegistry", "1.5.0", ""))

	m, ok := NewResolver().Resolve(ds, baseSel, addr)
	require.True(t, ok)
	assert.True(t, m.Local)
	assert.Equal(t, "TokenAdminRegistry 1.5.0", Label(m))
}

// The datastore stores EIP-55 checksummed addresses while a decoded call target
// is whatever the proposal contained, so matching must ignore hex casing.
func TestResolve_HexCasingIgnored(t *testing.T) {
	t.Parallel()

	ds := store(t, ref(t, baseSel, "0x6f6C373d09C07425BaAE72317863d7F6bb731e37", "TokenAdminRegistry", "1.5.0", ""))

	for _, probe := range []string{
		"0x6f6c373d09c07425baae72317863d7f6bb731e37",
		"0x6F6C373D09C07425BAAE72317863D7F6BB731E37",
		"  0x6f6C373d09C07425BaAE72317863d7F6bb731e37  ",
	} {
		m, ok := NewResolver().Resolve(ds, baseSel, probe)
		require.True(t, ok, probe)
		assert.Equal(t, "TokenAdminRegistry 1.5.0", Label(m))
	}
}

// A `bytes` parameter carrying an address arrives as a 32-byte ABI word, so the
// resolver must unwrap the 12 leading zero bytes before matching the datastore's
// 20-byte record.
func TestResolve_ABIEncodedAddress(t *testing.T) {
	t.Parallel()

	addr := "0x8481657529CDFBF4A8A6FE240bf556CCAf935f5b"
	encoded := "0x0000000000000000000000008481657529cdfbf4a8a6fe240bf556ccaf935f5b"

	ds := store(t, ref(t, baseSel, addr, "SiloedLockReleaseTokenPool", "2.0.0", ""))

	m, ok := NewResolver().ResolveEncoded(ds, baseSel, encoded)
	require.True(t, ok)
	assert.True(t, m.Local)
	assert.Equal(t, "SiloedLockReleaseTokenPool 2.0.0", Label(m))
}

// A native 32-byte address, such as an Aptos or Sui one, must not take the label
// of an EVM contract, even when its leading bytes are zero like an ABI word.
func TestResolve_NativeWideAddressDoesNotAliasEVM(t *testing.T) {
	t.Parallel()

	// The long form of the Aptos address 0x1. Its low 20 bytes are 0x...01.
	aptosLong := "0x0000000000000000000000000000000000000000000000000000000000000001"
	evmLow := "0x0000000000000000000000000000000000000001"

	tests := []struct {
		name    string
		refs    []datastore.AddressRef
		resolve func(*Resolver, datastore.DataStore) (Match, bool)
		want    string // "" means no match expected
	}{
		{
			name: "native address matches its own record",
			refs: []datastore.AddressRef{
				ref(t, aptosSel, aptosLong, "AptosFramework", "1.0.0", ""),
				ref(t, baseSel, evmLow, "Precompile", "1.0.0", ""),
			},
			resolve: func(r *Resolver, ds datastore.DataStore) (Match, bool) {
				return r.Resolve(ds, aptosSel, aptosLong)
			},
			want: "AptosFramework 1.0.0",
		},
		{
			name: "native address does not match an EVM record",
			refs: []datastore.AddressRef{ref(t, baseSel, evmLow, "Precompile", "1.0.0", "")},
			resolve: func(r *Resolver, ds datastore.DataStore) (Match, bool) {
				return r.Resolve(ds, aptosSel, aptosLong)
			},
			want: "",
		},
		{
			name: "encoded value still matches an EVM record",
			refs: []datastore.AddressRef{ref(t, baseSel, evmLow, "Precompile", "1.0.0", "")},
			resolve: func(r *Resolver, ds datastore.DataStore) (Match, bool) {
				return r.ResolveEncoded(ds, baseSel, aptosLong)
			},
			want: "Precompile 1.0.0",
		},
		{
			name: "encoded value does not match a record of another family",
			refs: []datastore.AddressRef{ref(t, aptosSel, evmLow, "AptosThing", "1.0.0", "")},
			resolve: func(r *Resolver, ds datastore.DataStore) (Match, bool) {
				return r.ResolveEncoded(ds, baseSel, aptosLong)
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m, ok := tt.resolve(NewResolver(), store(t, tt.refs...))
			if tt.want == "" {
				assert.False(t, ok)

				return
			}

			require.True(t, ok)
			assert.Contains(t, Label(m), tt.want)
		})
	}
}

// A genuine 32-byte value that is not a left-padded address must not be
// misread as one, even when its low 20 bytes look address-shaped.
func TestResolve_NonAddressBytes32IsNotUnwrapped(t *testing.T) {
	t.Parallel()

	addr := "0x8481657529CDFBF4A8A6FE240bf556CCAf935f5b"
	// Same low 20 bytes, but the top 12 bytes are non-zero.
	bytes32 := "0xdeadbeefdeadbeefdeadbeef8481657529cdfbf4a8a6fe240bf556ccaf935f5b"

	ds := store(t, ref(t, baseSel, addr, "SiloedLockReleaseTokenPool", "2.0.0", ""))

	_, ok := NewResolver().ResolveEncoded(ds, baseSel, bytes32)
	assert.False(t, ok)
}

// An ABI-encoded zero address is still the zero-address sentinel.
func TestResolve_ABIEncodedZeroAddress(t *testing.T) {
	t.Parallel()

	encoded := "0x" + abiAddressPadding + "0000000000000000000000000000000000000000"
	ds := store(t, ref(t, baseSel, "0x1111111111111111111111111111111111111111", "Router", "1.2.0", ""))

	_, ok := NewResolver().ResolveEncoded(ds, baseSel, encoded)
	assert.False(t, ok)
}

// Base58 is case sensitive, so it must not be folded like hex.
func TestResolve_Base58IsCaseSensitive(t *testing.T) {
	t.Parallel()

	addr := "41FGToCmdaWa1dgZLKFAjvmx6e6AjVTX7SVRibvsMGVB"
	ds := store(t, ref(t, solanaSel, addr, "BurnMintTokenPool", "1.6.0", "CLLCCIP"))

	m, ok := NewResolver().Resolve(ds, solanaSel, addr)
	require.True(t, ok)
	assert.Equal(t, "BurnMintTokenPool 1.6.0 (CLLCCIP)", Label(m))

	_, ok = NewResolver().Resolve(ds, solanaSel, "41fgtocmdawa1dgzlkfajvmx6e6ajvtx7svribvsmgvb")
	assert.False(t, ok, "lower-cased base58 must not match")
}

// A cross-chain hit must name the owning chain, otherwise a remote contract
// reads as local to a signer.
func TestResolve_CrossChainIsLabelled(t *testing.T) {
	t.Parallel()

	addr := "0x6f6C373d09C07425BaAE72317863d7F6bb731e37"
	ds := store(t, ref(t, solanaSel, addr, "Router", "1.2.0", ""))

	m, ok := NewResolver().Resolve(ds, baseSel, addr)
	require.True(t, ok)
	assert.False(t, m.Local)
	assert.Equal(t, "Router 1.2.0 on solana-mainnet", Label(m))
}

// Same address on two chains must prefer the batch's own chain.
func TestResolve_PrefersSameChain(t *testing.T) {
	t.Parallel()

	addr := "0x4200000000000000000000000000000000000006"
	ds := store(t,
		ref(t, solanaSel, addr, "RemoteThing", "1.0.0", ""),
		ref(t, baseSel, addr, "LocalThing", "2.0.0", ""),
	)

	m, ok := NewResolver().Resolve(ds, baseSel, addr)
	require.True(t, ok)
	assert.True(t, m.Local)
	assert.Equal(t, "LocalThing 2.0.0", Label(m))
}

// Address is not unique in the datastore: the key is (chain, type, version,
// qualifier). Every candidate must be shown rather than one picked silently.
func TestLabel_AmbiguousListsAllCandidates(t *testing.T) {
	t.Parallel()

	addr := "0x7458a84ed556551b1c65cfb75e34970b312b1e33"
	ds := store(t,
		ref(t, baseSel, addr, "BurnMintTokenPool", "2.0.0", "LINKv2"),
		ref(t, baseSel, addr, "CantonBurnMintTokenPool", "2.0.0", "LINKv2"),
	)

	m, ok := NewResolver().Resolve(ds, baseSel, addr)
	require.True(t, ok)
	assert.Equal(t,
		"BurnMintTokenPool 2.0.0 (LINKv2) | CantonBurnMintTokenPool 2.0.0 (LINKv2)",
		Label(m),
	)
}

func TestResolve_Misses(t *testing.T) {
	t.Parallel()

	ds := store(t, ref(t, baseSel, "0x6f6C373d09C07425BaAE72317863d7F6bb731e37", "TokenAdminRegistry", "1.5.0", ""))
	r := NewResolver()

	// A third-party token or EOA is absent from the datastore and must not be
	// labelled rather than guessed at.
	_, ok := r.Resolve(ds, baseSel, "0xe488a42D33b3Af5d3E5Cd5680938d8369716D1bf")
	assert.False(t, ok)

	// The zero address is a sentinel and carries no useful identity.
	_, ok = r.Resolve(ds, baseSel, "0x0000000000000000000000000000000000000000")
	assert.False(t, ok)

	// Short scalars decoded as strings are not addresses.
	_, ok = r.Resolve(ds, baseSel, "10800")
	assert.False(t, ok)
}

// A qualifier that restates the record's own address is noise and must be
// dropped. Genuine identifiers must survive, and so must a qualifier that holds a
// different address, such as the token address of a pool.
func TestQualifier_Filtering(t *testing.T) {
	t.Parallel()

	addr := "0x0Df355104424BABfb2404600A4258CfE140a78Cf"

	tests := []struct {
		name      string
		qualifier string
		want      string
	}{
		{"empty", "", ""},
		{"exact address", addr, ""},
		{"address with suffix", addr + "-ARMProxy", ""},
		{"lowercased address", "0x0df355104424babfb2404600a4258cfe140a78cf", ""},
		{
			"different address",
			"0x8c413322B8DEE6a48830Bb7C9aE6c82e5bAf0205",
			"0x8c413322B8DEE6a48830Bb7C9aE6c82e5bAf0205",
		},
		{
			"different address with suffix",
			"0x31a1566781fabece10a09788845f4c260bcbc135dfeb31387090accc6390845e-inbound-16015286601757825753",
			"0x31a1566781fabece10a09788845f4c260bcbc135dfeb31387090accc6390845e-inbound-16015286601757825753",
		},
		{"meaningful", "UniBTCWhiteglove", "UniBTCWhiteglove"},
		{"meaningful short", "CLLCCIP", "CLLCCIP"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := qualifier(ref(t, baseSel, addr, "ARMProxy", "1.0.0", tt.qualifier))
			assert.Equal(t, tt.want, got)
		})
	}
}

// Version is a pointer and the store's Add path rejects nil, but address_refs.json
// is decoded straight into the record slice and bypasses that check, so the
// label must stay defensive. Exercised directly since the store cannot hold one.
func TestRefLabel_NilVersion(t *testing.T) {
	t.Parallel()

	r := datastore.AddressRef{
		Address:       "0x6f6C373d09C07425BaAE72317863d7F6bb731e37",
		ChainSelector: baseSel,
		Type:          "LegacyThing",
	}

	assert.Equal(t, "LegacyThing", refLabel(r, true))
	assert.Equal(t, "LegacyThing on ethereum-mainnet-base-1", refLabel(r, false))
}

// The index is cached per datastore; swapping the datastore must not serve stale
// results.
func TestResolver_RebuildsOnNewDataStore(t *testing.T) {
	t.Parallel()

	addr := "0x6f6C373d09C07425BaAE72317863d7F6bb731e37"
	r := NewResolver()

	first := store(t, ref(t, baseSel, addr, "OldThing", "1.0.0", ""))
	m, ok := r.Resolve(first, baseSel, addr)
	require.True(t, ok)
	assert.Equal(t, "OldThing 1.0.0", Label(m))

	second := store(t, ref(t, baseSel, addr, "NewThing", "2.0.0", ""))
	m, ok = r.Resolve(second, baseSel, addr)
	require.True(t, ok)
	assert.Equal(t, "NewThing 2.0.0", Label(m))
}
