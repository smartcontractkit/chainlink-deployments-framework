package renderer

import (
	"bytes"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"text/template"
	"time"

	"github.com/smartcontractkit/mcms"
	mcmstypes "github.com/smartcontractkit/mcms/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/mcms/proposalanalysis/analyzer"
	"github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/mcms/proposalanalysis/analyzer/annotation"
	experimentalanalyzer "github.com/smartcontractkit/chainlink-deployments-framework/experimental/analyzer"
)

func newTestProposal() *analyzer.AnalyzedProposalNode {
	return analyzer.NewAnalyzedProposalNode(
		analyzer.AnalyzedBatchOperations{
			analyzer.NewAnalyzedBatchOperationNode(5009297550715157269, analyzer.AnalyzedCalls{
				analyzer.NewAnalyzedCallNode(
					"0x1111111111111111111111111111111111111111", "transfer",
					analyzer.AnalyzedParameters{
						analyzer.NewAnalyzedParameterNode("amount", "uint256", big.NewInt(1000)),
						analyzer.NewAnalyzedParameterNode("recipient", "address", "0xabcdef1234567890abcdef1234567890abcdef12"),
					},
					nil, nil, "ERC20", "v1.0.0", nil,
				),
			}),
		},
	)
}

func renderToString(t *testing.T, r *TemplateRenderer, req RenderRequest, proposal analyzer.AnalyzedProposal) string {
	t.Helper()

	var buf bytes.Buffer
	require.NoError(t, r.RenderTo(&buf, req, proposal))

	return buf.String()
}

func minimalTemplates(proposalTemplate string) map[string]string {
	return map[string]string{
		"proposal":       proposalTemplate,
		"batchOperation": `{{ define "batchOperation" }}{{ end }}`,
		"call":           `{{ define "call" }}{{ end }}`,
		"parameter":      `{{ define "parameter" }}{{ end }}`,
		"annotations":    `{{ define "annotations" }}{{ end }}`,
	}
}

func TestNewMarkdownRenderer(t *testing.T) {
	t.Parallel()

	r, err := NewMarkdownRenderer()
	require.NoError(t, err)
	assert.Equal(t, IDMarkdown, r.ID())

	out := renderToString(t, r, RenderRequest{Domain: "ccip", EnvironmentName: "mainnet"}, newTestProposal())

	assert.Contains(t, out, "## Proposal — ccip (mainnet)")
	assert.Contains(t, out, "<details>")
	assert.Contains(t, out, "Batch 1")
	assert.Contains(t, out, "5009297550715157269")
	assert.Contains(t, out, "### Call 1 — ERC20 v1.0.0 :: `transfer`")
	assert.Contains(t, out, "0x1111111111111111111111111111111111111111")
	assert.Contains(t, out, "<b>amount</b>")
	assert.Contains(t, out, "<b>recipient</b>")
}

func TestNoTitleWithoutRequest(t *testing.T) {
	t.Parallel()

	r, err := NewMarkdownRenderer()
	require.NoError(t, err)

	out := renderToString(t, r, RenderRequest{}, newTestProposal())

	assert.NotContains(t, out, "## Proposal")
	assert.Contains(t, out, "<details>")
}

func TestRenderEmptyProposal(t *testing.T) {
	t.Parallel()

	r, err := NewMarkdownRenderer()
	require.NoError(t, err)
	out := renderToString(t, r, RenderRequest{}, analyzer.NewAnalyzedProposalNode(nil))
	assert.Contains(t, out, "No batch operations")
}

func TestRenderWithAnnotations(t *testing.T) {
	t.Parallel()

	call := analyzer.NewAnalyzedCallNode(
		"0x1111111111111111111111111111111111111111", "setConfig",
		nil, nil, nil, "Router", "", nil,
	)
	call.AddAnnotations(
		annotation.New("ccip.lane", "string", "ethereum -> arbitrum"),
		annotation.New("description", "string", "update router config"),
	)

	proposal := analyzer.NewAnalyzedProposalNode(analyzer.AnalyzedBatchOperations{
		analyzer.NewAnalyzedBatchOperationNode(123, analyzer.AnalyzedCalls{call}),
	})

	r, err := NewMarkdownRenderer()
	require.NoError(t, err)
	out := renderToString(t, r, RenderRequest{}, proposal)

	assert.Contains(t, out, "ccip.lane: ethereum -> arbitrum")
	assert.Contains(t, out, "description: update router config")
	assert.Contains(t, out, "_Annotations:_")
}

