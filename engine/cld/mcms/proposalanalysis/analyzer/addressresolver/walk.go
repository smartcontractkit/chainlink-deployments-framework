package addressresolver

import (
	"encoding/hex"
	"maps"
	"slices"
	"strconv"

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
	walkValue(v, seedPath, 0, &out)

	return out
}

func walkValue(v any, path string, depth int, out *[]candidate) {
	if depth > maxWalkDepth || v == nil {
		return
	}

	switch val := v.(type) {
	// Field values are value types, not pointers - see the renderer's own switch.
	case experimentalanalyzer.AddressField:
		addCandidate(val.Value, path, out)
	case experimentalanalyzer.SimpleField:
		addCandidate(val.Value, path, out)
	case experimentalanalyzer.BytesField:
		// The EVM decoder only labels genuine `address` parameters as
		// AddressField. A `bytes` parameter that carries an address (a remote
		// pool or token address, say) arrives here as raw bytes, so without this
		// case every such address stays invisible to the resolver.
		addBytesCandidate(val.Value, path, out)
	case experimentalanalyzer.StructField:
		for _, f := range val.Fields {
			walkValue(f.Value, joinPath(path, f.Name), depth+1, out)
		}
	case experimentalanalyzer.ArrayField:
		for i, el := range val.Elements {
			walkValue(el, path+"["+strconv.Itoa(i)+"]", depth+1, out)
		}
	case experimentalanalyzer.YamlField:
		walkValue(val.Value, path, depth+1, out)

	// Raw shapes, reached through YamlField (Solana, Aptos, Canton).
	case string:
		addCandidate(val, path, out)
	case map[string]any:
		// Sorted, because Go randomises map iteration. Without this the order of
		// annotations on a YAML-shaped value changes between runs, which shows up
		// as diff noise in the decoded proposal artifact committed to a PR.
		for _, k := range slices.Sorted(maps.Keys(val)) {
			walkValue(val[k], joinPath(path, k), depth+1, out)
		}
	case []any:
		for i, item := range val {
			walkValue(item, path+"["+strconv.Itoa(i)+"]", depth+1, out)
		}
	}
}

// addCandidate records addr if it is plausibly an address.
func addCandidate(addr, path string, out *[]candidate) {
	if _, ok := addressKey(addr); !ok {
		return
	}

	*out = append(*out, candidate{path: path, addr: addr})
}

// addBytesCandidate records a `bytes` value as an address candidate when its
// length could be one. The 32-byte ABI-encoded form is normalised back to the
// 20-byte address by addressKey, so it matches the datastore record.
func addBytesCandidate(b []byte, path string, out *[]candidate) {
	if len(b) != addressBytes && len(b) != abiAddressWordBytes {
		return
	}

	addCandidate("0x"+hex.EncodeToString(b), path, out)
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

// describe renders a resolved candidate for display, prefixing the location when
// the address is nested inside a composite parameter.
func describe(c candidate, label string) string {
	if c.path == "" {
		return label
	}

	return c.path + " → " + label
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
