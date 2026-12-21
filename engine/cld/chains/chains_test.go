package chains

import (
	"encoding/hex"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/gagliardetto/solana-go"
	chainsel "github.com/smartcontractkit/chain-selectors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"

	"github.com/smartcontractkit/chainlink-deployments-framework/pkg/logger"

	"github.com/smartcontractkit/chainlink-deployments-framework/chain/evm/gas"
	fsolana "github.com/smartcontractkit/chainlink-deployments-framework/chain/solana"
	"github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/config"
	cfgenv "github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/config/env"
	cfgnet "github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/config/network"
)

func Test_newChainLoaders(t *testing.T) {
	t.Parallel()

	lggr := logger.Test(t)
	networks := &cfgnet.Config{}

	tests := []struct {
		name          string
		onchainConfig cfgenv.OnchainConfig
		wantLoaders   []string // Expected chain families with loaders
	}{
		{
			name: "All credentials provided",
			onchainConfig: cfgenv.OnchainConfig{
				EVM: cfgenv.EVMConfig{
					DeployerKey: "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
				},
				Tron: cfgenv.TronConfig{
					DeployerKey: "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
				},
				Solana: cfgenv.SolanaConfig{
					WalletKey:       "test-key",
					ProgramsDirPath: "/tmp/programs",
				},
				Aptos: cfgenv.AptosConfig{
					DeployerKey: "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
				},
				Sui: cfgenv.SuiConfig{
					DeployerKey: "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
				},
				Ton: cfgenv.TonConfig{
					DeployerKey: "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
				},
				Stellar: cfgenv.StellarConfig{
					DeployerKey: "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
				},
				Canton: cfgenv.CantonConfig{
					JWTToken: "test-jwt",
				},
			},
			wantLoaders: []string{
				chainsel.FamilyEVM,
				chainsel.FamilyTron,
				chainsel.FamilySolana,
				chainsel.FamilyAptos,
				chainsel.FamilySui,
				chainsel.FamilyTon,
				chainsel.FamilyStellar,
				chainsel.FamilyCanton,
			},
		},
		{
			name: "No EVM credentials - EVM skipped",
			onchainConfig: cfgenv.OnchainConfig{
				Tron: cfgenv.TronConfig{
					DeployerKey: "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
				},
			},
			wantLoaders: []string{
				chainsel.FamilyTron,
			},
		},
		{
			name: "KMS configured - EVM and Tron loaded",
			onchainConfig: cfgenv.OnchainConfig{
				KMS: cfgenv.KMSConfig{
					KeyID:     "test-key-id",
					KeyRegion: "us-west-2",
				},
			},
			wantLoaders: []string{
				chainsel.FamilyEVM,
				chainsel.FamilyTron,
			},
		},
		{
			name: "Ed25519 KMS configured - Stellar loaded",
			onchainConfig: cfgenv.OnchainConfig{
				KMSEd25519: cfgenv.KMSEd25519Config{
					KeyID:     "test-ed25519-key-id",
					KeyRegion: "us-west-2",
				},
			},
			wantLoaders: []string{
				chainsel.FamilyStellar,
			},
		},
		{
			name: "Ed25519 KMS and Stellar deployer key - Stellar loaded once",
			onchainConfig: cfgenv.OnchainConfig{
				KMSEd25519: cfgenv.KMSEd25519Config{
					KeyID:     "test-ed25519-key-id",
					KeyRegion: "us-west-2",
				},
				Stellar: cfgenv.StellarConfig{
					DeployerKey: "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
				},
			},
			wantLoaders: []string{
				chainsel.FamilyStellar,
			},
		},
		{
			name: "Partial Ed25519 KMS config - Stellar skipped",
			onchainConfig: cfgenv.OnchainConfig{
				KMSEd25519: cfgenv.KMSEd25519Config{
					KeyID: "test-ed25519-key-id", // no region, so KMS is not usable
				},
			},
			wantLoaders: []string{},
		},
		{
			name: "Ed25519 KMS without Solana opt-in - Solana skipped",
			onchainConfig: cfgenv.OnchainConfig{
				KMSEd25519: cfgenv.KMSEd25519Config{
					KeyID:     "test-ed25519-key-id",
					KeyRegion: "us-west-2",
				},
				Solana: cfgenv.SolanaConfig{
					ProgramsDirPath: "/tmp/programs",
				},
			},
			wantLoaders: []string{
				chainsel.FamilyStellar,
			},
		},
		{
			name: "Solana opted into Ed25519 KMS without wallet key - Solana loaded",
			onchainConfig: cfgenv.OnchainConfig{
				KMSEd25519: cfgenv.KMSEd25519Config{
					KeyID:     "test-ed25519-key-id",
					KeyRegion: "us-west-2",
				},
				Solana: cfgenv.SolanaConfig{
					ProgramsDirPath: "/tmp/programs",
					UseKMSEd25519:   true,
				},
			},
			wantLoaders: []string{
				chainsel.FamilySolana,
				chainsel.FamilyStellar,
			},
		},
		{
			name: "Solana opted into Ed25519 KMS without program path - Solana skipped",
			onchainConfig: cfgenv.OnchainConfig{
				Solana: cfgenv.SolanaConfig{
					UseKMSEd25519: true,
				},
			},
			wantLoaders: []string{},
		},
		{
			name:          "No credentials - all chains skipped",
			onchainConfig: cfgenv.OnchainConfig{},
			wantLoaders:   []string{},
		},
		{
			name: "Only EVM deployer key",
			onchainConfig: cfgenv.OnchainConfig{
				EVM: cfgenv.EVMConfig{
					DeployerKey: "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
				},
			},
			wantLoaders: []string{
				chainsel.FamilyEVM,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			loaders := newChainLoaders(lggr, networks, tt.onchainConfig)

			// Check that we got the expected number of loaders
			assert.Len(t, loaders, len(tt.wantLoaders),
				"Expected %d loaders but got %d", len(tt.wantLoaders), len(loaders))

			// Check that each expected family has a loader
			for _, family := range tt.wantLoaders {
				assert.Contains(t, loaders, family, "Expected loader for family %s", family)
			}

			// Check that we don't have unexpected loaders
			for family := range loaders {
				assert.Contains(t, tt.wantLoaders, family, "Unexpected loader for family %s", family)
			}
		})
	}
}

