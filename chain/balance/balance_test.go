package balance

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	gethcommon "github.com/ethereum/go-ethereum/common"
	chainsel "github.com/smartcontractkit/chain-selectors"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	cldfchain "github.com/smartcontractkit/chainlink-deployments-framework/chain"
	mocks "github.com/smartcontractkit/chainlink-deployments-framework/chain/balance/mocks"
	"github.com/smartcontractkit/chainlink-deployments-framework/chain/evm"
	"github.com/smartcontractkit/chainlink-deployments-framework/chain/solana"
)

func TestParams_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		params  Params
		wantErr string
	}{
		{
			name:   "zero value",
			params: Params{},
		},
		{
			name:   "threshold only",
			params: Params{LowBalanceThreshold: big.NewInt(1)},
		},
		{
			name:   "gas limit only",
			params: Params{LowBalanceGasLimit: big.NewInt(1)},
		},
		{
			name:   "both set",
			params: Params{LowBalanceThreshold: big.NewInt(1), LowBalanceGasLimit: big.NewInt(1)},
		},
		{
			name:    "zero threshold",
			params:  Params{LowBalanceThreshold: big.NewInt(0)},
			wantErr: "low_balance_threshold must be > 0, got 0",
		},
		{
			name:    "negative threshold",
			params:  Params{LowBalanceThreshold: big.NewInt(-5)},
			wantErr: "low_balance_threshold must be > 0, got -5",
		},
		{
			name:    "zero gas limit",
			params:  Params{LowBalanceGasLimit: big.NewInt(0)},
			wantErr: "low_balance_gas_limit must be > 0, got 0",
		},
		{
			name:    "negative gas limit",
			params:  Params{LowBalanceGasLimit: big.NewInt(-7)},
			wantErr: "low_balance_gas_limit must be > 0, got -7",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.params.Validate()

			if tt.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.EqualError(t, err, tt.wantErr)
			}
		})
	}
}

