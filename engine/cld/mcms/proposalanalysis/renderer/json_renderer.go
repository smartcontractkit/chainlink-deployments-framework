package renderer

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/mcms/proposalanalysis/analyzer/annotation"
)

const (
	IDJSON = "json"

	// JSONSchemaVersion is bumped on breaking changes to the JSON output.
	JSONSchemaVersion = 1
)

// JSONRenderer renders the analysis as JSON for tools.
type JSONRenderer struct{}

var _ Renderer = JSONRenderer{}

func NewJSONRenderer() JSONRenderer { return JSONRenderer{} }

func (JSONRenderer) ID() string { return IDJSON }

func (JSONRenderer) RenderTo(w io.Writer, req RenderRequest, proposal AnalyzedProposal) error {
	out := jsonProposal{
		SchemaVersion: JSONSchemaVersion,
		Domain:        req.Domain,
		Environment:   req.EnvironmentName,
		Annotations:   toJSONAnnotations(proposal.Annotations()),
		Batches:       []jsonBatch{},
	}
	if req.TimelockProposal != nil {
		out.TimelockAction = string(req.TimelockProposal.Action)
	}

	for _, b := range proposal.BatchOperations() {
		batch := jsonBatch{
			ChainSelector: b.ChainSelector(),
			ChainName:     resolveChainSelector(b.ChainSelector()),
			Annotations:   toJSONAnnotations(b.Annotations()),
			Calls:         []jsonCall{},
		}
		for _, c := range b.Calls() {
			batch.Calls = append(batch.Calls, jsonCall{
				To:               c.To(),
				Name:             c.Name(),
				ContractType:     c.ContractType(),
				ContractVersion:  c.ContractVersion(),
				Data:             "0x" + hex.EncodeToString(c.Data()),
				AdditionalFields: c.AdditionalFields(),
				Inputs:           toJSONParams(c.Inputs()),
				Outputs:          toJSONParams(c.Outputs()),
				Annotations:      toJSONAnnotations(c.Annotations()),
			})
		}
		out.Batches = append(out.Batches, batch)
	}

	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(out); err != nil {
		return fmt.Errorf("failed to encode proposal analysis as JSON: %w", err)
	}

	return nil
}

type jsonProposal struct {
	SchemaVersion  int              `json:"schemaVersion"`
	Domain         string           `json:"domain,omitempty"`
	Environment    string           `json:"environment,omitempty"`
	TimelockAction string           `json:"timelockAction,omitempty"`
	Annotations    []jsonAnnotation `json:"annotations,omitempty"`
	Batches        []jsonBatch      `json:"batches"`
}

type jsonBatch struct {
	ChainSelector uint64           `json:"chainSelector"`
	ChainName     string           `json:"chainName"`
	Annotations   []jsonAnnotation `json:"annotations,omitempty"`
	Calls         []jsonCall       `json:"calls"`
}

type jsonCall struct {
	To              string `json:"to"`
	Name            string `json:"name"`
	ContractType    string `json:"contractType,omitempty"`
	ContractVersion string `json:"contractVersion,omitempty"`
	// Data is the raw calldata / instruction data, 0x-prefixed hex.
	Data string `json:"data"`
	// AdditionalFields are chain-specific, e.g. EVM value or Solana accounts.
	AdditionalFields map[string]any   `json:"additionalFields,omitempty"`
	Inputs           []jsonParam      `json:"inputs"`
	Outputs          []jsonParam      `json:"outputs,omitempty"`
	Annotations      []jsonAnnotation `json:"annotations,omitempty"`
}

type jsonParam struct {
	Name string `json:"name"`
	Type string `json:"type"`
	// Display is the value as shown in the markdown.
	Display     string           `json:"display"`
	Annotations []jsonAnnotation `json:"annotations,omitempty"`
}

type jsonAnnotation struct {
	Name       string    `json:"name"`
	Type       string    `json:"type"`
	Value      string    `json:"value"`
	Path       string    `json:"path,omitempty"`
	Diff       *jsonDiff `json:"diff,omitempty"`
	AnalyzerID string    `json:"analyzerId,omitempty"`
}

type jsonDiff struct {
	Field string `json:"field,omitempty"`
	Old   string `json:"old"`
	New   string `json:"new"`
}

func toJSONParams(params AnalyzedParameters) []jsonParam {
	out := make([]jsonParam, 0, len(params))
	for _, p := range params {
		out = append(out, jsonParam{
			Name:        p.Name(),
			Type:        p.Type(),
			Display:     formatParam(p),
			Annotations: toJSONAnnotations(p.Annotations()),
		})
	}

	return out
}

func toJSONAnnotations(anns annotation.Annotations) []jsonAnnotation {
	out := make([]jsonAnnotation, 0, len(anns))
	for _, a := range anns {
		ja := jsonAnnotation{
			Name:       a.Name(),
			Type:       a.Type(),
			AnalyzerID: a.AnalyzerID(),
		}
		if dv, ok := a.Value().(annotation.DiffValue); ok {
			ja.Diff = &jsonDiff{
				Field: dv.Field,
				Old:   formatDiffSide(dv.Old, dv.ValueType),
				New:   formatDiffSide(dv.New, dv.ValueType),
			}
			ja.Value = ja.Diff.Old + " -> " + ja.Diff.New
		} else {
			ja.Value = formatAnnotationValue(a.Value())
			if pv, ok := a.Value().(annotation.PathValue); ok {
				ja.Path = pv.Path
			}
		}
		out = append(out, ja)
	}

	return out
}

// analysisJSONBlock renders the analysis as a fenced JSON block for the markdown.
func analysisJSONBlock(req RenderRequest, proposal AnalyzedProposal) (string, error) {
	var buf bytes.Buffer
	if err := (JSONRenderer{}).RenderTo(&buf, req, proposal); err != nil {
		return "", err
	}

	// The fence must be longer than any backtick run in the content.
	fence := "```"
	for strings.Contains(buf.String(), fence) {
		fence += "`"
	}

	return fence + "json\n" + strings.TrimSuffix(buf.String(), "\n") + "\n" + fence, nil
}