func Test_LoadChains(t *testing.T) {
	t.Parallel()

	var (
		fakeSrv = newFakeRPCServer(t)

		evmSelector     = chainsel.TEST_1000.Selector
		solanaSelector  = chainsel.TEST_22222222222222222222222222222222222222222222.Selector
		aptosSelector   = chainsel.APTOS_LOCALNET.Selector
		tronSelector    = chainsel.TRON_TESTNET_NILE.Selector
		suiSelector     = chainsel.SUI_LOCALNET.Selector
		stellarSelector = chainsel.STELLAR_TESTNET.Selector
		// tonSelector    = chainsel.TON_TESTNET.Selector
	)

	networks := []cfgnet.Network{
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: evmSelector,
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "evm_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            fakeSrv.URL + "/evm",
					WSURL:              "ws://evm-ws",
				},
			},
		},
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: solanaSelector,
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "solana_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            "http://solana-rpc",
					WSURL:              "ws://solana-ws",
				},
			},
		},
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: aptosSelector,
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "aptos_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            "http://aptos-rpc",
					WSURL:              "",
				},
			},
		},
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: tronSelector,
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "tron_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            "http://tron-rpc",
					WSURL:              "",
				},
			},
		},
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: suiSelector,
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "sui_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            "http://sui-rpc",
					WSURL:              "",
				},
			},
		},
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: stellarSelector,
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "stellar_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            "http://stellar-rpc",
					WSURL:              "",
				},
			},
			Metadata: cfgnet.StellarMetadata{
				NetworkPassphrase: "Test SDF Network ; September 2015",
				FriendbotURL:      "https://friendbot.stellar.org",
			},
		},
		// TON API Client requires to connect to a liteserver on initialization,
		// however, testing with actual liteserver could be fragile, disabling test for now:
		// {
		// 	Type:          cfgnet.NetworkTypeTestnet,
		// 	ChainSelector: tonSelector,
		// 	RPCs: []cfgnet.RPC{
		// 		{
		// 			RPCName:            "ton_rpc",
		// 			PreferredURLScheme: "http",
		// 			// public testnet liteserver. ref: https://ton-blockchain.github.io/global.config.json
		// 			HTTPURL: "liteserver://n4VDnSCUuSpjnCyUk9e3QOOd6o0ItSWYbTnW3Wnn8wk=@5.9.10.47:19949",
		// 			WSURL:   "",
		// 		},
		// 	},
		// },
	}
	networksConfig := cfgnet.NewConfig(networks)

	// Generate a random EVM private key for testing
	evmKey, err := crypto.GenerateKey()
	require.NoError(t, err)
	evmKeyHex := hex.EncodeToString(crypto.FromECDSA(evmKey))

	// Generate a random Solana keypair for testing
	solKey, err := solana.NewRandomPrivateKey()
	require.NoError(t, err)

	// Create a temporary directory for Solana programs
	solProgramsPath := t.TempDir()

	// Compose onchain config
	onchainConfig := cfgenv.OnchainConfig{
		EVM: cfgenv.EVMConfig{
			DeployerKey: evmKeyHex,
			Seth:        &cfgenv.SethConfig{},
		},
		Solana: cfgenv.SolanaConfig{
			WalletKey:       solKey.String(),
			ProgramsDirPath: solProgramsPath,
		},
		Aptos: cfgenv.AptosConfig{
			DeployerKey: "0xE4FD0E90D32CB98DC6AD64516A421E8C2731870217CDBA64203CEB158A866304",
		},
		Tron: cfgenv.TronConfig{
			DeployerKey: evmKeyHex, // Uses the same key as the EVM chain
		},
		Sui: cfgenv.SuiConfig{
			DeployerKey: "0xA1B2C3D4E5F60718293A4B5C6D7E8F90123456789ABCDEF0123456789ABCDEF0", // Mock private key
		},
		Ton: cfgenv.TonConfig{
			DeployerKey:   "0b1f7dbb19112fdac53344cf49731e41bfc420ac6a71d38c89fb38d04a6563d99aa3d1fa430550e8de5171ec55453b4e048c1701cadfa56726d489c56d67bab3", // Mock private key
			WalletVersion: "V4R2",
		},
		Stellar: cfgenv.StellarConfig{
			DeployerKey: "0x0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		},
	}

	tests := []struct {
		name              string
		giveNetworkConfig *cfgnet.Config
		giveOnchainConfig cfgenv.OnchainConfig
		giveSelectors     []uint64
		wantCount         int
		wantErr           string
	}{
		{
			name:              "loads all valid chains",
			giveNetworkConfig: networksConfig,
			giveOnchainConfig: onchainConfig,
			giveSelectors:     []uint64{evmSelector, solanaSelector, aptosSelector, tronSelector, suiSelector, stellarSelector},
			wantCount:         6,
		},
		{
			name:              "fails with unknown selector",
			giveNetworkConfig: networksConfig,
			giveOnchainConfig: onchainConfig,
			giveSelectors:     []uint64{9999999},
			wantErr:           "unable to get chain family for selector 9999999",
		},
		{
			name:              "skips selector not found in networks",
			giveNetworkConfig: networksConfig,
			giveOnchainConfig: onchainConfig,
			giveSelectors:     []uint64{evmSelector, chainsel.TEST_90000001.Selector},
			wantErr:           "failed to load 1 out of 2 chains",
		},
		{
			name: "fails to load a chain",
			giveNetworkConfig: cfgnet.NewConfig([]cfgnet.Network{
				{
					Type:          cfgnet.NetworkTypeTestnet,
					ChainSelector: evmSelector,
					RPCs: []cfgnet.RPC{
						{
							RPCName:            "evm_rpc",
							PreferredURLScheme: "http",
							HTTPURL:            "invalid.url", // Use an invalid URL to force an error
							WSURL:              "ws://evm-ws",
						},
					},
				},
			}),
			giveOnchainConfig: onchainConfig,
			giveSelectors:     []uint64{evmSelector},
			wantCount:         0,
			wantErr:           "failed to load 1 out of 1 chains",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var (
				ctx  = t.Context()
				lggr = logger.Test(t)
			)

			cfg := &config.Config{
				Networks: tt.giveNetworkConfig,
				Env: &cfgenv.Config{
					Onchain: tt.giveOnchainConfig,
				},
			}

			chains, err := LoadChains(ctx, lggr, cfg, tt.giveSelectors)

			if tt.wantErr != "" {
				require.Error(t, err)
				assert.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
				assert.Len(t, maps.Collect(chains.All()), tt.wantCount)
			}
		})
	}
}

func Test_chainLoaderAptos_Load(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	// Test chain selector for Aptos mainnet
	var aptosSelector = chainsel.APTOS_LOCALNET.Selector

	// Create test network config
	networkCfg := cfgnet.NewConfig([]cfgnet.Network{
		{
			Type:          cfgnet.NetworkTypeMainnet,
			ChainSelector: aptosSelector,
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "aptos_localnet_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            "https://fullnode.localnet.aptoslabs.com/v1",
					WSURL:              "", // This is not used for Aptos
				},
			},
		},
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: 999999, // Different chain for testing
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "other_chain_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            "https://other.rpc.com",
					WSURL:              "",
				},
			},
		},
	})

	// Create test secrets with Aptos deployer key
	onchainConfig := cfgenv.OnchainConfig{
		Aptos: cfgenv.AptosConfig{
			DeployerKey: "0xE4FD0E90D32CB98DC6AD64516A421E8C2731870217CDBA64203CEB158A866304", // Mock private key
		},
	}

	tests := []struct {
		name              string
		giveSelector      uint64
		giveNetworkConfig *cfgnet.Config
		giveOnchainConfig cfgenv.OnchainConfig
		wantErr           string
	}{
		{
			name:              "successful load",
			giveSelector:      aptosSelector,
			giveNetworkConfig: networkCfg,
			giveOnchainConfig: onchainConfig,
		},
		{
			name:              "network not found",
			giveSelector:      88888888, // Non-existent chain selector
			giveNetworkConfig: networkCfg,
			giveOnchainConfig: onchainConfig,
			wantErr:           "not found in configuration",
		},
		{
			name:         "no RPCs configured",
			giveSelector: 777777,
			giveNetworkConfig: cfgnet.NewConfig([]cfgnet.Network{
				{
					Type:          cfgnet.NetworkTypeTestnet,
					ChainSelector: 777777,
					RPCs:          []cfgnet.RPC{}, // Empty RPCs slice
				},
			}),
			giveOnchainConfig: onchainConfig,
			wantErr:           "no RPCs found for chain selector: 777777",
		},
		{
			name:              "empty private key",
			giveSelector:      aptosSelector,
			giveNetworkConfig: networkCfg,
			giveOnchainConfig: cfgenv.OnchainConfig{
				Aptos: cfgenv.AptosConfig{
					DeployerKey: "",
				},
			},
			wantErr: "failed to initialize Aptos chain",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Create the chain loader
			loader := newChainLoaderAptos(tt.giveNetworkConfig, tt.giveOnchainConfig)
			require.NotNil(t, loader)

			// Test the Load method
			chain, err := loader.Load(ctx, tt.giveSelector)

			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
				assert.Nil(t, chain)
			} else {
				require.NoError(t, err)
				require.NotNil(t, chain)

				// Verify that the chain has the correct selector
				assert.Equal(t, tt.giveSelector, chain.ChainSelector())

				// Verify that the chain family is Aptos
				assert.Equal(t, "aptos", chain.Family())
			}
		})
	}
}