func TestCheck(t *testing.T) {
	t.Parallel()

	deployer := testDeployer.Hex()
	noOpts := func(*testing.T) []CheckOption { return []CheckOption(nil) }

	tests := []struct {
		name   string
		chains func(t *testing.T) []cldfchain.BlockChain
		opts   func(t *testing.T) []CheckOption
		want   []Result
	}{
		{
			name:   "no chains",
			chains: func(*testing.T) []cldfchain.BlockChain { return nil },
			opts:   noOpts,
			want:   []Result{},
		},
		{
			name: "ok with the default gas limit estimate",
			chains: func(t *testing.T) []cldfchain.BlockChain {
				t.Helper()
				return []cldfchain.BlockChain{newEVMChain(t, arbSelector, rpcStub{balance: big.NewInt(1e18), gasPrice: gwei10})}
			},
			opts: noOpts,
			want: []Result{{
				ChainSelector:      arbSelector,
				ChainName:          arbName,
				Family:             evmFamily,
				Address:            deployer,
				Balance:            "1000000000000000000",
				BalanceFormatted:   "1",
				Threshold:          "5000000000000000",
				ThresholdFormatted: "0.005",
				Status:             StatusOK,
			}},
		},
		{
			name: "balance equal to the threshold is ok",
			chains: func(t *testing.T) []cldfchain.BlockChain {
				t.Helper()
				return []cldfchain.BlockChain{newEVMChain(t, arbSelector, rpcStub{balance: big.NewInt(5e15), gasPrice: gwei10})}
			},
			opts: noOpts,
			want: []Result{{
				ChainSelector:      arbSelector,
				ChainName:          arbName,
				Family:             evmFamily,
				Address:            deployer,
				Balance:            "5000000000000000",
				BalanceFormatted:   "0.005",
				Threshold:          "5000000000000000",
				ThresholdFormatted: "0.005",
				Status:             StatusOK,
			}},
		},
		{
			name: "low with the default gas limit estimate",
			chains: func(t *testing.T) []cldfchain.BlockChain {
				t.Helper()
				return []cldfchain.BlockChain{newEVMChain(t, arbSelector, rpcStub{balance: big.NewInt(1e15), gasPrice: gwei10})}
			},
			opts: noOpts,
			want: []Result{{
				ChainSelector:      arbSelector,
				ChainName:          arbName,
				Family:             evmFamily,
				Address:            deployer,
				Balance:            "1000000000000000",
				BalanceFormatted:   "0.001",
				Threshold:          "5000000000000000",
				ThresholdFormatted: "0.005",
				Status:             StatusLow,
				Message:            "balance (0.001) below threshold (0.005)",
			}},
		},
		{
			name: "custom default gas limit",
			chains: func(t *testing.T) []cldfchain.BlockChain {
				t.Helper()
				return []cldfchain.BlockChain{newEVMChain(t, arbSelector, rpcStub{balance: big.NewInt(5e15), gasPrice: gwei10})}
			},
			opts: func(*testing.T) []CheckOption {
				return []CheckOption{WithLowGasLimit(big.NewInt(1_000_000))}
			},
			want: []Result{{
				ChainSelector:      arbSelector,
				ChainName:          arbName,
				Family:             evmFamily,
				Address:            deployer,
				Balance:            "5000000000000000",
				BalanceFormatted:   "0.005",
				Threshold:          "10000000000000000",
				ThresholdFormatted: "0.01",
				Status:             StatusLow,
				Message:            "balance (0.005) below threshold (0.01)",
			}},
		},
		{
			name: "per-chain gas limit overrides the default",
			chains: func(t *testing.T) []cldfchain.BlockChain {
				t.Helper()
				return []cldfchain.BlockChain{newEVMChain(t, arbSelector, rpcStub{balance: big.NewInt(1e16), gasPrice: gwei10})}
			},
			opts: func(*testing.T) []CheckOption {
				chainParams := Params{LowBalanceGasLimit: big.NewInt(2_000_000)}
				return []CheckOption{WithChainParams(map[uint64]Params{arbSelector: chainParams})}
			},
			want: []Result{{
				ChainSelector:      arbSelector,
				ChainName:          arbName,
				Family:             evmFamily,
				Address:            deployer,
				Balance:            "10000000000000000",
				BalanceFormatted:   "0.01",
				Threshold:          "20000000000000000",
				ThresholdFormatted: "0.02",
				Status:             StatusLow,
				Message:            "balance (0.01) below threshold (0.02)",
			}},
		},
		{
			name: "explicit threshold wins and skips the gas price lookup",
			chains: func(t *testing.T) []cldfchain.BlockChain {
				t.Helper()
				return []cldfchain.BlockChain{newEVMChain(t, arbSelector, rpcStub{balance: big.NewInt(1e18)})}
			},
			opts: func(*testing.T) []CheckOption {
				chainParams := Params{LowBalanceThreshold: big.NewInt(2e18), LowBalanceGasLimit: big.NewInt(1)}
				return []CheckOption{WithChainParams(map[uint64]Params{arbSelector: chainParams})}
			},
			want: []Result{{
				ChainSelector:      arbSelector,
				ChainName:          arbName,
				Family:             evmFamily,
				Address:            deployer,
				Balance:            "1000000000000000000",
				BalanceFormatted:   "1",
				Threshold:          "2000000000000000000",
				ThresholdFormatted: "2",
				Status:             StatusLow,
				Message:            "balance (1) below threshold (2)",
			}},
		},
		{
			name:   "family without a checker is unsupported",
			chains: func(*testing.T) []cldfchain.BlockChain { return []cldfchain.BlockChain{solanaChain} },
			opts:   noOpts,
			want: []Result{{
				ChainSelector: solanaChain.Selector,
				ChainName:     solanaChain.Name(),
				Family:        chainsel.FamilySolana,
				Status:        StatusUnsupported,
				Message:       "no balance checker for family solana",
			}},
		},
		{
			name: "checker added with WithCheckers",
			chains: func(*testing.T) []cldfchain.BlockChain {
				return []cldfchain.BlockChain{solanaChain}
			},
			opts: func(t *testing.T) []CheckOption {
				t.Helper()

				m := newMockChecker(t, chainsel.FamilySolana)
				m.EXPECT().Address(mock.Anything).Return("sol-signer", nil)
				m.EXPECT().Balance(mock.Anything, mock.Anything).Return(big.NewInt(1e18), nil)
				m.EXPECT().EstimateThreshold(mock.Anything, mock.Anything, defaultLowGasLimit).Return(big.NewInt(1e17), nil)

				return []CheckOption{WithCheckers(m)}
			},
			want: []Result{{
				ChainSelector:      solanaChain.Selector,
				ChainName:          solanaChain.Name(),
				Family:             chainsel.FamilySolana,
				Address:            "sol-signer",
				Balance:            "1000000000000000000",
				BalanceFormatted:   "1",
				Threshold:          "100000000000000000",
				ThresholdFormatted: "0.1",
				Status:             StatusOK,
			}},
		},
		{
			name: "chain without a deployer key",
			chains: func(t *testing.T) []cldfchain.BlockChain {
				t.Helper()
				return []cldfchain.BlockChain{evm.Chain{Selector: arbSelector, Client: evm.NewMockOnchainClient(t)}}
			},
			opts: noOpts,
			want: []Result{{
				ChainSelector: arbSelector,
				ChainName:     arbName,
				Family:        evmFamily,
				Status:        StatusError,
				Message:       "address: no deployer key configured for chain " + arbName,
			}},
		},
		{
			name: "balance lookup fails",
			chains: func(t *testing.T) []cldfchain.BlockChain {
				t.Helper()
				return []cldfchain.BlockChain{newEVMChain(t, arbSelector, rpcStub{balanceErr: errors.New("rpc down")})}
			},
			opts: noOpts,
			want: []Result{{
				ChainSelector: arbSelector,
				ChainName:     arbName,
				Family:        evmFamily,
				Address:       deployer,
				Status:        StatusError,
				Message:       "balance: rpc down",
			}},
		},
		{
			name: "gas price lookup fails but the balance is still reported",
			chains: func(t *testing.T) []cldfchain.BlockChain {
				t.Helper()
				return []cldfchain.BlockChain{newEVMChain(t, arbSelector, rpcStub{balance: big.NewInt(1e18), gasPriceErr: errors.New("rpc down")})}
			},
			opts: noOpts,
			want: []Result{{
				ChainSelector:    arbSelector,
				ChainName:        arbName,
				Family:           evmFamily,
				Address:          deployer,
				Balance:          "1000000000000000000",
				BalanceFormatted: "1",
				Status:           StatusError,
				Message:          fmt.Sprintf("failed to get gas price for chain %s: rpc down", arbName),
			}},
		},
		{
			name: "invalid chain params",
			chains: func(t *testing.T) []cldfchain.BlockChain {
				t.Helper()
				return []cldfchain.BlockChain{newEVMChain(t, arbSelector, rpcStub{balance: big.NewInt(1e18)})}
			},
			opts: func(*testing.T) []CheckOption {
				return []CheckOption{WithChainParams(map[uint64]Params{arbSelector: {LowBalanceThreshold: big.NewInt(0)}})}
			},
			want: []Result{{
				ChainSelector:    arbSelector,
				ChainName:        arbName,
				Family:           evmFamily,
				Address:          deployer,
				Balance:          "1000000000000000000",
				BalanceFormatted: "1",
				Status:           StatusError,
				Message:          fmt.Sprintf("invalid balance params for chain %d: low_balance_threshold must be > 0, got 0", arbSelector),
			}},
		},
		{
			name: "invalid default gas limit",
			chains: func(t *testing.T) []cldfchain.BlockChain {
				t.Helper()
				return []cldfchain.BlockChain{newEVMChain(t, arbSelector, rpcStub{balance: big.NewInt(1e18)})}
			},
			opts: func(*testing.T) []CheckOption {
				return []CheckOption{WithLowGasLimit(big.NewInt(0))}
			},
			want: []Result{{
				ChainSelector:    arbSelector,
				ChainName:        arbName,
				Family:           evmFamily,
				Address:          deployer,
				Balance:          "1000000000000000000",
				BalanceFormatted: "1",
				Status:           StatusError,
				Message:          "invalid default low gas limit 0",
			}},
		},
		{
			name: "panicking checker is reported as an error",
			chains: func(*testing.T) []cldfchain.BlockChain {
				return []cldfchain.BlockChain{evm.Chain{Selector: arbSelector}}
			},
			opts: func(t *testing.T) []CheckOption {
				t.Helper()

				m := newMockChecker(t, evmFamily)
				m.EXPECT().Address(mock.Anything).Return("signer", nil)
				m.EXPECT().Balance(mock.Anything, mock.Anything).
					RunAndReturn(func(context.Context, cldfchain.BlockChain) (*big.Int, error) { panic("boom") })

				return []CheckOption{WithCheckers(m)}
			},
			want: []Result{{
				ChainSelector: arbSelector,
				ChainName:     arbName,
				Family:        evmFamily,
				Address:       "signer",
				Status:        StatusError,
				Message:       "panic reading balance: boom",
			}},
		},
		{
			name: "slow checker hits the per-chain timeout",
			chains: func(*testing.T) []cldfchain.BlockChain {
				return []cldfchain.BlockChain{evm.Chain{Selector: arbSelector}}
			},
			opts: func(t *testing.T) []CheckOption {
				t.Helper()

				m := newMockChecker(t, evmFamily)
				m.EXPECT().Address(mock.Anything).Return("signer", nil)
				m.EXPECT().Balance(mock.Anything, mock.Anything).
					RunAndReturn(func(ctx context.Context, _ cldfchain.BlockChain) (*big.Int, error) {
						<-ctx.Done() // block until the per-chain timeout fires
						return nil, ctx.Err()
					})

				return []CheckOption{WithTimeout(10 * time.Millisecond), WithCheckers(m)}
			},
			want: []Result{{
				ChainSelector: arbSelector,
				ChainName:     arbName,
				Family:        evmFamily,
				Address:       "signer",
				Status:        StatusError,
				Message:       "balance: context deadline exceeded",
			}},
		},
		{
			name: "one failing chain does not affect the others",
			chains: func(t *testing.T) []cldfchain.BlockChain {
				t.Helper()
				return []cldfchain.BlockChain{
					newEVMChain(t, arbSelector, rpcStub{balance: big.NewInt(1e18), gasPrice: gwei10}),
					newEVMChain(t, baseSelector, rpcStub{balanceErr: errors.New("rpc down")}),
					solanaChain,
				}
			},
			opts: func(*testing.T) []CheckOption { return []CheckOption{WithConcurrency(1)} },
			want: []Result{
				{
					ChainSelector:      arbSelector,
					ChainName:          arbName,
					Family:             evmFamily,
					Address:            deployer,
					Balance:            "1000000000000000000",
					BalanceFormatted:   "1",
					Threshold:          "5000000000000000",
					ThresholdFormatted: "0.005",
					Status:             StatusOK,
				},
				{
					ChainSelector: baseSelector,
					ChainName:     baseName,
					Family:        evmFamily,
					Address:       deployer,
					Status:        StatusError,
					Message:       "balance: rpc down",
				},
				{
					ChainSelector: solanaChain.Selector,
					ChainName:     solanaChain.Name(),
					Family:        chainsel.FamilySolana,
					Status:        StatusUnsupported,
					Message:       "no balance checker for family solana",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			chains := cldfchain.NewBlockChainsFromSlice(tt.chains(t))
			opts := append([]CheckOption(nil), tt.opts(t)...)

			got := Check(t.Context(), chains, opts...)

			require.ElementsMatch(t, tt.want, got)
		})
	}
}

func Test_classify(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		balance     *big.Int
		threshold   *big.Int
		wantStatus  Status
		wantMessage string
	}{
		{
			name:       "above threshold",
			balance:    big.NewInt(2e18),
			threshold:  big.NewInt(1e18),
			wantStatus: StatusOK,
		},
		{
			name:       "equal to threshold",
			balance:    big.NewInt(1e18),
			threshold:  big.NewInt(1e18),
			wantStatus: StatusOK,
		},
		{
			name:        "below threshold",
			balance:     big.NewInt(5e17),
			threshold:   big.NewInt(1e18),
			wantStatus:  StatusLow,
			wantMessage: "balance (0.5) below threshold (1)",
		},
		{
			name:        "empty wallet",
			balance:     big.NewInt(0),
			threshold:   big.NewInt(1e18),
			wantStatus:  StatusLow,
			wantMessage: "balance (0) below threshold (1)",
		},
		{
			name:        "no threshold and empty wallet",
			balance:     big.NewInt(0),
			threshold:   nil,
			wantStatus:  StatusLow,
			wantMessage: "balance is zero",
		},
		{
			name:        "no threshold",
			balance:     big.NewInt(1),
			threshold:   nil,
			wantStatus:  StatusUnconfigured,
			wantMessage: "no threshold configured",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			status, message := classify(tt.balance, tt.threshold, 18)

			require.Equal(t, tt.wantStatus, status)
			require.Equal(t, tt.wantMessage, message)
		})
	}
}

