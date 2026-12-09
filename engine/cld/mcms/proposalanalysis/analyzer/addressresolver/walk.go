package addressresolver

import (
	"encoding/hex"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	solana "github.com/gagliardetto/solana-go"

	experimentalanalyzer "github.com/smartcontractkit/chainlink-deployments-framework/experimental/analyzer"
)

// maxWalkDepth bounds recursion over decoded parameter values. Decoded calldata
// is shallow in practice; the bound only guards against pathological nesting.
const maxWalkDepth = 16

// Byte lengths worth treating as addresses. A raw EVM address is 20 bytes; an
// ABI-encoded one is left-padded to a 32-byte word. Any other length is not an
// address we can recover, and skipping it avoids hex-encoding large `bytes`
// blobs (whole encoded messages, for instance) on every proposal.
const (
	addressBytes        = 20
	abiAddressWordBytes = 32
)

// candidate is a possible address found at a location inside a parameter value.
type candidate struct {
	// path locates the value within the parameter, e.g. "[0].remotePoolAddresses[1]".
	// It is empty when the parameter value is itself the address.
	path string
	addr string
	// chain is the selector named by the nearest enclosing struct, such as its
	// DestChainSelector, or 0 when there is none.
	chain uint64
	// encoded is true when addr came from a `bytes` value, which can hold an
	// ABI-encoded EVM address. Only such a candidate may match through its
	// 20-byte address.
	encoded bool
}

// collectAddresses walks a decoded parameter value and returns every string that
// could be an address, together with where it was found. seedPath names the
// enclosing parameter, so a nested hit reads as "updates[0].remotePool".
//
// It deliberately collects SimpleField and YAML string values as well as
// AddressField: only the EVM decoder produces AddressField, so restricting the
// walk to that type would miss every Solana, Aptos and Canton address. BytesField
// is collected too, because a `bytes` parameter can carry an ABI-encoded EVM
// address. Because a candidate is only reported once it matches a real datastore
// record, gathering extra strings costs a map lookup and cannot produce a false
// label.
func collectAddresses(v any, seedPath string) []candidate {
	var out []candidate
	walkValue(v, seedPath, 0, 0, &out)

	return out
}

func walkValue(v any, path string, chain uint64, depth int, out *[]candidate) {
	if depth > maxWalkDepth || v == nil {
		return
	}

	switch val := v.(type) {
	// Field values are value types, not pointers - see the renderer's own switch.
	case experimentalanalyzer.AddressField:
		addCandidate(val.Value, path, chain, out)
	case experimentalanalyzer.SimpleField:
		addCandidate(val.Value, path, chain, out)
	case experimentalanalyzer.BytesField:
		// The EVM decoder only labels genuine `address` parameters as
		// AddressField. A `bytes` parameter that carries an address (a remote
		// pool or token address, say) arrives here as raw bytes, so without this
		// case every such address stays invisible to the resolver.
		addBytesCandidate(val.Value, path, chain, out)
	case experimentalanalyzer.StructField:
		chain = structChain(val, chain)

		for _, f := range val.Fields {
			walkValue(f.Value, joinPath(path, f.Name), chain, depth+1, out)
		}
	case experimentalanalyzer.ArrayField:
		for i, el := range val.Elements {
			walkValue(el, path+"["+strconv.Itoa(i)+"]", chain, depth+1, out)
		}
	case experimentalanalyzer.YamlField:
		walkValue(val.Value, path, chain, depth+1, out)

	// Raw shapes, reached through YamlField (Solana, Aptos, Canton).
	case string:
		addCandidate(val, path, chain, out)
	case map[string]any:
		// Sorted, because Go randomises map iteration. Without this the order of
		// annotations on a YAML-shaped value changes between runs, which shows up
		// as diff noise in the decoded proposal artifact committed to a PR.
		keys := slices.Sorted(maps.Keys(val))
		chain = mapChain(val, keys, chain)

		for _, k := range keys {
			walkValue(val[k], joinPath(path, k), chain, depth+1, out)
		}
	case []any:
		for i, item := range val {
			walkValue(item, path+"["+strconv.Itoa(i)+"]", chain, depth+1, out)
		}

	// Typed Go values, reached through YamlField. The Solana decoder puts the
	// fields of an instruction here as they are: public keys, pointers to them,
	// account lists and structs that hold them.
	default:
		walkReflect(reflect.ValueOf(v), path, chain, depth, out)
	}
}