func Test_chainLoaderSui_Load(t *testing.T) {
	t.Parallel()

	var suiSelector = chainsel.SUI_LOCALNET.Selector

	networkCfg := cfgnet.NewConfig([]cfgnet.Network{
		{
			Type:          cfgnet.NetworkTypeMainnet,
			ChainSelector: suiSelector,
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "sui_localnet_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            "https://fullnode.localnet.suilabs.com/v1",
					WSURL:              "", // This is not used for Sui
				},
			},
		},
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: 999999, // Different chain for testing
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "other_chain_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            "https://other.rpc.com",
					WSURL:              "",
				},
			},
		},
	})

	onchainConfig := cfgenv.OnchainConfig{
		Sui: cfgenv.SuiConfig{
			DeployerKey: "0xA1B2C3D4E5F60718293A4B5C6D7E8F90123456789ABCDEF0123456789ABCDEF0", // Mock private key
		},
	}

	tests := []struct {
		name              string
		giveSelector      uint64
		giveNetworkConfig *cfgnet.Config
		giveOnchainConfig cfgenv.OnchainConfig
		wantErr           string
	}{
		{
			name:              "successful load",
			giveSelector:      suiSelector,
			giveNetworkConfig: networkCfg,
			giveOnchainConfig: onchainConfig,
		},
		{
			name:              "network not found",
			giveSelector:      88888888, // Non-existent chain selector
			giveNetworkConfig: networkCfg,
			giveOnchainConfig: onchainConfig,
			wantErr:           "not found in configuration",
		},
		{
			name:         "no RPCs configured",
			giveSelector: 777777,
			giveNetworkConfig: cfgnet.NewConfig([]cfgnet.Network{
				{
					Type:          cfgnet.NetworkTypeTestnet,
					ChainSelector: 777777,
					RPCs:          []cfgnet.RPC{},
				},
			}),
			giveOnchainConfig: onchainConfig,
			wantErr:           "no RPCs found for chain selector: 777777",
		},
		{
			name:              "empty private key",
			giveSelector:      suiSelector,
			giveNetworkConfig: networkCfg,
			giveOnchainConfig: cfgenv.OnchainConfig{
				Sui: cfgenv.SuiConfig{
					DeployerKey: "",
				},
			},
			wantErr: "failed to initialize Sui chain",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			loader := newChainLoaderSui(tt.giveNetworkConfig, tt.giveOnchainConfig)
			require.NotNil(t, loader)

			ctx := t.Context()

			chain, err := loader.Load(ctx, tt.giveSelector)

			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
				assert.Nil(t, chain)
			} else {
				require.NoError(t, err)
				require.NotNil(t, chain)

				assert.Equal(t, tt.giveSelector, chain.ChainSelector())
				assert.Equal(t, "sui", chain.Family())
			}
		})
	}
}

// Test_newChainLoaders_stellarSignerLogging asserts that loading Stellar states
// which signer it uses, so an operator can tell KMS from the deployer key without
// running a deployment.
func Test_newChainLoaders_stellarSignerLogging(t *testing.T) {
	t.Parallel()

	var (
		kmsCfg = cfgenv.KMSEd25519Config{
			KeyID:     "test-ed25519-key-id",
			KeyRegion: "us-west-2",
		}
		deployerKeyCfg = cfgenv.StellarConfig{
			DeployerKey: "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
		}
	)

	tests := []struct {
		name          string
		onchainConfig cfgenv.OnchainConfig
		wantLevel     zapcore.Level
		wantMessage   string
	}{
		{
			name:          "KMS only",
			onchainConfig: cfgenv.OnchainConfig{KMSEd25519: kmsCfg},
			wantLevel:     zapcore.InfoLevel,
			wantMessage:   "Loading Stellar chains, signing with the Ed25519 KMS key",
		},
		{
			name:          "deployer key only",
			onchainConfig: cfgenv.OnchainConfig{Stellar: deployerKeyCfg},
			wantLevel:     zapcore.InfoLevel,
			wantMessage:   "Loading Stellar chains, signing with the Stellar deployer key",
		},
		{
			// The deployer key being silently overridden is the surprising case, so
			// it warns and says so explicitly.
			name:          "both configured warns that the deployer key is ignored",
			onchainConfig: cfgenv.OnchainConfig{KMSEd25519: kmsCfg, Stellar: deployerKeyCfg},
			wantLevel:     zapcore.WarnLevel,
			wantMessage:   "Loading Stellar chains, signing with the Ed25519 KMS key; the configured Stellar deployer key is ignored",
		},
		{
			name:          "neither configured",
			onchainConfig: cfgenv.OnchainConfig{},
			wantLevel:     zapcore.InfoLevel,
			wantMessage:   "Skipping Stellar chains, no private key or KMS config found in secrets",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			lggr, logs := logger.TestObserved(t, zapcore.InfoLevel)

			newChainLoaders(lggr, &cfgnet.Config{}, tt.onchainConfig)

			entries := logs.FilterMessage(tt.wantMessage).All()
			require.Len(t, entries, 1, "want exactly one %q entry, got %v", tt.wantMessage, logs.All())
			assert.Equal(t, tt.wantLevel, entries[0].Level)
		})
	}
}

func Test_stellarSigner(t *testing.T) {
	t.Parallel()

	var (
		kmsCfg = cfgenv.KMSEd25519Config{
			KeyID:     "test-ed25519-key-id",
			KeyRegion: "us-west-2",
		}
		deployerKeyCfg = cfgenv.StellarConfig{
			DeployerKey: "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
		}
	)

	tests := []struct {
		name          string
		onchainConfig cfgenv.OnchainConfig
		want          string
	}{
		{
			name:          "KMS only",
			onchainConfig: cfgenv.OnchainConfig{KMSEd25519: kmsCfg},
			want:          stellarSignerKMS,
		},
		{
			name:          "deployer key only",
			onchainConfig: cfgenv.OnchainConfig{Stellar: deployerKeyCfg},
			want:          stellarSignerDeployerKey,
		},
		{
			name:          "both configured - KMS wins",
			onchainConfig: cfgenv.OnchainConfig{KMSEd25519: kmsCfg, Stellar: deployerKeyCfg},
			want:          stellarSignerKMS,
		},
		{
			name: "partial KMS config falls back to the deployer key",
			onchainConfig: cfgenv.OnchainConfig{
				KMSEd25519: cfgenv.KMSEd25519Config{KeyID: kmsCfg.KeyID}, // no region
				Stellar:    deployerKeyCfg,
			},
			want: stellarSignerDeployerKey,
		},
		{
			name:          "neither configured",
			onchainConfig: cfgenv.OnchainConfig{},
			want:          "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, stellarSigner(tt.onchainConfig))
		})
	}
}