func Test_resolveThreshold(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		cfg     config
		setup   func(mockChecker *mocks.MockChecker)
		want    *big.Int
		wantErr string
	}{
		{
			name: "default gas limit",
			cfg:  config{lowGasLimit: big.NewInt(500_000)},
			setup: func(mockChecker *mocks.MockChecker) {
				mockChecker.EXPECT().
					EstimateThreshold(mock.Anything, mock.Anything, big.NewInt(500_000)).
					Return(big.NewInt(123), nil)
			},
			want: big.NewInt(123),
		},
		{
			name: "per-chain gas limit beats the default",
			cfg: config{
				lowGasLimit: big.NewInt(500_000),
				chainParams: map[uint64]Params{arbSelector: {LowBalanceGasLimit: big.NewInt(750_000)}},
			},
			setup: func(mockChecker *mocks.MockChecker) {
				mockChecker.EXPECT().
					EstimateThreshold(mock.Anything, mock.Anything, big.NewInt(750_000)).
					Return(big.NewInt(123), nil)
			},
			want: big.NewInt(123),
		},
		{
			name: "explicit threshold beats every gas limit and skips the estimate",
			cfg: config{
				lowGasLimit: big.NewInt(500_000),
				chainParams: map[uint64]Params{arbSelector: {
					LowBalanceThreshold: big.NewInt(42), LowBalanceGasLimit: big.NewInt(750_000),
				}},
			},
			setup: func(mockChecker *mocks.MockChecker) {},
			want:  big.NewInt(42),
		},
		{
			name: "params of other chains are ignored",
			cfg: config{
				lowGasLimit: big.NewInt(500_000),
				chainParams: map[uint64]Params{baseSelector: {LowBalanceThreshold: big.NewInt(42)}},
			},
			setup: func(mockChecker *mocks.MockChecker) {
				mockChecker.EXPECT().
					EstimateThreshold(mock.Anything, mock.Anything, big.NewInt(500_000)).
					Return(big.NewInt(123), nil)
			},
			want: big.NewInt(123),
		},
		{
			name: "invalid chain params",
			cfg: config{
				lowGasLimit: big.NewInt(500_000),
				chainParams: map[uint64]Params{arbSelector: {LowBalanceGasLimit: big.NewInt(-1)}},
			},
			setup:   func(mockChecker *mocks.MockChecker) {},
			wantErr: fmt.Sprintf("invalid balance params for chain %d: low_balance_gas_limit must be > 0, got -1", arbSelector),
		},
		{
			name:    "nil default gas limit",
			cfg:     config{lowGasLimit: nil},
			setup:   func(mockChecker *mocks.MockChecker) {},
			wantErr: "invalid default low gas limit <nil>",
		},
		{
			name:    "zero default gas limit",
			cfg:     config{lowGasLimit: big.NewInt(0)},
			setup:   func(mockChecker *mocks.MockChecker) {},
			wantErr: "invalid default low gas limit 0",
		},
		{
			name: "estimate error is propagated",
			cfg:  config{lowGasLimit: big.NewInt(500_000)},
			setup: func(mockChecker *mocks.MockChecker) {
				mockChecker.EXPECT().
					EstimateThreshold(mock.Anything, mock.Anything, big.NewInt(500_000)).
					Return(nil, errors.New("rpc down"))
			},
			wantErr: "rpc down",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			checker := mocks.NewMockChecker(t)
			tt.setup(checker)

			got, err := resolveThreshold(t.Context(), tt.cfg, checker, evm.Chain{Selector: arbSelector})

			if tt.wantErr == "" {
				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			} else {
				require.EqualError(t, err, tt.wantErr)
				require.Nil(t, got)
			}
		})
	}
}

