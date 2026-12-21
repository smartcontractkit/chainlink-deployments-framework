package onchain

import (
	"testing"
	"time"

	chainselectors "github.com/smartcontractkit/chain-selectors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_NewContainerLoaderSolana(t *testing.T) {
	t.Parallel()

	programsPath := "/test/programs"
	programIDs := map[string]string{
		"test_program": "11111111111111111111111111111111",
	}

	loader := NewSolanaContainerLoader(programsPath, programIDs)
	require.NotNil(t, loader)

	// Should have the same selectors as getTestSelectorsByFamily returns
	require.NotNil(t, loader.selectors)
	want := getTestSelectorsByFamily(chainselectors.FamilySolana)
	assert.Equal(t, want, loader.selectors)

	// Note: We can't actually call the factory without starting containers,
	// but we can verify it exists.
	require.NotNil(t, loader.factory)
}

func Test_NewSolanaContainerLoaderWithConfig(t *testing.T) {
	t.Parallel()

	loader := NewSolanaContainerLoaderWithConfig(
		"/test/programs",
		map[string]string{},
		SolanaContainerConfig{
			Image:                    "custom/validator:agave-4.4.1",
			DockerCmdParamsOverrides: []string{"--alpenglow", "--ticks-per-slot", "16"},
		},
	)
	require.NotNil(t, loader)
	assert.Equal(t, getTestSelectorsByFamily(chainselectors.FamilySolana), loader.selectors)
	require.NotNil(t, loader.factory)
}

func Test_solanaProviderConfig(t *testing.T) {
	t.Parallel()

	cfg := solanaProviderConfig(
		"/test/programs",
		map[string]string{"test_program": "program-id"},
		SolanaContainerConfig{
			Image:                    "custom/validator:agave-4.4.1",
			DockerCmdParamsOverrides: []string{"--alpenglow", "--ticks-per-slot", "16"},
		},
	)

	assert.Equal(t, "custom/validator:agave-4.4.1", cfg.Image)
	assert.Equal(t, []string{"--alpenglow", "--ticks-per-slot", "16"}, cfg.DockerCmdParamsOverrides)
	assert.Equal(t, 15*time.Second, cfg.WaitDelayAfterContainerStart)
	assert.Equal(t, "/test/programs", cfg.ProgramsPath)
	assert.Equal(t, map[string]string{"test_program": "program-id"}, cfg.ProgramIDs)
}