func Test_chainLoaderStellar_Load(t *testing.T) {
	t.Parallel()

	stellarSelector := chainsel.STELLAR_TESTNET.Selector

	networkCfg := cfgnet.NewConfig([]cfgnet.Network{
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: stellarSelector,
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "stellar_testnet_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            "https://soroban-testnet.stellar.org",
					WSURL:              "", // Not used for Stellar
				},
			},
			Metadata: cfgnet.StellarMetadata{
				NetworkPassphrase: "Test SDF Network ; September 2015",
				FriendbotURL:      "https://friendbot.stellar.org",
			},
		},
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: 999999, // Different chain for testing
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "other_chain_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            "https://other.rpc.com",
					WSURL:              "",
				},
			},
		},
	})

	onchainConfig := cfgenv.OnchainConfig{
		Stellar: cfgenv.StellarConfig{
			DeployerKey: "0x0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		},
	}

	tests := []struct {
		name              string
		giveSelector      uint64
		giveNetworkConfig *cfgnet.Config
		giveOnchainConfig cfgenv.OnchainConfig
		wantErr           string
	}{
		{
			name:              "successful load",
			giveSelector:      stellarSelector,
			giveNetworkConfig: networkCfg,
			giveOnchainConfig: onchainConfig,
		},
		{
			name:              "network not found",
			giveSelector:      88888888, // Non-existent chain selector
			giveNetworkConfig: networkCfg,
			giveOnchainConfig: onchainConfig,
			wantErr:           "not found in configuration",
		},
		{
			name:         "no RPCs configured",
			giveSelector: 777777,
			giveNetworkConfig: cfgnet.NewConfig([]cfgnet.Network{
				{
					Type:          cfgnet.NetworkTypeTestnet,
					ChainSelector: 777777,
					RPCs:          []cfgnet.RPC{},
				},
			}),
			giveOnchainConfig: onchainConfig,
			wantErr:           "no RPCs found for chain selector: 777777",
		},
		{
			name:         "missing RPC HTTP URL",
			giveSelector: 666666,
			giveNetworkConfig: cfgnet.NewConfig([]cfgnet.Network{
				{
					Type:          cfgnet.NetworkTypeTestnet,
					ChainSelector: 666666,
					RPCs: []cfgnet.RPC{
						{
							RPCName:            "stellar_rpc",
							PreferredURLScheme: "http",
							HTTPURL:            "", // Empty HTTP URL
							WSURL:              "",
						},
					},
					Metadata: cfgnet.StellarMetadata{
						NetworkPassphrase: "Test Network",
						FriendbotURL:      "https://friendbot.stellar.org",
					},
				},
			}),
			giveOnchainConfig: onchainConfig,
			wantErr:           "RPC http_url is required",
		},
		{
			name:         "missing metadata",
			giveSelector: 555555,
			giveNetworkConfig: cfgnet.NewConfig([]cfgnet.Network{
				{
					Type:          cfgnet.NetworkTypeTestnet,
					ChainSelector: 555555,
					RPCs: []cfgnet.RPC{
						{
							RPCName:            "stellar_rpc",
							PreferredURLScheme: "http",
							HTTPURL:            "https://soroban-testnet.stellar.org",
							WSURL:              "",
						},
					},
					// No Metadata field at all
				},
			}),
			giveOnchainConfig: onchainConfig,
			wantErr:           "decode metadata",
		},
		{
			name:         "missing network passphrase in metadata",
			giveSelector: 444444,
			giveNetworkConfig: cfgnet.NewConfig([]cfgnet.Network{
				{
					Type:          cfgnet.NetworkTypeTestnet,
					ChainSelector: 444444,
					RPCs: []cfgnet.RPC{
						{
							RPCName:            "stellar_rpc",
							PreferredURLScheme: "http",
							HTTPURL:            "https://soroban-testnet.stellar.org",
							WSURL:              "",
						},
					},
					Metadata: cfgnet.StellarMetadata{
						NetworkPassphrase: "", // Empty passphrase
						FriendbotURL:      "https://friendbot.stellar.org",
					},
				},
			}),
			giveOnchainConfig: onchainConfig,
			wantErr:           "network passphrase is required",
		},
		{
			name:         "missing friendbot URL in metadata - allowed since optional",
			giveSelector: 333333,
			giveNetworkConfig: cfgnet.NewConfig([]cfgnet.Network{
				{
					Type:          cfgnet.NetworkTypeTestnet,
					ChainSelector: 333333,
					RPCs: []cfgnet.RPC{
						{
							RPCName:            "stellar_rpc",
							PreferredURLScheme: "http",
							HTTPURL:            "https://soroban-testnet.stellar.org",
							WSURL:              "",
						},
					},
					Metadata: cfgnet.StellarMetadata{
						NetworkPassphrase: "Test SDF Network ; September 2015",
						FriendbotURL:      "", // Empty friendbot URL (optional)
					},
				},
			}),
			giveOnchainConfig: onchainConfig,
			wantErr:           "", // FriendbotURL is optional
		},
		// Note: Empty deployer key test is omitted because Stellar RPC provider
		// doesn't validate the deployer key at initialization time.
		// It would only fail when trying to use the key for actual operations.
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			loader := newChainLoaderStellar(tt.giveNetworkConfig, tt.giveOnchainConfig)
			require.NotNil(t, loader)

			ctx := t.Context()

			chain, err := loader.Load(ctx, tt.giveSelector)

			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
				assert.Nil(t, chain)
			} else {
				require.NoError(t, err)
				require.NotNil(t, chain)

				assert.Equal(t, tt.giveSelector, chain.ChainSelector())
				// Note: Family() returns empty string for test selectors not in chain-selectors
				// Once STELLAR_LOCALNET is fully supported, we can use it and assert the family
			}
		})
	}
}

func Test_ChainLoaderSolana_Load(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	// Test chain selector for Solana localnet
	var solanaSelector = chainsel.TEST_22222222222222222222222222222222222222222222.Selector

	// Create test network config
	networkCfg := cfgnet.NewConfig([]cfgnet.Network{
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: solanaSelector,
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "solana_localnet_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            "http://localhost:8899",
					WSURL:              "ws://localhost:8900",
				},
			},
		},
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: 123456, // Different chain for testing
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "other_chain_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            "http://other.rpc.com",
					WSURL:              "ws://other.ws.com",
				},
			},
		},
	})

	// Create test secrets with Solana wallet key and program path
	privKey, err := solana.NewRandomPrivateKey()
	require.NoError(t, err)
	programsPath := t.TempDir()

	onchainConfig := cfgenv.OnchainConfig{
		Solana: cfgenv.SolanaConfig{
			WalletKey:       privKey.String(), // Mock private key
			ProgramsDirPath: programsPath,     // Mock path
		},
	}

	tests := []struct {
		name              string
		giveSelector      uint64
		giveNetworkConfig *cfgnet.Config
		giveOnchainConfig cfgenv.OnchainConfig
		wantErr           string
	}{
		{
			name:              "successful load",
			giveSelector:      solanaSelector,
			giveNetworkConfig: networkCfg,
			giveOnchainConfig: onchainConfig,
		},
		{
			name:              "network not found",
			giveSelector:      99999999, // Non-existent chain selector
			giveNetworkConfig: networkCfg,
			giveOnchainConfig: onchainConfig,
			wantErr:           "not found in configuration",
		},
		{
			name:         "no RPCs configured",
			giveSelector: 888888,
			giveNetworkConfig: cfgnet.NewConfig([]cfgnet.Network{
				{
					Type:          cfgnet.NetworkTypeTestnet,
					ChainSelector: 888888,
					RPCs:          []cfgnet.RPC{}, // Empty RPCs slice
				},
			}),
			giveOnchainConfig: onchainConfig,
			wantErr:           "no RPCs found for chain selector: 888888",
		},
		{
			name:              "empty private key",
			giveSelector:      solanaSelector,
			giveNetworkConfig: networkCfg,
			giveOnchainConfig: cfgenv.OnchainConfig{
				Solana: cfgenv.SolanaConfig{
					WalletKey:       "",
					ProgramsDirPath: programsPath,
				},
			},
			wantErr: "failed to initialize Solana chain",
		},
		{
			name:              "invalid program path",
			giveSelector:      solanaSelector,
			giveNetworkConfig: networkCfg,
			giveOnchainConfig: cfgenv.OnchainConfig{
				Solana: cfgenv.SolanaConfig{
					WalletKey:       privKey.String(),
					ProgramsDirPath: "asaa",
				},
			},
			wantErr: "required file does not exist",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			loader := newChainLoaderSolana(tt.giveNetworkConfig, tt.giveOnchainConfig)
			require.NotNil(t, loader)

			chain, err := loader.Load(ctx, tt.giveSelector)

			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
				assert.Nil(t, chain)
			} else {
				require.NoError(t, err)
				require.NotNil(t, chain)

				assert.Equal(t, tt.giveSelector, chain.ChainSelector())
				assert.Equal(t, "solana", chain.Family())

				// The deployer keypair is written outside the programs directory, readable only
				// by its owner.
				solChain, ok := chain.(fsolana.Chain)
				require.True(t, ok)
				keypairDir := filepath.Dir(solChain.KeypairPath)
				t.Cleanup(func() { _ = os.RemoveAll(keypairDir) })
				assert.NotEqual(t, programsPath, keypairDir)
				assert.NoFileExists(t, filepath.Join(programsPath, "authority-keypair.json"))
				dirInfo, err := os.Stat(keypairDir)
				require.NoError(t, err)
				assert.Equal(t, os.FileMode(0o700), dirInfo.Mode().Perm())
				keyInfo, err := os.Stat(solChain.KeypairPath)
				require.NoError(t, err)
				assert.Equal(t, os.FileMode(0o600), keyInfo.Mode().Perm())
			}
		})
	}
}