// publicKeyType is the type of a Solana public key. It is an array of bytes, so
// it needs its own case: the base58 string is the address a reviewer sees.
var publicKeyType = reflect.TypeFor[solana.PublicKey]()

// walkReflect finds addresses in a typed Go value. It reaches Solana public keys
// inside pointers, structs, slices and maps. It uses the same path format as
// walkValue, for example "AccountMetaSlice[0].PublicKey".
func walkReflect(v reflect.Value, path string, chain uint64, depth int, out *[]candidate) {
	if depth > maxWalkDepth || !v.IsValid() {
		return
	}

	if v.Type() == publicKeyType {
		if v.CanInterface() {
			if key, ok := v.Interface().(solana.PublicKey); ok {
				addCandidate(key.String(), path, chain, out)
			}
		}

		return
	}

	//nolint:exhaustive // default case covers every other kind, none of which holds an address
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			walkReflect(v.Elem(), path, chain, depth+1, out)
		}
	case reflect.Struct:
		chain = reflectStructChain(v, chain)

		for i := range v.NumField() {
			field := v.Type().Field(i)
			// An unexported field cannot be read, and the decoder reports it as
			// "unknown" anyway.
			if !field.IsExported() {
				continue
			}

			walkReflect(v.Field(i), joinPath(path, field.Name), chain, depth+1, out)
		}
	case reflect.Slice, reflect.Array:
		// Plain bytes are not addresses here. A 32-byte array that is not a public
		// key, such as a timelock ID, must not be read as one.
		if v.Type().Elem().Kind() == reflect.Uint8 {
			return
		}

		for i := range v.Len() {
			walkReflect(v.Index(i), path+"["+strconv.Itoa(i)+"]", chain, depth+1, out)
		}
	case reflect.Map:
		if v.Type().Key().Kind() != reflect.String {
			return
		}

		// Sorted, for the same reason as the map[string]any case in walkValue.
		keys := v.MapKeys()
		slices.SortFunc(keys, func(a, b reflect.Value) int { return strings.Compare(a.String(), b.String()) })

		chain = reflectMapChain(v, keys, chain)

		for _, k := range keys {
			walkReflect(v.MapIndex(k), joinPath(path, k.String()), chain, depth+1, out)
		}
	case reflect.String:
		addCandidate(v.String(), path, chain, out)
	default:
		// Numbers, booleans and the like carry no address.
	}
}

// addCandidate records addr if it is plausibly an address.
func addCandidate(addr, path string, chain uint64, out *[]candidate) {
	if _, ok := addressKey(addr); !ok {
		return
	}

	*out = append(*out, candidate{path: path, addr: addr, chain: chain})
}

// addEncodedCandidate is addCandidate for an address that came from `bytes`.
func addEncodedCandidate(addr, path string, chain uint64, out *[]candidate) {
	if _, ok := addressKey(addr); !ok {
		return
	}

	*out = append(*out, candidate{path: path, addr: addr, chain: chain, encoded: true})
}

// addBytesCandidate records a `bytes` value as an address candidate when its
// length could be one. The 32-byte ABI-encoded form is normalised back to the
// 20-byte address by addressKey, so it matches the datastore record.
func addBytesCandidate(b []byte, path string, chain uint64, out *[]candidate) {
	if len(b) != addressBytes && len(b) != abiAddressWordBytes {
		return
	}

	addEncodedCandidate("0x"+hex.EncodeToString(b), path, chain, out)
}

func joinPath(path, name string) string {
	if path == "" {
		return name
	}

	if name == "" {
		return path
	}

	return path + "." + name
}

