// Package onchain provides chain loaders for testing infrastructure.
package onchain

import (
	"testing"
	"time"

	chainselectors "github.com/smartcontractkit/chain-selectors"

	fchain "github.com/smartcontractkit/chainlink-deployments-framework/chain"
	solanaprov "github.com/smartcontractkit/chainlink-deployments-framework/chain/solana/provider"
)

// SolanaContainerConfig is the configuration for the Solana container loader.
type SolanaContainerConfig struct {
	// Image overrides the Solana validator container image.
	Image string
	// DockerCmdParamsOverrides adds flags to the Solana validator command in the container.
	DockerCmdParamsOverrides []string
}

// NewSolanaContainerLoader creates a new Solana chain loader with program configuration using CTF.
// The programsPath specifies the directory containing Solana programs, and programIDs maps
// program names to their deployment addresses.
func NewSolanaContainerLoader(
	programsPath string, programIDs map[string]string,
) *ChainLoader {
	return NewSolanaContainerLoaderWithConfig(programsPath, programIDs, SolanaContainerConfig{})
}

// NewSolanaContainerLoaderWithConfig creates a new Solana chain loader with program configuration
// and a custom validator image or command flags using CTF.
func NewSolanaContainerLoaderWithConfig(
	programsPath string, programIDs map[string]string, cfg SolanaContainerConfig,
) *ChainLoader {
	return &ChainLoader{
		selectors: getTestSelectorsByFamily(chainselectors.FamilySolana),
		factory: func(t *testing.T, selector uint64) (fchain.BlockChain, error) {
			t.Helper()

			return solanaprov.NewCTFChainProvider(
				t, selector, solanaProviderConfig(programsPath, programIDs, cfg),
			).Initialize(t.Context())
		},
	}
}

// solanaProviderConfig builds the CTF provider configuration for the Solana container loader.
func solanaProviderConfig(
	programsPath string, programIDs map[string]string, cfg SolanaContainerConfig,
) solanaprov.CTFChainProviderConfig {
	return solanaprov.CTFChainProviderConfig{
		Once:                         once,
		DeployerKeyGen:               solanaprov.PrivateKeyRandom(),
		ProgramsPath:                 programsPath,
		ProgramIDs:                   programIDs,
		WaitDelayAfterContainerStart: 15 * time.Second, // we have slot errors that force retries if the chain is not given enough time to boot
		Image:                        cfg.Image,
		DockerCmdParamsOverrides:     cfg.DockerCmdParamsOverrides,
	}
}
