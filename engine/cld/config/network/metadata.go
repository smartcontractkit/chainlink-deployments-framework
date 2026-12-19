package network

import (
	"errors"
	"fmt"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/smartcontractkit/chainlink-deployments-framework/chain/balance"
	"github.com/smartcontractkit/chainlink-deployments-framework/chain/evm/gas"
)

// EVMMetadata is a struct that holds metadata specific to EVM networks.
type EVMMetadata struct {
	AnvilConfig *AnvilConfig `yaml:"anvil_config,omitempty"`
	// IsZkSync overrides the default VM classification for this chain. When set, it
	// takes precedence over the hardcoded isZkSyncVM allowlist in the EVM chain loader.
	// Set false to force the standard EVM deploy path on zkStack chains
	IsZkSync     *bool           `yaml:"is_zksync,omitempty"`
	GasConfig    *gas.Config     `yaml:"gas_config,omitempty"`
	BalanceCheck *balance.Params `yaml:"balance_check,omitempty"`
	// RPCTimeout overrides how long the EVM chain loader waits for each RPC request
	// before it cancels the request and retries. Give it as a duration string, such as "30s".
	// When unset, the loader's default (5s) applies. Raise it for chains where some calls are slow.
	RPCTimeout *time.Duration `yaml:"rpc_timeout,omitempty"`
}

// StellarMetadata holds metadata specific to Stellar networks.
// The main RPC URL comes from network.RPCs (like other chains); only passphrase and Friendbot (faucet) URL live here.
type StellarMetadata struct {
	NetworkPassphrase string `yaml:"network_passphrase"`
	FriendbotURL      string `yaml:"friendbot_url"`
}

// CantonParticipantMetadata holds the configuration for a single Canton participant.
type CantonParticipantMetadata struct {
	// (HTTP) The URL to access the participant's JSON Ledger API
	JSONLedgerAPIURL string `yaml:"json_ledger_api_url"`
	// (gRPC) The URL to access the participant's gRPC Ledger API
	GRPCLedgerAPIURL string `yaml:"grpc_ledger_api_url"`
	// (gRPC) The URL to access the participant's Admin API (optional)
	AdminAPIURL string `yaml:"admin_api_url,omitempty"`
	// (HTTP) The URL to access the participant's Validator API
	ValidatorAPIURL string `yaml:"validator_api_url"`
	// The UserID of the user that should be used for accessing the participant's API endpoints
	UserID string `yaml:"user_id"`
	// The PartyID of the party that should be used for accessing the participant's API endpoints
	PartyID string `yaml:"party_id"`
	// ReadAsPartyIDs lists parties this user may read as (CanReadAs). When set, Canton CCIP
	// factory deploy sequences use proposal-driven mode (MCMSEnabled) instead of direct ledger submit.
	ReadAsPartyIDs []string `yaml:"read_as_party_ids,omitempty"`
}

// CantonMetadata holds metadata specific to Canton networks.
// It contains the list of participants to connect to.
type CantonMetadata struct {
	// InsecureTransport uses plaintext gRPC (local docker compose). When false, static JWT auth uses TLS.
	InsecureTransport bool                        `yaml:"insecure_transport,omitempty"`
	Participants      []CantonParticipantMetadata `yaml:"participants"`
}

// AnvilConfig holds the configuration for starting an Anvil node.
type AnvilConfig struct {
	Image           string   `yaml:"image"`
	Port            uint64   `yaml:"port"`
	ArchiveHTTPURL  string   `yaml:"archive_http_url"`
	ArchiveHTTPURLs []string `yaml:"archive_http_urls"`
	ExtraArgs       []string `yaml:"extra_args,omitempty"`
}

// Validate checks if the AnvilConfig has all required fields set.
func (a AnvilConfig) Validate() error {
	if a.Image == "" {
		return errors.New("image is not defined")
	}
	if a.Port == 0 {
		return errors.New("port is not defined")
	}

	return nil
}

// DecodeMetadata converts the metadata field from an any interface to a user-specified type using yaml marshaling.
// Use your own custom types or one of the predefined common types.
// Example usage:
//
//	type CustomMetadata struct {
//		CustomField  string `yaml:"custom_field"`
//		AnotherField int    `yaml:"another_field"`
//	}
//
//	customMetadata, err := DecodeMetadata[CustomMetadata](metadata)
//	if err != nil {
//	  // handle error
//	}
func DecodeMetadata[T any](metadata any) (T, error) {
	var target T
	if metadata == nil {
		return target, errors.New("metadata is nil")
	}

	// Marshal the metadata back to YAML bytes
	yamlBytes, err := yaml.Marshal(metadata)
	if err != nil {
		return target, fmt.Errorf("failed to marshal metadata to YAML: %w", err)
	}

	// Unmarshal into the target type
	if err := yaml.Unmarshal(yamlBytes, &target); err != nil {
		return target, fmt.Errorf("failed to unmarshal metadata to target type: %w", err)
	}

	return target, nil
}