func TestRenderTo_PassesRenderRequest(t *testing.T) {
	t.Parallel()

	r, err := NewMarkdownRenderer(
		WithTemplates(minimalTemplates(`{{ define "proposal" }}{{ .Request.Domain }}-{{ .Request.EnvironmentName }}{{ end }}`)),
	)
	require.NoError(t, err)

	var buf bytes.Buffer
	err = r.RenderTo(&buf, RenderRequest{Domain: "test", EnvironmentName: "staging"}, newTestProposal())
	require.NoError(t, err)
	assert.Equal(t, "test-staging", buf.String())
}

func TestRenderTo_PassesTimelockProposal(t *testing.T) {
	t.Parallel()

	r, err := NewMarkdownRenderer(
		WithTemplates(minimalTemplates(`{{ define "proposal" }}{{ .Request.TimelockProposal.Delay.Duration }}{{ end }}`)),
	)
	require.NoError(t, err)

	var buf bytes.Buffer
	err = r.RenderTo(&buf, RenderRequest{
		TimelockProposal: &mcms.TimelockProposal{
			Delay: mcmstypes.NewDuration(30 * time.Minute),
		},
	}, newTestProposal())
	require.NoError(t, err)
	assert.Equal(t, "30m0s", buf.String())
}

func TestRenderTimelockAction(t *testing.T) {
	t.Parallel()

	r, err := NewMarkdownRenderer()
	require.NoError(t, err)

	tests := []struct {
		name     string
		action   mcmstypes.TimelockAction
		contains []string
	}{
		{
			name:   "cancel action is explicit",
			action: mcmstypes.TimelockActionCancel,
			contains: []string{
				"**Timelock action:**",
				"CANCEL",
				"cancels a previously scheduled timelock operation",
			},
		},
		{
			name:   "bypass action is explicit",
			action: mcmstypes.TimelockActionBypass,
			contains: []string{
				"**Timelock action:**",
				"BYPASS",
				"bypasses the timelock delay",
			},
		},
		{
			name:   "schedule action is explicit",
			action: mcmstypes.TimelockActionSchedule,
			contains: []string{
				"**Timelock action:**",
				"SCHEDULE",
				"schedules operations for execution after the timelock delay",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			out := renderToString(t, r, RenderRequest{
				Domain:           "ccip",
				EnvironmentName:  "testnet",
				TimelockProposal: &mcms.TimelockProposal{Action: tt.action},
			}, newTestProposal())

			for _, want := range tt.contains {
				assert.Contains(t, out, want)
			}
		})
	}
}

func TestRenderTimelockAction_OmittedWithoutProposal(t *testing.T) {
	t.Parallel()

	r, err := NewMarkdownRenderer()
	require.NoError(t, err)

	out := renderToString(t, r, RenderRequest{Domain: "ccip", EnvironmentName: "mainnet"}, newTestProposal())

	assert.NotContains(t, out, "Timelock action")
}

func TestWithTemplateFuncs(t *testing.T) {
	t.Parallel()

	customFuncs := template.FuncMap{
		"shout": func(s string) string { return strings.ToUpper(s) },
	}

	r, err := NewMarkdownRenderer(
		WithTemplateFuncs(customFuncs),
		WithTemplates(minimalTemplates(`{{ define "proposal" }}{{ shout "hello" }}{{ end }}`)),
	)
	require.NoError(t, err)

	out := renderToString(t, r, RenderRequest{}, newTestProposal())
	assert.Equal(t, "HELLO", out)
}

func TestMissingTemplateDefinitionsError(t *testing.T) {
	t.Parallel()

	_, err := NewMarkdownRenderer(
		WithTemplates(map[string]string{
			"proposal": `{{ define "proposal" }}only{{ end }}`,
		}),
	)
	require.Error(t, err)
	require.ErrorContains(t, err, "missing required template definitions")
}

func TestWithTemplates_InMemoryOverride(t *testing.T) {
	t.Parallel()

	r, err := NewMarkdownRenderer(
		WithTemplates(minimalTemplates(`{{ define "proposal" }}custom: {{len .Proposal.BatchOperations}} batches{{ end }}`)),
	)
	require.NoError(t, err)

	out := renderToString(t, r, RenderRequest{}, newTestProposal())
	assert.Equal(t, "custom: 1 batches", out)
}