// isSelectorName reports whether a field or key names a chain selector, such as
// DestChainSelector or remoteChainSelector.
func isSelectorName(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), "chainselector")
}

// structChain returns the chain named by a field of s whose name ends in
// ChainSelector, such as DestChainSelector or RemoteChainSelector. It returns
// parent when s has no such field.
func structChain(s experimentalanalyzer.StructField, parent uint64) uint64 {
	for _, f := range s.Fields {
		if !isSelectorName(f.Name) {
			continue
		}

		switch v := f.Value.(type) {
		case experimentalanalyzer.ChainSelectorField:
			return v.Value
		case experimentalanalyzer.SimpleField:
			if sel, err := strconv.ParseUint(v.Value, 10, 64); err == nil {
				return sel
			}
		}
	}

	return parent
}

// mapChain is structChain for a raw map. keys is the sorted keys of m, so that
// the result does not depend on map order when several keys name a selector.
func mapChain(m map[string]any, keys []string, parent uint64) uint64 {
	for _, k := range keys {
		if !isSelectorName(k) {
			continue
		}

		if sel, ok := selectorOf(reflect.ValueOf(m[k])); ok {
			return sel
		}
	}

	return parent
}

// reflectStructChain is structChain for a typed Go struct, such as an instruction
// of the Solana decoder.
func reflectStructChain(v reflect.Value, parent uint64) uint64 {
	for i := range v.NumField() {
		field := v.Type().Field(i)
		if !field.IsExported() || !isSelectorName(field.Name) {
			continue
		}

		if sel, ok := selectorOf(v.Field(i)); ok {
			return sel
		}
	}

	return parent
}

// reflectMapChain is mapChain for a map reached through reflection, such as an
// element of a []map[string]any. keys is the sorted keys of m.
func reflectMapChain(m reflect.Value, keys []reflect.Value, parent uint64) uint64 {
	for _, k := range keys {
		if !isSelectorName(k.String()) {
			continue
		}

		if sel, ok := selectorOf(m.MapIndex(k)); ok {
			return sel
		}
	}

	return parent
}

// selectorOf reads a chain selector from a number or a decimal string, through
// at most maxWalkDepth pointers or interfaces. Floats are not read: a selector
// does not fit in one without loss.
func selectorOf(v reflect.Value) (uint64, bool) {
	// Bounded like the walk itself: a pointer that points to itself through an
	// interface would otherwise never end.
	for range maxWalkDepth {
		if !v.IsValid() || (v.Kind() != reflect.Pointer && v.Kind() != reflect.Interface) {
			break
		}

		if v.IsNil() {
			return 0, false
		}

		v = v.Elem()
	}

	if !v.IsValid() {
		return 0, false
	}

	//nolint:exhaustive // the default case covers every kind that cannot hold a selector
	switch v.Kind() {
	case reflect.Uint, reflect.Uint32, reflect.Uint64:
		return v.Uint(), v.Uint() != 0
	case reflect.Int, reflect.Int64:
		return uint64(v.Int()), v.Int() > 0 //nolint:gosec // checked to be positive
	case reflect.String:
		sel, err := strconv.ParseUint(v.String(), 10, 64)

		return sel, err == nil && sel != 0
	default:
		return 0, false
	}
}

// dedupe removes candidates that repeat the same address at the same path,
// preserving order.
func dedupe(cands []candidate) []candidate {
	seen := make(map[string]struct{}, len(cands))
	out := make([]candidate, 0, len(cands))

	for _, c := range cands {
		// Reuse addressKey rather than a second normalisation: it folds hex case
		// but leaves base58 alone. Lower-casing everything here would merge two
		// distinct Solana addresses that differ only in case.
		norm, ok := addressKey(c.addr)
		if !ok {
			continue
		}

		key := c.path + "\x00" + norm
		if _, dup := seen[key]; dup {
			continue
		}

		seen[key] = struct{}{}
		out = append(out, c)
	}

	return out
}
