// Package addressresolver resolves raw addresses appearing in an MCMS proposal
// to the contract name, version and qualifier recorded in the CLD datastore.
//
// Proposal analysis already resolves chain selectors to chain names, but every
// address a signer reviews is rendered as bare hex. That makes it impossible to
// tell from the decoded proposal whether, say, the `administrator` argument of
// `proposeAdministrator` is the intended contract. This package closes that gap
// using address_refs (the datastore) as the source of truth.
package addressresolver

import (
	"strconv"
	"strings"
	"sync"

	chainsel "github.com/smartcontractkit/chain-selectors"

	"github.com/smartcontractkit/chainlink-deployments-framework/datastore"
)

// minAddressLen is a cheap pre-filter before an index lookup. The shortest
// address we care about is a base58 Solana address (~32 chars); EVM is 42.
const minAddressLen = 32

// abiAddressWordLen is the length, in hex characters, of an ABI-encoded EVM
// address: 32 bytes plus the "0x" prefix. abiAddressPadding is the 12 leading
// zero bytes Solidity left-pads the 20-byte address with.
const (
	abiAddressWordLen = 2 + 32*2
	abiAddressPadding = "000000000000000000000000"
)

// Match is the result of resolving a single address.
type Match struct {
	// Refs are all datastore records for this address. An address is not unique
	// in the datastore: the primary key is (chainSelector, type, version,
	// qualifier), so the same address legitimately appears under several types.
	Refs []datastore.AddressRef

	// Local reports whether the address was found on the chain the enclosing
	// batch operation targets. When false the match came from another chain and
	// must be labelled as such, otherwise a remote contract reads as local.
	Local bool
}

// Resolver holds a lazily built, in-memory index over the datastore's address
// references.
//
// It exists because datastore lookups are linear scans that copy the whole
// record slice on every Filter call. A large environment can hold thousands of
// address refs, and a large proposal resolves thousands of addresses, so filtering per address
// would be quadratic. The index is built once and shared by all analyzers.
type Resolver struct {
	mu sync.Mutex

	// built tracks the datastore the current index was built from, so a Resolver
	// reused across environments rebuilds instead of serving stale data.
	built   datastore.DataStore
	byChain map[uint64]map[string][]datastore.AddressRef
	global  map[string][]datastore.AddressRef
}

// NewResolver returns a Resolver with no index; the index is built on first use.
func NewResolver() *Resolver {
	return &Resolver{}
}

// Resolve looks up addr, preferring a record on chainSelector and falling back
// to any other chain. The second return value reports whether anything matched.
//
// addr is matched as it is. A native 32-byte address, such as an Aptos or Sui
// one, is never read as an EVM address. Use ResolveEncoded for a value that can
// hold an ABI-encoded EVM address.
func (r *Resolver) Resolve(ds datastore.DataStore, chainSelector uint64, addr string) (Match, bool) {
	return r.resolve(ds, chainSelector, addr, false, false)
}

// ResolveEncoded is Resolve for a value that can hold an ABI-encoded EVM
// address, such as the bytes of a remote pool address. If addr does not match as
// it is, and it is shaped like an ABI-encoded address, then the 20-byte address
// inside it is matched against EVM records.
func (r *Resolver) ResolveEncoded(ds datastore.DataStore, chainSelector uint64, addr string) (Match, bool) {
	return r.resolve(ds, chainSelector, addr, true, false)
}

// resolveOn is Resolve limited to chainSelector: a record on another chain is not
// a match. A match is always Local. encoded has the same meaning as for
// ResolveEncoded.
func (r *Resolver) resolveOn(ds datastore.DataStore, chainSelector uint64, addr string, encoded bool) (Match, bool) {
	return r.resolve(ds, chainSelector, addr, encoded, true)
}

func (r *Resolver) resolve(
	ds datastore.DataStore, chainSelector uint64, addr string, encoded, onlyChain bool,
) (Match, bool) {
	key, ok := addressKey(addr)
	if !ok {
		return Match{}, false
	}

	byChain, global, err := r.index(ds)
	if err != nil {
		return Match{}, false
	}

	if onlyChain {
		global = nil
	}

	if m, found := lookup(byChain, global, chainSelector, key, nil); found {
		return m, true
	}

	if !encoded {
		return Match{}, false
	}

	alias, ok := evmAlias(key)
	if !ok {
		return Match{}, false
	}

	return lookup(byChain, global, chainSelector, alias, isEVMRef)
}

// lookup finds the records for key, preferring chainSelector. A nil keep accepts
// every record.
func lookup(
	byChain map[uint64]map[string][]datastore.AddressRef,
	global map[string][]datastore.AddressRef,
	chainSelector uint64,
	key string,
	keep func(datastore.AddressRef) bool,
) (Match, bool) {
	if refs := filterRefs(byChain[chainSelector][key], keep); len(refs) > 0 {
		return Match{Refs: refs, Local: true}, true
	}

	if refs := filterRefs(global[key], keep); len(refs) > 0 {
		return Match{Refs: refs, Local: false}, true
	}

	return Match{}, false
}

func filterRefs(refs []datastore.AddressRef, keep func(datastore.AddressRef) bool) []datastore.AddressRef {
	if keep == nil {
		return refs
	}

	var out []datastore.AddressRef
	for _, ref := range refs {
		if keep(ref) {
			out = append(out, ref)
		}
	}

	return out
}

// isEVMRef reports whether the record is on an EVM chain.
func isEVMRef(ref datastore.AddressRef) bool {
	family, err := chainsel.GetSelectorFamily(ref.ChainSelector)

	return err == nil && family == chainsel.FamilyEVM
}