func TestWithTemplateDir(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "proposal.tmpl"), []byte(`{{ define "proposal" }}dir: {{len .Proposal.BatchOperations}}{{ end }}`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "batchOperation.tmpl"), []byte(`{{ define "batchOperation" }}{{ end }}`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "call.tmpl"), []byte(`{{ define "call" }}{{ end }}`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "parameter.tmpl"), []byte(`{{ define "parameter" }}{{ end }}`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "annotations.tmpl"), []byte(`{{ define "annotations" }}{{ end }}`), 0o600))

	r, err := NewMarkdownRenderer(WithTemplateDir(dir))
	require.NoError(t, err)

	out := renderToString(t, r, RenderRequest{}, newTestProposal())
	assert.Equal(t, "dir: 1", out)
}

func TestFormatValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    any
		expected string
	}{
		{"nil", nil, "<nil>"},
		{"string", "hello", "hello"},
		{"int", 42, "42"},
		{"bool", true, "true"},
		{"bytes empty", []byte{}, "0x"},
		{"bytes", []byte{0xde, 0xad, 0xbe, 0xef}, "0xdeadbeef"},
		{"big.Int", big.NewInt(123456789), "123456789"},
		{"big.Int nil", (*big.Int)(nil), "<nil>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.expected, formatValue(tt.input))
		})
	}
}

func TestFormatValue_NilStringer(t *testing.T) {
	t.Parallel()

	var nilBigRat *big.Rat
	assert.Equal(t, "<nil>", formatValue(nilBigRat))
}

func TestFormatValue_FieldValueTypes(t *testing.T) {
	t.Parallel()

	t.Run("AddressField", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, "0xAbC123", formatValue(experimentalanalyzer.AddressField{Value: "0xAbC123"}))
	})

	t.Run("BytesField", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, "0xdeadbeef", formatValue(experimentalanalyzer.BytesField{Value: []byte{0xde, 0xad, 0xbe, 0xef}}))
	})

	t.Run("BytesField empty", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, "0x", formatValue(experimentalanalyzer.BytesField{Value: nil}))
	})

	t.Run("SimpleField", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, "42", formatValue(experimentalanalyzer.SimpleField{Value: "42"}))
	})

	t.Run("ArrayField empty", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, "[]", formatValue(experimentalanalyzer.ArrayField{Elements: nil}))
	})

	t.Run("ArrayField single element", func(t *testing.T) {
		t.Parallel()
		af := experimentalanalyzer.ArrayField{
			Elements: []experimentalanalyzer.FieldValue{
				experimentalanalyzer.SimpleField{Value: "100"},
			},
		}
		assert.Equal(t, "[100]", formatValue(af))
	})

	t.Run("StructField", func(t *testing.T) {
		t.Parallel()
		sf := experimentalanalyzer.StructField{
			Fields: []experimentalanalyzer.NamedField{
				{Name: "IsEnabled", Value: experimentalanalyzer.SimpleField{Value: "true"}},
				{Name: "Capacity", Value: experimentalanalyzer.SimpleField{Value: "1000000"}},
			},
		}
		out := formatValue(sf)
		assert.Equal(t, "{ IsEnabled: true, Capacity: 1000000 }", out)
	})

	t.Run("nested struct in array", func(t *testing.T) {
		t.Parallel()
		af := experimentalanalyzer.ArrayField{
			Elements: []experimentalanalyzer.FieldValue{
				experimentalanalyzer.StructField{
					Fields: []experimentalanalyzer.NamedField{
						{Name: "RemoteChainSelector", Value: experimentalanalyzer.SimpleField{Value: "42"}},
						{Name: "RemotePoolAddresses", Value: experimentalanalyzer.ArrayField{
							Elements: []experimentalanalyzer.FieldValue{
								experimentalanalyzer.AddressField{Value: "0xABC"},
							},
						}},
					},
				},
			},
		}
		out := formatValue(af)
		assert.Contains(t, out, "RemoteChainSelector: 42")
		assert.Contains(t, out, "0xABC")
	})
}

