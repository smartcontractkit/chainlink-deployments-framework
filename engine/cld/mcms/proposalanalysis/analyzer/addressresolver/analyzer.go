package addressresolver

import (
	"context"
	"strings"

	"github.com/smartcontractkit/chainlink-deployments-framework/datastore"
	"github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/mcms/proposalanalysis/analyzer"
)

const (
	// ParameterAnalyzerID resolves addresses inside call parameters.
	ParameterAnalyzerID = "address.parameters"

	// TargetAnalyzerID resolves the address a call targets.
	TargetAnalyzerID = "address.target"

	// AnnotationAddress names the annotation attached to a parameter.
	AnnotationAddress = "address"

	// AnnotationTarget names the annotation attached to a call.
	AnnotationTarget = "target"

	// annotationType is the free-form type string carried by our annotations.
	annotationType = "string"
)

// Analyzers returns the address-resolution analyzers, sharing one address
// index between them so the datastore is scanned once per run.
//
// The analyze-proposal-v2 command registers these by default for every domain.
func Analyzers() []analyzer.BaseAnalyzer {
	r := NewResolver()

	return []analyzer.BaseAnalyzer{
		&ParameterAnalyzer{resolver: r},
		&TargetAnalyzer{resolver: r},
	}
}

// ParameterAnalyzer annotates each call parameter with the contract name,
// version and qualifier of every address it contains, including addresses nested
// inside structs and arrays.
//
// The stock markdown renderer prints parameter annotations directly beneath the
// parameter's value, so a signer sees the resolved name next to the raw hex.
type ParameterAnalyzer struct {
	resolver *Resolver
}

var _ analyzer.ParameterAnalyzer = (*ParameterAnalyzer)(nil)

func (a *ParameterAnalyzer) ID() string             { return ParameterAnalyzerID }
func (a *ParameterAnalyzer) Dependencies() []string { return nil }

// CanAnalyze accepts every parameter. Deciding properly would mean walking the
// value, which Analyze does anyway, so the work is not duplicated here.
func (a *ParameterAnalyzer) CanAnalyze(
	_ context.Context,
	_ analyzer.AnalyzeRequest[analyzer.ParameterAnalyzerContext],
	_ analyzer.DecodedParameter,
) bool {
	return true
}

func (a *ParameterAnalyzer) Analyze(
	_ context.Context,
	req analyzer.AnalyzeRequest[analyzer.ParameterAnalyzerContext],
	param analyzer.DecodedParameter,
) (analyzer.Annotations, error) {
	ds := req.ExecutionContext.DataStore()
	if ds == nil {
		return nil, nil
	}

	chainSelector := req.AnalyzerContext.BatchOperation().ChainSelector()

	var anns analyzer.Annotations

	// The path is relative to the parameter, so the renderer can show the label
	// next to the address it names.
	for _, c := range dedupe(collectAddresses(param.Value(), "")) {
		resolve := a.resolver.Resolve
		if c.encoded {
			resolve = a.resolver.ResolveEncoded
		}

		match, ok := resolve(ds, chainSelector, c.addr)
		if !ok {
			continue
		}

		anns = append(anns, analyzer.NewAnnotationAtPath(
			AnnotationAddress, annotationType, c.path, a.label(ds, chainSelector, c, match),
		))
	}

	return anns, nil
}

// label describes a match. An address that is not on the batch's chain is looked
// up on the chain its entry names, for example through DestChainSelector. It is
// flagged when it exists only on another chain, which catches an address pasted
// from the wrong chain.
func (a *ParameterAnalyzer) label(ds datastore.DataStore, chainSelector uint64, c candidate, match Match) string {
	if match.Local || c.chain == 0 || c.chain == chainSelector {
		return Label(match)
	}

	if remote, ok := a.resolver.resolveOn(ds, c.chain, c.addr, c.encoded); ok {
		return Label(remote) + " on " + chainName(c.chain)
	}

	return "⚠️ " + Label(match) + ", not " + chainName(c.chain)
}

// TargetAnalyzer annotates a call with the resolved identity of its target.
//
// The renderer already prints the target's contract type and version on the call
// line, but that comes from a lookup which drops the qualifier. That matters
// where a chain hosts many identical contracts, for example dozens of
// BurnMintTokenPool 1.6.0 records distinguished only by qualifier. This also labels targets that resolve to a
// different chain than the batch.
type TargetAnalyzer struct {
	resolver *Resolver
}

var _ analyzer.CallAnalyzer = (*TargetAnalyzer)(nil)

func (a *TargetAnalyzer) ID() string             { return TargetAnalyzerID }
func (a *TargetAnalyzer) Dependencies() []string { return nil }

func (a *TargetAnalyzer) CanAnalyze(
	_ context.Context,
	_ analyzer.AnalyzeRequest[analyzer.CallAnalyzerContext],
	call analyzer.DecodedCall,
) bool {
	_, ok := addressKey(call.To())

	return ok
}

func (a *TargetAnalyzer) Analyze(
	_ context.Context,
	req analyzer.AnalyzeRequest[analyzer.CallAnalyzerContext],
	call analyzer.DecodedCall,
) (analyzer.Annotations, error) {
	ds := req.ExecutionContext.DataStore()
	if ds == nil {
		return nil, nil
	}

	chainSelector := req.AnalyzerContext.BatchOperation().ChainSelector()

	match, ok := a.resolver.Resolve(ds, chainSelector, call.To())
	if !ok || redundantWithCallLine(match, call) {
		return nil, nil
	}

	return analyzer.Annotations{
		analyzer.NewAnnotation(AnnotationTarget, annotationType, Label(match)),
	}, nil
}

// redundantWithCallLine reports whether the resolved target would only repeat the
// contract type and version the renderer already prints on the call line. Adding
// a duplicate line costs a signer attention without telling them anything, so the
// annotation is emitted only when it contributes a qualifier, a cross-chain
// label, or an ambiguity the call line cannot show.
func redundantWithCallLine(m Match, call analyzer.DecodedCall) bool {
	if !m.Local || len(m.Refs) != 1 {
		return false
	}

	ref := m.Refs[0]
	if qualifier(ref) != "" {
		return false
	}

	if !strings.EqualFold(string(ref.Type), strings.TrimSpace(call.ContractType())) {
		return false
	}

	var version string
	if ref.Version != nil {
		version = ref.Version.String()
	}

	// The renderer prints the version verbatim, and callers are inconsistent
	// about a leading "v".
	return strings.EqualFold(version, normalizeVersion(call.ContractVersion()))
}

// normalizeVersion strips a leading version marker in either case, so a call
// line reading "v1.5.0" or "V1.5.0" still compares equal to a datastore version
// of "1.5.0" and does not produce a redundant annotation.
func normalizeVersion(v string) string {
	t := strings.TrimSpace(v)
	if t != "" && (t[0] == 'v' || t[0] == 'V') {
		return t[1:]
	}

	return t
}