func Test_ChainLoaderEVM_Load(t *testing.T) {
	t.Parallel()

	// Test chain selector for Ethereum Sepolia testnet
	var (
		ctx                 = t.Context()
		fakeSrv             = newFakeRPCServer(t)
		evmSelector         = chainsel.ETHEREUM_TESTNET_SEPOLIA.Selector
		zksyncChainSelector = chainsel.ETHEREUM_TESTNET_SEPOLIA_ZKSYNC_1.Selector
	)

	// Create test network config
	networkCfg := cfgnet.NewConfig([]cfgnet.Network{
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: evmSelector,
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "sepolia_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            fakeSrv.URL + "/evm",
				},
			},
		},
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: zksyncChainSelector,
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "zksync_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            fakeSrv.URL + "/evm",
				},
			},
		},
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: 999999, // Different chain for testing
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "other_chain_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            "https://other.rpc.com",
					WSURL:              "wss://other.ws.com",
				},
			},
		},
	})

	// Setup the private key
	privKey, err := crypto.GenerateKey()
	require.NoError(t, err)
	privKeyHex := hex.EncodeToString(crypto.FromECDSA(privKey))

	// Create test secrets with EVM wallet key
	onchainConfig := cfgenv.OnchainConfig{
		EVM: cfgenv.EVMConfig{
			DeployerKey: privKeyHex,
		},
	}

	tests := []struct {
		name              string
		giveSelector      uint64
		giveConfig        *cfgnet.Config
		giveOnchainConfig cfgenv.OnchainConfig
		wantErr           string
	}{
		{
			name:              "successful load: evm",
			giveSelector:      evmSelector,
			giveConfig:        networkCfg,
			giveOnchainConfig: onchainConfig,
		},
		{
			name:              "successful load: zksync",
			giveSelector:      zksyncChainSelector,
			giveConfig:        networkCfg,
			giveOnchainConfig: onchainConfig,
		},
		{
			name:              "network not found",
			giveSelector:      88888888, // Non-existent chain selector
			giveConfig:        networkCfg,
			giveOnchainConfig: onchainConfig,
			wantErr:           "not found in configuration",
		},
		{
			name:         "no RPCs configured",
			giveSelector: 777777,
			giveConfig: cfgnet.NewConfig([]cfgnet.Network{
				{
					Type:          cfgnet.NetworkTypeTestnet,
					ChainSelector: 777777,
					RPCs:          []cfgnet.RPC{}, // Empty RPCs slice
				},
			}),
			giveOnchainConfig: onchainConfig,
			wantErr:           "no RPCs found for chain selector: 777777",
		},
		{
			name:         "fail to initialize evm chain",
			giveSelector: evmSelector,
			giveConfig:   networkCfg,
			giveOnchainConfig: cfgenv.OnchainConfig{
				EVM: cfgenv.EVMConfig{
					DeployerKey: privKeyHex,
					Seth: &cfgenv.SethConfig{
						GethWrapperDirs: []string{"some/valid/gethwrapper"},
						ConfigFilePath:  "/invalid", // Must be empty or a valid path
					},
				},
			},
			wantErr: fmt.Sprintf("failed to initialize chain %d", evmSelector),
		},
		{
			name:         "fail to initialize zksync chain",
			giveSelector: zksyncChainSelector,
			giveConfig:   networkCfg,
			giveOnchainConfig: cfgenv.OnchainConfig{
				EVM: cfgenv.EVMConfig{
					DeployerKey: privKeyHex,
					Seth: &cfgenv.SethConfig{
						GethWrapperDirs: []string{"some/valid/gethwrapper"},
						ConfigFilePath:  "/invalid", // Must be empty or a valid path
					},
				},
			},
			wantErr: fmt.Sprintf("failed to initialize chain %d", zksyncChainSelector),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Create the chain loader
			loader := newChainLoaderEVM(tt.giveConfig, tt.giveOnchainConfig, logger.Test(t))
			require.NotNil(t, loader)

			// Test the Load method
			chain, err := loader.Load(ctx, tt.giveSelector)

			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
				assert.Nil(t, chain)
			} else {
				require.NoError(t, err)
				require.NotNil(t, chain)

				// Verify that the chain has the correct selector
				assert.Equal(t, tt.giveSelector, chain.ChainSelector())

				// Verify that the chain family is EVM
				assert.Equal(t, "evm", chain.Family())
			}
		})
	}
}

func Test_ChainLoaderTron_Load(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	var tronSelector = chainsel.TRON_TESTNET_NILE.Selector

	networks := cfgnet.NewConfig([]cfgnet.Network{
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: tronSelector,
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "tron_testnet_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            "https://nile.trongrid.io",
				},
			},
		},
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: 999999, // Different chain for testing
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "other_chain_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            "https://other.rpc.com",
					WSURL:              "",
				},
			},
		},
	})

	onchainConfig := cfgenv.OnchainConfig{
		Tron: cfgenv.TronConfig{
			DeployerKey: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", // Mock private key
		},
	}

	tests := []struct {
		name              string
		giveSelector      uint64
		giveNetworkConfig *cfgnet.Config
		giveOnchainConfig cfgenv.OnchainConfig
		wantErr           string
	}{
		{
			name:              "successful load",
			giveSelector:      tronSelector,
			giveNetworkConfig: networks,
			giveOnchainConfig: onchainConfig,
		},
		{
			name:              "network not found",
			giveSelector:      88888888, // Non-existent chain selector
			giveNetworkConfig: networks,
			giveOnchainConfig: onchainConfig,
			wantErr:           "not found in configuration",
		},
		{
			name:         "no RPCs configured",
			giveSelector: 777777,
			giveNetworkConfig: cfgnet.NewConfig([]cfgnet.Network{
				{
					Type:          cfgnet.NetworkTypeTestnet,
					ChainSelector: 777777,
					RPCs:          []cfgnet.RPC{}, // Empty RPCs slice
				},
			}),
			giveOnchainConfig: onchainConfig,
			wantErr:           "no RPCs found for chain selector: 777777",
		},
		{
			name:              "empty private key",
			giveSelector:      tronSelector,
			giveNetworkConfig: networks,
			giveOnchainConfig: cfgenv.OnchainConfig{
				Tron: cfgenv.TronConfig{
					DeployerKey: "", // Empty key
				},
			},
			wantErr: "failed to create TRON account generator: failed to parse private key: invalid length, need 256 bits",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			loader := newChainLoaderTron(tt.giveNetworkConfig, tt.giveOnchainConfig)
			require.NotNil(t, loader)

			chain, err := loader.Load(ctx, tt.giveSelector)

			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
				assert.Nil(t, chain)
			} else {
				require.NoError(t, err)
				require.NotNil(t, chain)

				assert.Equal(t, tt.giveSelector, chain.ChainSelector())
				assert.Equal(t, "tron", chain.Family())
			}
		})
	}
}

