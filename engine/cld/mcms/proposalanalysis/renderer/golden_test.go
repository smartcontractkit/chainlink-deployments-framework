package renderer

import (
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/mcms/proposalanalysis/analyzer"
	"github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/mcms/proposalanalysis/analyzer/annotation"
)

func goldenProposal() *analyzer.AnalyzedProposalNode {
	type destChainConfig struct {
		IsEnabled                         bool   `json:"IsEnabled"`
		MaxNumberOfTokensPerMsg           uint16 `json:"MaxNumberOfTokensPerMsg"`
		MaxDataBytes                      uint32 `json:"MaxDataBytes"`
		DestGasPerPayloadByteBase         uint8  `json:"DestGasPerPayloadByteBase"`
		DestDataAvailabilityMultiplierBps uint16 `json:"DestDataAvailabilityMultiplierBps"`
		ChainFamilySelector               string `json:"ChainFamilySelector"`
		GasMultiplierWeiPerEth            uint64 `json:"GasMultiplierWeiPerEth"`
	}

	type destChainConfigArg struct {
		DestChainSelector string          `json:"DestChainSelector"`
		DestChainConfig   destChainConfig `json:"DestChainConfig"`
	}

	targetParam := analyzer.NewAnalyzedParameterNode(
		"target", "address", "0xAbCdEf1234567890abcdef1234567890abcdef12",
	)
	targetParam.AddAnnotations(
		annotation.New("label", "string", "destination contract"),
	)

	amountParam := analyzer.NewAnalyzedParameterNode(
		"amount", "uint256", big.NewInt(1000000000000000000),
	)

	enabledParam := analyzer.NewAnalyzedParameterNode("enabled", "bool", true)
	destChainConfigArgsParam := analyzer.NewAnalyzedParameterNode(
		"destChainConfigArgs",
		"((uint64,(bool,uint16,uint32,uint32,uint32,uint8,uint8,uint16,uint32,uint16,uint16,bytes4,bool,uint16,uint32,uint32,uint64,uint32,uint32))[])",
		[]destChainConfigArg{
			{
				DestChainSelector: "aptos-testnet (743186221051783445)",
				DestChainConfig: destChainConfig{
					IsEnabled:                         true,
					MaxNumberOfTokensPerMsg:           1,
					MaxDataBytes:                      30000,
					DestGasPerPayloadByteBase:         0,
					DestDataAvailabilityMultiplierBps: 0,
					ChainFamilySelector:               "0xac77ffec",
					GasMultiplierWeiPerEth:            1100000000000000000,
				},
			},
			{
				DestChainSelector: "sui-testnet (9762610643973837292)",
				DestChainConfig: destChainConfig{
					IsEnabled:                         true,
					MaxNumberOfTokensPerMsg:           1,
					MaxDataBytes:                      16000,
					DestGasPerPayloadByteBase:         16,
					DestDataAvailabilityMultiplierBps: 1,
					ChainFamilySelector:               "0xc4e05953",
					GasMultiplierWeiPerEth:            1100000000000000000,
				},
			},
		},
	)
	destChainConfigArgsParam.AddAnnotations(annotation.New("note", "string", "multi-chain destination configuration"))

	call1 := analyzer.NewAnalyzedCallNode(
		"0x1111111111111111111111111111111111111111", "setRateLimiterConfig",
		analyzer.AnalyzedParameters{
			targetParam,
			amountParam,
			enabledParam,
			analyzer.NewAnalyzedParameterNode("proof", "bytes", []byte{0xde, 0xad, 0xbe, 0xef}),
			destChainConfigArgsParam,
		},
		nil, []byte{0xde, 0xad, 0xbe, 0xef, 0x01}, "OnRamp", "v1.5.0",
		map[string]any{"value": json.Number("1500000000000000000")},
	)
	call1.AddAnnotations(
		annotation.SeverityAnnotation(annotation.SeverityWarning),
		annotation.RiskAnnotation(annotation.RiskHigh),
		annotation.New("ccip.lane", "string", "ethereum -> arbitrum"),
		annotation.DiffAnnotation("outboundRateLimit", big.NewInt(0), big.NewInt(1000000), "ethereum.uint256"),
	)

	call2 := analyzer.NewAnalyzedCallNode(
		"0x2222222222222222222222222222222222222222", "transfer",
		analyzer.AnalyzedParameters{
			analyzer.NewAnalyzedParameterNode("to", "address", "0xdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef"),
			analyzer.NewAnalyzedParameterNode("value", "uint256", big.NewInt(500)),
		},
		nil, nil, "ERC20", "", nil,
	)
	call2.AddAnnotations(annotation.New("memo", "string", "<img src=x onerror=alert(1)> is escaped"))

	batch1 := analyzer.NewAnalyzedBatchOperationNode(
		5009297550715157269, analyzer.AnalyzedCalls{call1, call2},
	)
	batch1.AddAnnotations(annotation.New("batch.note", "string", "first batch"))

	batch2 := analyzer.NewAnalyzedBatchOperationNode(
		13264668187771770619, analyzer.AnalyzedCalls{
			analyzer.NewAnalyzedCallNode(
				"0x3333333333333333333333333333333333333333", "pause",
				nil, nil, nil, "", "", nil,
			),
		},
	)

	solanaCall := analyzer.NewAnalyzedCallNode(
		"CbYiUaBi9nx1m3XhADWTdPoN25zeg5qDFBpbEfWKmrCL", "ApproveSender",
		analyzer.AnalyzedParameters{
			analyzer.NewAnalyzedParameterNode("Params", "example_ccip_receiver_v2.SenderParams", map[string]any{
				"chain_selector": json.Number("3016212468291539606"),
				"remote_sender":  "0x000000000000000000000000c6e670b7027978670d949d34784375f9b6d13f67",
			}),
			analyzer.NewAnalyzedParameterNode("Config", "solana.PublicKey", "8uRiAeyAYax6guFgTNhQ9FaboxttBri23zjKfu9ee8VX"),
			analyzer.NewAnalyzedParameterNode("Authority", "solana.PublicKey", "GoFoFfEDgALWRTw5dSY3VZQSwbFpvBEhDv1sFAWzYpbf"),
		},
		nil, []byte{1, 2, 3}, "TestReceiver", "2.1.0",
		map[string]any{
			"value": json.Number("0"),
			"accounts": []any{
				map[string]any{"PublicKey": "8uRiAeyAYax6guFgTNhQ9FaboxttBri23zjKfu9ee8VX", "IsWritable": true, "IsSigner": false},
				map[string]any{"PublicKey": "GoFoFfEDgALWRTw5dSY3VZQSwbFpvBEhDv1sFAWzYpbf", "IsWritable": true, "IsSigner": true},
				map[string]any{"PublicKey": "SysvarRent111111111111111111111111111111111", "IsWritable": false, "IsSigner": false},
			},
		},
	)
	batch3 := analyzer.NewAnalyzedBatchOperationNode(16423721717087811551, analyzer.AnalyzedCalls{solanaCall})

	return analyzer.NewAnalyzedProposalNode(
		analyzer.AnalyzedBatchOperations{batch1, batch2, batch3},
	)
}

func TestGolden_Markdown(t *testing.T) {
	t.Parallel()

	r, err := NewMarkdownRenderer()
	require.NoError(t, err)

	out := renderToString(t, r,
		RenderRequest{Domain: "ccip", EnvironmentName: "mainnet"},
		goldenProposal(),
	)

	golden := filepath.Join("testdata", "golden_markdown.md")
	expected, err := os.ReadFile(golden)
	require.NoError(t, err)
	require.Equal(t, string(expected), out)
}