// index returns the address index, building it if necessary.
func (r *Resolver) index(ds datastore.DataStore) (
	map[uint64]map[string][]datastore.AddressRef, map[string][]datastore.AddressRef, error,
) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.byChain != nil && r.built == ds {
		return r.byChain, r.global, nil
	}

	refs, err := ds.Addresses().Fetch()
	if err != nil {
		return nil, nil, err
	}

	byChain := make(map[uint64]map[string][]datastore.AddressRef)
	global := make(map[string][]datastore.AddressRef)

	for _, ref := range refs {
		key, ok := addressKey(ref.Address)
		if !ok {
			continue
		}

		if byChain[ref.ChainSelector] == nil {
			byChain[ref.ChainSelector] = make(map[string][]datastore.AddressRef)
		}
		byChain[ref.ChainSelector][key] = append(byChain[ref.ChainSelector][key], ref)
		global[key] = append(global[key], ref)
	}

	r.built, r.byChain, r.global = ds, byChain, global

	return byChain, global, nil
}

// addressKey normalises addr into an index key, reporting whether it is
// plausibly an address at all.
//
// Hex addresses are lower-cased because hex is case-insensitive and the two
// sides disagree in practice: the datastore stores EIP-55 checksummed values
// while a decoded call target is whatever the proposal contained. Non-hex
// addresses (base58 Solana) are left untouched, since base58 *is* case
// sensitive and lower-casing would corrupt them.
func addressKey(addr string) (string, bool) {
	a := strings.TrimSpace(addr)
	if len(a) < minAddressLen {
		return "", false
	}

	if strings.HasPrefix(a, "0x") || strings.HasPrefix(a, "0X") {
		a = "0x" + strings.ToLower(a[2:])
		if isZeroHex(a) {
			return "", false
		}

		return a, true
	}

	return a, true
}

// isZeroHex reports whether a "0x" value holds only zeros, whatever its width.
// Such a value is a sentinel that carries no information for a reviewer.
func isZeroHex(a string) bool {
	return strings.Trim(a[2:], "0") == ""
}

// evmAlias returns the 20-byte EVM address inside an ABI-encoded address, and
// false when key is not shaped like one.
//
// Solidity encodes an `address` as a 32-byte word with the top 12 bytes zero,
// and a `bytes` parameter carrying an address (a remote pool or token address,
// for example) reaches us in that shape. The padded word never equals the
// 20-byte address held in the datastore, so the address needs this second form
// to resolve.
//
// The alias is only a second guess. A native 32-byte address, such as an Aptos
// or Sui one, can have the same leading zero bytes. So the caller must use it
// only for a value that can hold an encoded EVM address, only after the address
// itself did not match, and only against EVM records. key must come from
// addressKey.
func evmAlias(key string) (string, bool) {
	if len(key) != abiAddressWordLen || key[2:2+len(abiAddressPadding)] != abiAddressPadding {
		return "", false
	}

	alias := "0x" + key[2+len(abiAddressPadding):]
	if isZeroHex(alias) {
		return "", false
	}

	return alias, true
}

// Label renders a match as a human-readable contract description, for example
// "BurnMintTokenPool 1.6.0 (CLLCCIP)". Cross-chain matches are suffixed with the
// owning chain so they cannot be mistaken for a local contract. Multiple
// candidates are joined with " | " rather than silently picking one.
func Label(m Match) string {
	seen := make(map[string]struct{}, len(m.Refs))
	labels := make([]string, 0, len(m.Refs))

	for _, ref := range m.Refs {
		label := refLabel(ref, m.Local)
		if _, dup := seen[label]; dup {
			continue
		}

		seen[label] = struct{}{}
		labels = append(labels, label)
	}

	return strings.Join(labels, " | ")
}

// refLabel renders a single record.
func refLabel(ref datastore.AddressRef, local bool) string {
	var b strings.Builder

	b.WriteString(string(ref.Type))

	if ref.Version != nil {
		b.WriteString(" ")
		b.WriteString(ref.Version.String())
	}

	if q := qualifier(ref); q != "" {
		b.WriteString(" (")
		b.WriteString(q)
		b.WriteString(")")
	}

	if !local {
		b.WriteString(" on ")
		b.WriteString(chainName(ref.ChainSelector))
	}

	return b.String()
}

// qualifier returns the record's qualifier when it carries information beyond
// the address itself, and "" otherwise.
//
// A qualifier that restates the record's own address, with or without a suffix,
// is noise. A qualifier that holds a different address is kept: it often names
// the token or the pool that tells identical records apart.
func qualifier(ref datastore.AddressRef) string {
	q := strings.TrimSpace(ref.Qualifier)
	if q == "" {
		return ""
	}

	addr := strings.TrimSpace(ref.Address)
	if addr != "" && strings.Contains(strings.ToLower(q), strings.ToLower(addr)) {
		return ""
	}

	return q
}

// chainName resolves a chain selector to its name, falling back to the raw
// selector. This mirrors the resolution the renderer already applies to batches.
func chainName(sel uint64) string {
	fallback := "chain-" + strconv.FormatUint(sel, 10)

	id, err := chainsel.GetChainIDFromSelector(sel)
	if err != nil {
		return fallback
	}

	family, err := chainsel.GetSelectorFamily(sel)
	if err != nil {
		return fallback
	}

	details, err := chainsel.GetChainDetailsByChainIDAndFamily(id, family)
	if err != nil || details.ChainName == "" {
		return fallback
	}

	return details.ChainName
}