func Test_chainLoaderCanton_Load(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	cantonSelector := chainsel.CANTON_LOCALNET.Selector

	validCantonMetadata := cfgnet.CantonMetadata{
		Participants: []cfgnet.CantonParticipantMetadata{
			{
				JSONLedgerAPIURL: "https://localhost:8080",
				GRPCLedgerAPIURL: "localhost:8081",
				ValidatorAPIURL:  "https://localhost:8082",
				UserID:           "user-1",
				PartyID:          "party-1",
			},
		},
	}

	networkCfg := cfgnet.NewConfig([]cfgnet.Network{
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: cantonSelector,
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "canton_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            "https://localhost:4000",
					WSURL:              "",
				},
			},
			Metadata: validCantonMetadata,
		},
		{
			Type:          cfgnet.NetworkTypeTestnet,
			ChainSelector: 999999,
			RPCs: []cfgnet.RPC{
				{
					RPCName:            "other_rpc",
					PreferredURLScheme: "http",
					HTTPURL:            "https://other.rpc.com",
					WSURL:              "",
				},
			},
		},
	})

	tests := []struct {
		name              string
		giveSelector      uint64
		giveNetworkConfig *cfgnet.Config
		giveOnchainConfig cfgenv.OnchainConfig
		wantErr           string
	}{
		{
			name:              "successful load with JWT set",
			giveSelector:      cantonSelector,
			giveNetworkConfig: networkCfg,
			giveOnchainConfig: cfgenv.OnchainConfig{
				Canton: cfgenv.CantonConfig{JWTToken: "test-jwt-token"}, //nolint:gosec // G101: fixed test fixture value, not a real credential
			},
		},
		{
			name:              "empty JWT token returns error",
			giveSelector:      cantonSelector,
			giveNetworkConfig: networkCfg,
			giveOnchainConfig: cfgenv.OnchainConfig{
				Canton: cfgenv.CantonConfig{JWTToken: ""},
			},
			wantErr: "JWT token is required",
		},
		{
			name:              "network not found",
			giveSelector:      88888888,
			giveNetworkConfig: networkCfg,
			giveOnchainConfig: cfgenv.OnchainConfig{Canton: cfgenv.CantonConfig{JWTToken: "token"}},
			wantErr:           "not found in configuration",
		},
		{
			name:         "no RPCs configured",
			giveSelector: 777777,
			giveNetworkConfig: cfgnet.NewConfig([]cfgnet.Network{
				{
					Type:          cfgnet.NetworkTypeTestnet,
					ChainSelector: 777777,
					RPCs:          []cfgnet.RPC{},
					Metadata:      validCantonMetadata,
				},
			}),
			giveOnchainConfig: cfgenv.OnchainConfig{Canton: cfgenv.CantonConfig{JWTToken: "token"}},
			wantErr:           "no RPCs found for chain selector: 777777",
		},
		{
			name:         "missing metadata",
			giveSelector: 555555,
			giveNetworkConfig: cfgnet.NewConfig([]cfgnet.Network{
				{
					Type:          cfgnet.NetworkTypeTestnet,
					ChainSelector: 555555,
					RPCs: []cfgnet.RPC{
						{
							RPCName:            "canton_rpc",
							PreferredURLScheme: "http",
							HTTPURL:            "https://localhost:4000",
							WSURL:              "",
						},
					},
					Metadata: nil,
				},
			}),
			giveOnchainConfig: cfgenv.OnchainConfig{Canton: cfgenv.CantonConfig{JWTToken: "token"}},
			wantErr:           "decode metadata",
		},
		{
			name:         "wrong metadata type decodes to empty participants",
			giveSelector: 444444,
			giveNetworkConfig: cfgnet.NewConfig([]cfgnet.Network{
				{
					Type:          cfgnet.NetworkTypeTestnet,
					ChainSelector: 444444,
					RPCs: []cfgnet.RPC{
						{
							RPCName:            "canton_rpc",
							PreferredURLScheme: "http",
							HTTPURL:            "https://localhost:4000",
							WSURL:              "",
						},
					},
					Metadata: cfgnet.StellarMetadata{
						NetworkPassphrase: "test",
						FriendbotURL:      "https://friendbot.example.com",
					},
				},
			}),
			giveOnchainConfig: cfgenv.OnchainConfig{Canton: cfgenv.CantonConfig{JWTToken: "token"}},
			wantErr:           "no participants found in metadata",
		},
		{
			name:         "empty participants in metadata",
			giveSelector: 333333,
			giveNetworkConfig: cfgnet.NewConfig([]cfgnet.Network{
				{
					Type:          cfgnet.NetworkTypeTestnet,
					ChainSelector: 333333,
					RPCs: []cfgnet.RPC{
						{
							RPCName:            "canton_rpc",
							PreferredURLScheme: "http",
							HTTPURL:            "https://localhost:4000",
							WSURL:              "",
						},
					},
					Metadata: cfgnet.CantonMetadata{
						Participants: []cfgnet.CantonParticipantMetadata{},
					},
				},
			}),
			giveOnchainConfig: cfgenv.OnchainConfig{Canton: cfgenv.CantonConfig{JWTToken: "token"}},
			wantErr:           "no participants found in metadata",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			loader := newChainLoaderCanton(tt.giveNetworkConfig, tt.giveOnchainConfig)
			require.NotNil(t, loader)

			chain, err := loader.Load(ctx, tt.giveSelector)

			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
				assert.Nil(t, chain)
			} else {
				require.NoError(t, err)
				require.NotNil(t, chain)
				assert.Equal(t, tt.giveSelector, chain.ChainSelector())
				assert.Equal(t, chainsel.FamilyCanton, chain.Family())
			}
		})
	}
}

func Test_cantonAuthConfigured(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		config cfgenv.CantonConfig
		want   bool
	}{
		{
			name:   "static jwt",
			config: cfgenv.CantonConfig{JWTToken: "token"},
			want:   true,
		},
		{
			name:   "client credentials complete",
			config: cfgenv.CantonConfig{AuthStrategy: cfgenv.CantonAuthStrategyClientCredentials, AuthURL: "https://auth.example.com", ClientID: "id", ClientSecret: "secret"},
			want:   true,
		},
		{
			name:   "client credentials inferred without strategy",
			config: cfgenv.CantonConfig{AuthURL: "https://auth.example.com", ClientID: "id", ClientSecret: "secret"},
			want:   true,
		},
		{
			name:   "client credentials missing secret",
			config: cfgenv.CantonConfig{AuthStrategy: cfgenv.CantonAuthStrategyClientCredentials, AuthURL: "https://auth.example.com", ClientID: "id"},
			want:   false,
		},
		{
			name:   "authorization code complete",
			config: cfgenv.CantonConfig{AuthStrategy: cfgenv.CantonAuthStrategyAuthorizationCode, AuthURL: "https://auth.example.com", ClientID: "id"},
			want:   true,
		},
		{
			name:   "authorization code missing client id",
			config: cfgenv.CantonConfig{AuthStrategy: cfgenv.CantonAuthStrategyAuthorizationCode, AuthURL: "https://auth.example.com"},
			want:   false,
		},
		{
			name:   "empty config",
			config: cfgenv.CantonConfig{},
			want:   false,
		},
		{
			name:   "unknown strategy with jwt",
			config: cfgenv.CantonConfig{AuthStrategy: "typo", JWTToken: "token"},
			want:   false,
		},
		{
			name:   "explicit static strategy",
			config: cfgenv.CantonConfig{AuthStrategy: cfgenv.CantonAuthStrategyStatic, JWTToken: "token"},
			want:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, cantonAuthConfigured(tt.config))
		})
	}
}

