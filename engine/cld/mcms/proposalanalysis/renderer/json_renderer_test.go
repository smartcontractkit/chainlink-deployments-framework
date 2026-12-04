package renderer

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMarkdownRenderer_EmbeddedJSON(t *testing.T) {
	t.Parallel()

	r, err := NewMarkdownRenderer()
	require.NoError(t, err)
	out := renderToString(t, r, RenderRequest{Domain: "ccip", EnvironmentName: "mainnet"}, goldenProposal())

	_, block, found := strings.Cut(out, "<summary>JSON</summary>\n\n```json\n")
	require.True(t, found, "embedded JSON block missing")
	block, _, found = strings.Cut(block, "\n```\n</details>")
	require.True(t, found, "embedded JSON block not terminated")

	var got struct {
		SchemaVersion int `json:"schemaVersion"`
		Batches       []struct {
			ChainSelector uint64 `json:"chainSelector"`
			Calls         []struct {
				Name   string `json:"name"`
				Inputs []struct {
					Name    string `json:"name"`
					Display string `json:"display"`
				} `json:"inputs"`
			} `json:"calls"`
		} `json:"batches"`
	}
	require.NoError(t, json.Unmarshal([]byte(block), &got))
	assert.Equal(t, JSONSchemaVersion, got.SchemaVersion)
	require.Len(t, got.Batches, 2)
	assert.Equal(t, uint64(5009297550715157269), got.Batches[0].ChainSelector)
	assert.Equal(t, "setRateLimiterConfig", got.Batches[0].Calls[0].Name)
	assert.Equal(t, "1,000,000,000,000,000,000", got.Batches[0].Calls[0].Inputs[1].Display)

}