// --- fixtures and helpers ----------------------------------------------------

var (
	testDeployer = gethcommon.HexToAddress("0x00000000000000000000000000000000000000a1")
	evmFamily    = chainsel.FamilyEVM
	arbSelector  = chainsel.ETHEREUM_MAINNET_ARBITRUM_1.Selector
	arbName      = chainsel.ETHEREUM_MAINNET_ARBITRUM_1.Name
	baseSelector = chainsel.ETHEREUM_MAINNET_BASE_1.Selector
	baseName     = chainsel.ETHEREUM_MAINNET_BASE_1.Name
	solanaChain  = solana.Chain{Selector: chainsel.SOLANA_DEVNET.Selector}
	gwei10       = big.NewInt(10_000_000_000) // 10 gwei: with the default gas limit (500k) the threshold is 0.005 ETH
)

func newMockChecker(t *testing.T, family string) *mocks.MockChecker {
	t.Helper()

	m := mocks.NewMockChecker(t)
	m.EXPECT().Family().Return(family)
	m.EXPECT().Decimals(mock.Anything).Return(uint8(18)).Maybe()

	return m
}

type rpcStub struct {
	balance     *big.Int
	balanceErr  error
	gasPrice    *big.Int
	gasPriceErr error
}

func newEVMChain(t *testing.T, selector uint64, rpc rpcStub) evm.Chain {
	t.Helper()

	client := evm.NewMockOnchainClient(t)
	if rpc.balance != nil || rpc.balanceErr != nil {
		client.EXPECT().BalanceAt(mock.Anything, testDeployer, mock.Anything).Return(rpc.balance, rpc.balanceErr)
	}
	if rpc.gasPrice != nil || rpc.gasPriceErr != nil {
		client.EXPECT().SuggestGasPrice(mock.Anything).Return(rpc.gasPrice, rpc.gasPriceErr)
	}

	return evm.Chain{Selector: selector, Client: client, DeployerKey: &bind.TransactOpts{From: testDeployer}}
}