func Test_chainLoaderCanton_cantonAuthProvider(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	loader := newChainLoaderCanton(nil, cfgenv.OnchainConfig{
		Canton: cfgenv.CantonConfig{JWTToken: "static-token"},
	})

	provider, err := loader.cantonAuthProvider(ctx, chainsel.CANTON_LOCALNET.Selector, true)
	require.NoError(t, err)
	require.NotNil(t, provider)

	token, err := provider.TokenSource().Token()
	require.NoError(t, err)
	require.Equal(t, "static-token", token.AccessToken)

	loaderMissingJWT := newChainLoaderCanton(nil, cfgenv.OnchainConfig{
		Canton: cfgenv.CantonConfig{AuthStrategy: cfgenv.CantonAuthStrategyStatic},
	})
	_, err = loaderMissingJWT.cantonAuthProvider(ctx, chainsel.CANTON_LOCALNET.Selector, false)
	require.Error(t, err)
	require.ErrorContains(t, err, "JWT token is required")

	loaderUnknownStrategy := newChainLoaderCanton(nil, cfgenv.OnchainConfig{
		Canton: cfgenv.CantonConfig{AuthStrategy: "typo", JWTToken: "static-token"},
	})
	_, err = loaderUnknownStrategy.cantonAuthProvider(ctx, chainsel.CANTON_LOCALNET.Selector, false)
	require.Error(t, err)
	require.ErrorContains(t, err, "unknown auth strategy")
}

// newFakeRPCServer returns a fake RPC server which always answers with a valid `eth_blockNumber“
// response for evm and a valid config for ton.
//
// When the test is done, the server is closed automatically.
func newFakeRPCServer(t *testing.T) *httptest.Server {
	t.Helper()

	evmResponse := `{"jsonrpc":"2.0","id":1,"result":"0x1"}`
	tonResponse := `{"liteservers":[{"ip":822907680,"port":27842,"provided":"Swiss","id":{"@type":"pub.ed25519","key":"sU7QavX2F964iI9oToP9gffQpCQIoOLppeqL/pdPvpM="}},{"ip":-1468571697,"port":27787,"provided":"Swiss","id":{"@type":"pub.ed25519","key":"Y/QVf6G5VDiKTZOKitbFVm067WsuocTN8Vg036A4zGk="}},{"ip":-1468575011,"port":51088,"provided":"Swiss","id":{"@type":"pub.ed25519","key":"Sy5ghr3EahQd/1rDayzZXt5+inlfF+7kLfkZDJcU/ek="}},{"ip":1844203589,"port":49913,"provided":"Neo","id":{"@type":"pub.ed25519","key":"AxFZRHVD1qIO9Fyva52P4vC3tRvk8ac1KKOG0c6IVio="}},{"ip":1844203537,"port":4330,"provided":"Neo","id":{"@type":"pub.ed25519","key":"IraRAKcsECFUwFRKXF23YeXAxrDMVWobbw8Hpb2m7Aw="}},{"ip":1047529523,"port":36005,"provided":"Neo","id":{"@type":"pub.ed25519","key":"39EIFy/IaCjgJSu1WvHJjD/mNbGI0c+bM/hrkCjzfrw="}},{"ip":1097633201,"port":17439,"id":{"@type":"pub.ed25519","key":"0MIADpLH4VQn+INHfm0FxGiuZZAA8JfTujRqQugkkA8="}},{"ip":1091956407,"port":16351,"id":{"@type":"pub.ed25519","key":"Mf/JGvcWAvcrN3oheze8RF/ps6p7oL6ifrIzFmGQFQ8="}}],"dht":{"a":3,"k":3,"static_nodes":{"nodes":[{"@type":"dht.node","id":{"@type":"pub.ed25519","key":"MKaJGWvZ8AOX/VWV2rJglcEJh07MKjgZiy5Mel6L2Xk="},"addr_list":{"@type":"adnl.addressList","addrs":[{"@type":"adnl.address.udp","ip":1053990413,"port":7694}],"version":0,"reinit_date":0,"priority":0,"expire_at":0},"version":-1,"signature":"GJiGFKV5sfOJuKNj13Bo7TfEk8A7NMyAruzj1nwWvfSlGSmnYUhUa9LmyHU7XyrlKcLmYC+MU0h5SctUkctsCA=="},{"@type":"dht.node","id":{"@type":"pub.ed25519","key":"+htkM588jJXXidOs64fuGj/jiZiCY/AG3EljcugfOs0="},"addr_list":{"@type":"adnl.addressList","addrs":[{"@type":"adnl.address.udp","ip":-2087062611,"port":17750}],"version":0,"reinit_date":0,"priority":0,"expire_at":0},"version":-1,"signature":"K9zywmobUDVsYlXdJwTg1b9xtbSNueX6cizpI26xD71ntQbAURyd6TLXUzEezdYZYSzTvK0NJoL2VojqBgFBAw=="},{"@type":"dht.node","id":{"@type":"pub.ed25519","key":"LFnKVKTO+GYsOBrTH2xaVAGsOGEgSNGo0TRdDZmBeL4="},"addr_list":{"@type":"adnl.addressList","addrs":[{"@type":"adnl.address.udp","ip":-1874058059,"port":21533}],"version":0,"reinit_date":0,"priority":0,"expire_at":0},"version":-1,"signature":"UqP2Mvgtu4f/70NdsFekQ3jarIpcBQDamGn2jYhocw4yWTfHaxnP6m4FMh+qSe07q7e0DbkBjwKnGxu+YfIBCQ=="},{"@type":"dht.node","id":{"@type":"pub.ed25519","key":"pdeuI0a/RhBqgkQxn+6+J2EMdcpTi0WhhaR8Q3/+u+4="},"addr_list":{"@type":"adnl.addressList","addrs":[{"@type":"adnl.address.udp","ip":-2087065405,"port":13654}],"version":0,"reinit_date":0,"priority":0,"expire_at":0},"version":-1,"signature":"Ph5LdoX9NyBFDqF5YLS2jNdb/omco3pgmCt0iI99tS95Mcic+WFUsH9nt0zyzy1dd8D75vR952go2HMHpKYaBA=="},{"@type":"dht.node","id":{"@type":"pub.ed25519","key":"GIpxz5qHuKu/kNZl7Zc/w8LbxYamzCBKpbT9+FAnIJU="},"addr_list":{"@type":"adnl.addressList","addrs":[{"@type":"adnl.address.udp","ip":1495755553,"port":2810}],"version":0,"reinit_date":0,"priority":0,"expire_at":0},"version":-1,"signature":"RvSTi5eaZ7wH1ap0EfffnT66CccrJA2JZtwb8tYOlxhaxtlRqwPOr0Om1pWBmbItwwAGScCxoYZFtdGbEImbDw=="}],"@type":"dht.nodes"},"@type":"dht.config.global"},"@type":"config.global","validator":{"zero_state":{"file_hash":"Z+IKwYS54DmmJmesw/nAD5DzWadnOCMzee+kdgSYDOg=","seqno":0,"root_hash":"gj+B8wb/AmlPk1z1AhVI484rhrUpgSr2oSFIh56VoSg=","workchain":-1,"shard":-9223372036854775808},"@type":"validator.config.global","init_block":{"workchain":-1,"shard":-9223372036854775808,"seqno":17908219,"root_hash":"y6qWqhCnLgzWHjUFmXysaiOljuK5xVoCRMLzUwGInVM=","file_hash":"Y/GziXxwuYte0AM4WT7tTWsCx+6rcfLpGmRaEQwhUKI="},"hardforks":[{"file_hash":"jF3RTD+OyOoP+OI9oIjdV6M8EaOh9E+8+c3m5JkPYdg=","seqno":5141579,"root_hash":"6JSqIYIkW7y8IorxfbQBoXiuY3kXjcoYgQOxTJpjXXA=","workchain":-1,"shard":-9223372036854775808},{"file_hash":"WrNoMrn5UIVPDV/ug/VPjYatvde8TPvz5v1VYHCLPh8=","seqno":5172980,"root_hash":"054VCNNtUEwYGoRe1zjH+9b1q21/MeM+3fOo76Vcjes=","workchain":-1,"shard":-9223372036854775808},{"file_hash":"xRaxgUwgTXYFb16YnR+Q+VVsczLl6jmYwvzhQ/ncrh4=","seqno":5176527,"root_hash":"SoPLqMe9Dz26YJPOGDOHApTSe5i0kXFtRmRh/zPMGuI=","workchain":-1,"shard":-9223372036854775808}]}}}`

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.URL.Path == "/ton" {
			_, _ = w.Write([]byte(tonResponse))
		} else {
			_, _ = w.Write([]byte(evmResponse))
		}
	})

	srv := httptest.NewServer(handler)

	t.Cleanup(func() {
		srv.Close()
	})

	return srv
}