func TestFormatValue_MapsAndSlices(t *testing.T) {
	t.Parallel()

	t.Run("map is JSON-pretty-printed", func(t *testing.T) {
		t.Parallel()

		v := map[string]any{"enabled": true, "capacity": 1000}
		out := formatValue(v)
		assert.True(t, strings.HasPrefix(out, "{"), "expected JSON object, got: %s", out)
		assert.Contains(t, out, "enabled")
		assert.Contains(t, out, "capacity")
	})

	t.Run("slice is JSON-pretty-printed", func(t *testing.T) {
		t.Parallel()

		v := []any{"ethereum", "arbitrum", "polygon"}
		out := formatValue(v)
		assert.True(t, strings.HasPrefix(out, "["), "expected JSON array, got: %s", out)
		assert.Contains(t, out, "ethereum")
	})
}

func TestFindAnnotationValue(t *testing.T) {
	t.Parallel()

	anns := annotation.Annotations{
		annotation.New("severity", "string", "high"),
		annotation.New("label", "string", "important value"),
	}

	assert.Equal(t, "high", findAnnotationValue(anns, "severity"))
	assert.Equal(t, "important value", findAnnotationValue(anns, "label"))
	assert.Nil(t, findAnnotationValue(anns, "nonexistent"))
	assert.Nil(t, findAnnotationValue(nil, "severity"))
}

func TestIsFrameworkAnnotation(t *testing.T) {
	t.Parallel()

	assert.True(t, isFrameworkAnnotation("cld.severity"))
	assert.True(t, isFrameworkAnnotation("cld.risk"))
	assert.True(t, isFrameworkAnnotation("cld.diff"))
	assert.False(t, isFrameworkAnnotation("ccip.lane"))
	assert.False(t, isFrameworkAnnotation(""))
}

func TestHasDisplayAnnotations(t *testing.T) {
	t.Parallel()

	assert.False(t, hasDisplayAnnotations(nil))
	assert.False(t, hasDisplayAnnotations(annotation.Annotations{
		annotation.SeverityAnnotation(annotation.SeverityWarning),
		annotation.RiskAnnotation(annotation.RiskHigh),
	}))
	assert.True(t, hasDisplayAnnotations(annotation.Annotations{
		annotation.SeverityAnnotation(annotation.SeverityWarning),
		annotation.New("ccip.note", "string", "visible"),
	}))
}

func TestCommaGrouped(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "1,000,000", commaGrouped(big.NewInt(1000000)))
	assert.Equal(t, "-1,000", commaGrouped(big.NewInt(-1000)))
	assert.Equal(t, "-10,000,000", commaGrouped("-10000000"))
	assert.Equal(t, "42", commaGrouped("42"))
	assert.Equal(t, "0", commaGrouped(big.NewInt(0)))
}

func TestRenderSeverityAndRisk_Markdown(t *testing.T) {
	t.Parallel()

	call := analyzer.NewAnalyzedCallNode("0xaaaa", "dangerousMethod", nil, nil, nil, "Router", "", nil)
	call.AddAnnotations(
		annotation.SeverityAnnotation(annotation.SeverityWarning),
		annotation.RiskAnnotation(annotation.RiskHigh),
		annotation.New("ccip.lane", "string", "ethereum -> arbitrum"),
	)

	proposal := analyzer.NewAnalyzedProposalNode(analyzer.AnalyzedBatchOperations{
		analyzer.NewAnalyzedBatchOperationNode(1, analyzer.AnalyzedCalls{call}),
	})

	r, err := NewMarkdownRenderer()
	require.NoError(t, err)
	out := renderToString(t, r, RenderRequest{}, proposal)

	assert.Contains(t, out, "> [!CAUTION]\n> Severity: **warning** · Risk: **high**")
	assert.Contains(t, out, "ccip.lane: ethereum -> arbitrum")
	assert.NotContains(t, out, "cld.severity:")
	assert.NotContains(t, out, "cld.risk:")
}

