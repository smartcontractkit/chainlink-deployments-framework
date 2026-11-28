package evm_test

import (
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	gethcommon "github.com/ethereum/go-ethereum/common"
	chainsel "github.com/smartcontractkit/chain-selectors"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	cldfchain "github.com/smartcontractkit/chainlink-deployments-framework/chain"
	"github.com/smartcontractkit/chainlink-deployments-framework/chain/evm"
	"github.com/smartcontractkit/chainlink-deployments-framework/chain/solana"
)

func TestBalanceChecker_Family(t *testing.T) {
	t.Parallel()
	got := evm.BalanceChecker{}.Family()
	require.Equal(t, chainsel.FamilyEVM, got)
}

func TestBalanceChecker_Decimals(t *testing.T) {
	t.Parallel()
	got := evm.BalanceChecker{}.Decimals(evm.Chain{Selector: balanceTestSelector})
	require.Equal(t, uint8(18), got)
}

func TestBalanceChecker_Address(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		chain   cldfchain.BlockChain
		want    string
		wantErr string
	}{
		{
			name:  "chain by value",
			chain: newBalanceTestChain(nil),
			want:  balanceTestAddr.Hex(),
		},
		{
			name:  "chain by pointer",
			chain: &evm.Chain{Selector: balanceTestSelector, DeployerKey: &bind.TransactOpts{From: balanceTestAddr}},
			want:  balanceTestAddr.Hex(),
		},
		{
			name:    "no deployer key",
			chain:   evm.Chain{Selector: balanceTestSelector},
			wantErr: "no deployer key configured for chain",
		},
		{
			name:    "nil chain pointer",
			chain:   (*evm.Chain)(nil),
			wantErr: "unexpected nil",
		},
		{
			name:    "not an EVM chain",
			chain:   solana.Chain{Selector: chainsel.SOLANA_DEVNET.Selector},
			wantErr: "unexpected type solana.Chain; want evm.Chain",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := evm.BalanceChecker{}.Address(tt.chain)

			if tt.wantErr == "" {
				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			} else {
				require.ErrorContains(t, err, tt.wantErr)
				require.Empty(t, got)
			}
		})
	}
}

func TestBalanceChecker_Balance(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		chain   func(t *testing.T) cldfchain.BlockChain
		want    *big.Int
		wantErr string
	}{
		{
			name: "returns the deployer balance",
			chain: func(t *testing.T) cldfchain.BlockChain {
				t.Helper()

				client := evm.NewMockOnchainClient(t)
				client.EXPECT().
					BalanceAt(mock.Anything, balanceTestAddr, (*big.Int)(nil)).
					Return(big.NewInt(42), nil)

				return newBalanceTestChain(client)
			},
			want: big.NewInt(42),
		},
		{
			name: "client error",
			chain: func(t *testing.T) cldfchain.BlockChain {
				t.Helper()

				client := evm.NewMockOnchainClient(t)
				client.EXPECT().
					BalanceAt(mock.Anything, balanceTestAddr, (*big.Int)(nil)).
					Return(nil, errors.New("rpc down"))

				return newBalanceTestChain(client)
			},
			wantErr: "rpc down",
		},
		{
			name: "no deployer key",
			chain: func(t *testing.T) cldfchain.BlockChain {
				t.Helper()

				return evm.Chain{Selector: balanceTestSelector, Client: evm.NewMockOnchainClient(t)}
			},
			wantErr: "no deployer key configured for chain",
		},
		{
			name: "nil chain pointer",
			chain: func(*testing.T) cldfchain.BlockChain {
				return (*evm.Chain)(nil)
			},
			wantErr: "unexpected nil",
		},
		{
			name: "not an EVM chain",
			chain: func(*testing.T) cldfchain.BlockChain {
				return solana.Chain{Selector: chainsel.SOLANA_DEVNET.Selector}
			},
			wantErr: "unexpected type solana.Chain; want evm.Chain",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := evm.BalanceChecker{}.Balance(t.Context(), tt.chain(t))
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestBalanceChecker_EstimateThreshold(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		chain    func(t *testing.T) cldfchain.BlockChain
		gasLimit *big.Int
		want     *big.Int
		wantErr  string
	}{
		{
			name: "gas limit times suggested gas price",
			chain: func(t *testing.T) cldfchain.BlockChain {
				t.Helper()

				client := evm.NewMockOnchainClient(t)
				client.EXPECT().SuggestGasPrice(mock.Anything).Return(big.NewInt(10_000_000_000), nil) // 10 gwei

				return newBalanceTestChain(client)
			},
			gasLimit: big.NewInt(500_000),
			want:     big.NewInt(5_000_000_000_000_000), // 0.005 ETH
		},
		{
			name: "does not need a deployer key",
			chain: func(t *testing.T) cldfchain.BlockChain {
				t.Helper()

				client := evm.NewMockOnchainClient(t)
				client.EXPECT().SuggestGasPrice(mock.Anything).Return(big.NewInt(2), nil)

				return evm.Chain{Selector: balanceTestSelector, Client: client}
			},
			gasLimit: big.NewInt(21_000),
			want:     big.NewInt(42_000),
		},
		{
			name: "gas price error",
			chain: func(t *testing.T) cldfchain.BlockChain {
				t.Helper()

				client := evm.NewMockOnchainClient(t)
				client.EXPECT().SuggestGasPrice(mock.Anything).Return(nil, errors.New("rpc down"))

				return newBalanceTestChain(client)
			},
			gasLimit: big.NewInt(500_000),
			wantErr:  "failed to get gas price for chain",
		},
		{
			name: "nil chain pointer",
			chain: func(*testing.T) cldfchain.BlockChain {
				return (*evm.Chain)(nil)
			},
			gasLimit: big.NewInt(500_000),
			wantErr:  "unexpected nil",
		},
		{
			name: "not an EVM chain",
			chain: func(*testing.T) cldfchain.BlockChain {
				return solana.Chain{Selector: chainsel.TEST_22222222222222222222222222222222222222222222.Selector}
			},
			gasLimit: big.NewInt(500_000),
			wantErr:  "unexpected type solana.Chain; want evm.Chain",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := evm.BalanceChecker{}.EstimateThreshold(t.Context(), tt.chain(t), tt.gasLimit)

			if tt.wantErr == "" {
				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			} else {
				require.ErrorContains(t, err, tt.wantErr)
				require.Nil(t, got)
			}
		})
	}
}

// --- fixtures and helpers ----------------------------------------------------

var (
	balanceTestSelector = chainsel.TEST_90000001.Selector
	balanceTestAddr     = gethcommon.HexToAddress("0x00000000000000000000000000000000000000a1")
)

// newBalanceTestChain returns an EVM chain whose deployer key is balanceTestAddr and whose client is the given mock.
func newBalanceTestChain(client evm.OnchainClient) evm.Chain {
	return evm.Chain{
		Selector:    balanceTestSelector,
		Client:      client,
		DeployerKey: &bind.TransactOpts{From: balanceTestAddr},
	}
}