// Test_chainLoaderEVM_evmMetadataFromNetwork_zkSync verifies that a per-chain
// EVMMetadata.IsZkSync override in the network config takes precedence over the
// hardcoded isZkSyncVM allowlist, and that the loader falls back to the allowlist
// when no override is present.
func Test_chainLoaderEVM_evmMetadataFromNetwork_zkSync(t *testing.T) {
	t.Parallel()

	zkSel := chainsel.ETHEREUM_TESTNET_SEPOLIA_ZKSYNC_1.Selector // hardcoded zkSync
	evmSel := chainsel.ETHEREUM_TESTNET_SEPOLIA.Selector         // hardcoded non-zkSync

	tests := []struct {
		name     string
		selector uint64
		metadata any
		want     bool
	}{
		{
			name:     "no metadata: zkSync selector falls back to hardcoded true",
			selector: zkSel,
			metadata: nil,
			want:     true,
		},
		{
			name:     "no metadata: non-zkSync selector is set to false",
			selector: evmSel,
			metadata: nil,
			want:     false,
		},
		{
			name:     "override is_zksync=false on hardcoded zkSync selector wins",
			selector: zkSel,
			metadata: map[string]any{"is_zksync": false},
			want:     false,
		},
		{
			name:     "override is_zksync=true on non-zkSync selector wins",
			selector: evmSel,
			metadata: map[string]any{"is_zksync": true},
			want:     true,
		},
		{
			name:     "metadata present without is_zksync falls back to hardcoded",
			selector: zkSel,
			metadata: map[string]any{"anvil_config": map[string]any{"image": "x", "port": 1}},
			want:     true,
		},
		{
			name:     "malformed metadata warns and falls back to hardcoded",
			selector: zkSel,
			metadata: map[string]any{"is_zksync": "not-a-bool"},
			want:     true,
		},
	}

	l := &chainLoaderEVM{lggr: logger.Test(t)}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			network := cfgnet.Network{ChainSelector: tt.selector, Metadata: tt.metadata}
			settings := l.evmMetadataFromNetwork(network, tt.selector)
			assert.Equal(t, tt.want, settings.isZkSyncVM)
		})
	}
}

func Test_chainLoaderEVM_evmMetadataFromNetwork_gasConfig(t *testing.T) {
	t.Parallel()

	selector := chainsel.ETHEREUM_TESTNET_SEPOLIA.Selector

	tests := []struct {
		name      string
		network   cfgnet.Network
		assertCfg func(t *testing.T, cfg *gas.Config)
	}{
		{
			name: "empty network",
			network: cfgnet.Network{
				ChainSelector: selector,
			},
			assertCfg: func(t *testing.T, cfg *gas.Config) {
				t.Helper()
				require.Nil(t, cfg)
			},
		},
		{
			name: "parses gas_config metadata",
			network: cfgnet.Network{
				ChainSelector: selector,
				Metadata: map[string]any{
					"gas_config": map[string]any{
						"default_gas_limit":     int64(7_500_000),
						"default_gas_price_wei": int64(210_000_000_000),
						"max_tx_gas_limit":      int64(16_777_216),
					},
				},
			},
			assertCfg: func(t *testing.T, cfg *gas.Config) {
				t.Helper()
				require.NotNil(t, cfg)
				require.Equal(t, uint64(7_500_000), cfg.DefaultGasLimit)
				require.Equal(t, uint64(210_000_000_000), cfg.DefaultGasPriceWei)
				require.Equal(t, uint64(16_777_216), cfg.MaxTxGasLimit)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			l := &chainLoaderEVM{lggr: logger.Test(t)}
			settings := l.evmMetadataFromNetwork(tt.network, tt.network.ChainSelector)
			tt.assertCfg(t, settings.gasConfig)
		})
	}
}

func Test_chainLoaderEVM_evmMetadataFromNetwork_rpcTimeout(t *testing.T) {
	t.Parallel()

	selector := chainsel.ETHEREUM_TESTNET_SEPOLIA_ZKSYNC_1.Selector

	tests := []struct {
		name     string
		metadata any
		want     time.Duration
	}{
		{
			name:     "no metadata uses the default",
			metadata: nil,
			want:     evmDefaultRPCTimeout,
		},
		{
			name:     "metadata without rpc_timeout uses the default",
			metadata: map[string]any{"is_zksync": true},
			want:     evmDefaultRPCTimeout,
		},
		{
			name:     "duration string overrides the default",
			metadata: map[string]any{"rpc_timeout": "30s"},
			want:     30 * time.Second,
		},
		{
			name:     "compound duration string is parsed",
			metadata: map[string]any{"rpc_timeout": "1m30s"},
			want:     90 * time.Second,
		},
		{
			name:     "bare number is read as nanoseconds and ignored",
			metadata: map[string]any{"rpc_timeout": 30},
			want:     evmDefaultRPCTimeout,
		},
		{
			name:     "value below the minimum is ignored",
			metadata: map[string]any{"rpc_timeout": "500ms"},
			want:     evmDefaultRPCTimeout,
		},
		{
			name:     "invalid duration string falls back to the default",
			metadata: map[string]any{"rpc_timeout": "soon"},
			want:     evmDefaultRPCTimeout,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			l := &chainLoaderEVM{lggr: logger.Test(t)}
			network := cfgnet.Network{ChainSelector: selector, Metadata: tt.metadata}
			settings := l.evmMetadataFromNetwork(network, selector)
			assert.Equal(t, tt.want, settings.rpcTimeout)
		})
	}
}