func TestWithTemplateFuncs_OverridesBuiltIn(t *testing.T) {
	t.Parallel()

	r, err := NewMarkdownRenderer(
		WithTemplateFuncs(template.FuncMap{
			"formatParam": func(_ analyzer.AnalyzedParameter) string { return "CUSTOM" },
		}),
	)
	require.NoError(t, err)

	proposal := analyzer.NewAnalyzedProposalNode(analyzer.AnalyzedBatchOperations{
		analyzer.NewAnalyzedBatchOperationNode(1, analyzer.AnalyzedCalls{
			analyzer.NewAnalyzedCallNode("0xaaaa", "test",
				analyzer.AnalyzedParameters{analyzer.NewAnalyzedParameterNode("x", "uint256", big.NewInt(42))},
				nil, nil, "", "", nil,
			),
		}),
	})

	out := renderToString(t, r, RenderRequest{}, proposal)
	// The JSON block keeps the built-in formatting.
	out, _, _ = strings.Cut(out, "<summary>JSON</summary>")
	assert.Contains(t, out, "CUSTOM")
	assert.NotContains(t, out, "42")
}

func TestRenderCallOutputs(t *testing.T) {
	t.Parallel()

	proposal := analyzer.NewAnalyzedProposalNode(analyzer.AnalyzedBatchOperations{
		analyzer.NewAnalyzedBatchOperationNode(1, analyzer.AnalyzedCalls{
			analyzer.NewAnalyzedCallNode("0xaaaa", "getConfig", nil,
				analyzer.AnalyzedParameters{
					analyzer.NewAnalyzedParameterNode("rate", "uint256", big.NewInt(500)),
					analyzer.NewAnalyzedParameterNode("active", "bool", true),
				},
				nil, "", "", nil,
			),
		}),
	})

	r, err := NewMarkdownRenderer()
	require.NoError(t, err)
	out := renderToString(t, r, RenderRequest{}, proposal)

	assert.Contains(t, out, "**Outputs:**")
	assert.Contains(t, out, "<b>rate</b>")
	assert.Contains(t, out, "500")
	assert.Contains(t, out, "<b>active</b>")
	assert.Contains(t, out, "true")
}

func TestRenderDiff_Markdown(t *testing.T) {
	t.Parallel()

	call := analyzer.NewAnalyzedCallNode("0xaaaa", "applyChainUpdates", nil, nil, nil, "TokenPool", "v1.5.0", nil)
	call.AddAnnotations(
		annotation.DiffAnnotation("outbound.capacity", big.NewInt(0), big.NewInt(1000000), "ethereum.uint256"),
		annotation.DiffAnnotation("inbound.rate", big.NewInt(100), big.NewInt(500), "ethereum.uint256"),
	)

	proposal := analyzer.NewAnalyzedProposalNode(analyzer.AnalyzedBatchOperations{
		analyzer.NewAnalyzedBatchOperationNode(1, analyzer.AnalyzedCalls{call}),
	})

	r, err := NewMarkdownRenderer()
	require.NoError(t, err)
	out := renderToString(t, r, RenderRequest{}, proposal)

	assert.Contains(t, out, "**Changes:**")
	assert.Contains(t, out, "<tr><td>outbound.capacity</td><td><code>0</code></td><td><code>1,000,000</code></td></tr>")
	assert.Contains(t, out, "<tr><td>inbound.rate</td><td><code>100</code></td><td><code>500</code></td></tr>")
}

func TestDiffFuncmap(t *testing.T) {
	t.Parallel()

	t.Run("renderDiff with field and value type", func(t *testing.T) {
		t.Parallel()

		dv := annotation.DiffValue{Field: "rate", Old: big.NewInt(100), New: big.NewInt(200), ValueType: "ethereum.uint256"}
		assert.Equal(t, "**rate:** ~~100~~ -> **200**", renderDiff(dv))
	})

	t.Run("renderDiff without field", func(t *testing.T) {
		t.Parallel()

		dv := annotation.DiffValue{Old: "old", New: "new"}
		assert.Equal(t, "~~old~~ -> **new**", renderDiff(dv))
	})

	t.Run("renderDiff without value type skips type-specific formatting", func(t *testing.T) {
		t.Parallel()

		dv := annotation.DiffValue{Field: "rate", Old: big.NewInt(1000000), New: big.NewInt(2000000)}
		assert.Equal(t, "**rate:** ~~1000000~~ -> **2000000**", renderDiff(dv))
	})

	t.Run("diffAnnotations extracts only diff values", func(t *testing.T) {
		t.Parallel()

		anns := annotation.Annotations{
			annotation.SeverityAnnotation(annotation.SeverityWarning),
			annotation.DiffAnnotation("a", 1, 2, ""),
			annotation.New("ccip.lane", "string", "eth -> arb"),
			annotation.DiffAnnotation("b", 3, 4, ""),
		}
		diffs := diffAnnotations(anns)
		assert.Len(t, diffs, 2)
		assert.Equal(t, "a", diffs[0].Field)
		assert.Equal(t, "b", diffs[1].Field)
	})

	t.Run("diffAnnotations returns nil when no diffs", func(t *testing.T) {
		t.Parallel()

		anns := annotation.Annotations{
			annotation.SeverityAnnotation(annotation.SeverityInfo),
		}
		assert.Nil(t, diffAnnotations(anns))
	})
}

func TestAnnotationsRenderedInOutput(t *testing.T) {
	t.Parallel()

	target := analyzer.NewAnalyzedParameterNode("target", "address", "abcd")
	target.AddAnnotations(
		annotation.New("label", "string", "destination contract"),
	)

	proposal := analyzer.NewAnalyzedProposalNode(analyzer.AnalyzedBatchOperations{
		analyzer.NewAnalyzedBatchOperationNode(1, analyzer.AnalyzedCalls{
			analyzer.NewAnalyzedCallNode("0xaaaa", "setConfig",
				analyzer.AnalyzedParameters{target},
				nil, nil, "", "", nil,
			),
		}),
	})

	r, err := NewMarkdownRenderer()
	require.NoError(t, err)
	out := renderToString(t, r, RenderRequest{}, proposal)

	assert.Contains(t, out, "destination contract")
}

func TestAlertKind(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "CAUTION", alertKind("warning", "high"))
	assert.Equal(t, "CAUTION", alertKind("error", nil))
	assert.Equal(t, "WARNING", alertKind("warning", "low"))
	assert.Equal(t, "NOTE", alertKind("info", nil))
	assert.Empty(t, alertKind(nil, nil))
}

func TestPathAnnotationsRenderedNextToValues(t *testing.T) {
	t.Parallel()

	updates := analyzer.NewAnalyzedParameterNode("onRampUpdates", "(uint64,address)[]", experimentalanalyzer.ArrayField{
		Elements: []experimentalanalyzer.FieldValue{
			experimentalanalyzer.StructField{Fields: []experimentalanalyzer.NamedField{
				{Name: "DestChainSelector", Value: experimentalanalyzer.SimpleField{Value: "42"}},
				{Name: "OnRamp", Value: experimentalanalyzer.AddressField{Value: "0x1111111111111111111111111111111111111111"}},
			}},
		},
	})
	updates.AddAnnotations(
		annotation.NewAtPath("address", "string", "[0].OnRamp", "OnRamp 2.0.0"),
		annotation.NewAtPath("address", "string", "[1].OnRamp", "not in the value"),
	)
	router := analyzer.NewAnalyzedParameterNode("router", "address", "0x2222222222222222222222222222222222222222")
	router.AddAnnotations(annotation.NewAtPath("address", "string", "", "Router 1.2.0"))

	proposal := analyzer.NewAnalyzedProposalNode(analyzer.AnalyzedBatchOperations{
		analyzer.NewAnalyzedBatchOperationNode(1, analyzer.AnalyzedCalls{
			analyzer.NewAnalyzedCallNode("0xaaaa", "applyRampUpdates",
				analyzer.AnalyzedParameters{updates, router},
				nil, nil, "", "", nil,
			),
		}),
	})

	r, err := NewMarkdownRenderer()
	require.NoError(t, err)
	out, block, _ := strings.Cut(renderToString(t, r, RenderRequest{}, proposal), "```json\n")

	assert.Contains(t, out, "<code>0x1111111111111111111111111111111111111111</code> <sub>OnRamp 2.0.0</sub>")
	assert.Contains(t, out, "<code>0x2222222222222222222222222222222222222222</code> <sub>Router 1.2.0</sub>")
	assert.NotContains(t, out, "[0].OnRamp → OnRamp 2.0.0", "placed annotations are not repeated under the name")
	assert.Contains(t, out, "<i>address: [1].OnRamp → not in the value</i>", "unmatched paths stay under the name")
	assert.Contains(t, block, `"value":"[0].OnRamp → OnRamp 2.0.0","path":"[0].OnRamp"`)
}
