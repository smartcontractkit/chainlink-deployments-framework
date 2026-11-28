package balance

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/samber/lo"
	"golang.org/x/sync/errgroup"

	cldfchain "github.com/smartcontractkit/chainlink-deployments-framework/chain"
	"github.com/smartcontractkit/chainlink-deployments-framework/chain/evm"
)

type Status string

const (
	StatusOK           Status = "ok"
	StatusLow          Status = "low"
	StatusUnconfigured Status = "unconfigured" // no threshold for this chain
	StatusUnsupported  Status = "unsupported"  // no Checker for this family
	StatusError        Status = "error"
)

// Params holds the parameters used for the balance check.
// LowBalanceThreshold is the absolute amount compared against the signer balance, in base units of
// the native token (e.g. "50000000000000000").
// LowGasLimit is the gas limit used to estimate the threshold if LowBalanceThreshold is not set.
// It is multiplied by the suggested gas price to arrive at a LowBalanceThreshold.
type Params struct {
	LowBalanceThreshold *big.Int `json:"low_balance_threshold,omitempty" yaml:"low_balance_threshold"`
	LowBalanceGasLimit  *big.Int `json:"low_balance_gas_limit,omitempty" yaml:"low_balance_gas_limit"`
}

func (p Params) Validate() error {
	if p.LowBalanceThreshold != nil && p.LowBalanceThreshold.Sign() <= 0 {
		return fmt.Errorf("low_balance_threshold must be > 0, got %s", p.LowBalanceThreshold)
	}
	if p.LowBalanceGasLimit != nil && p.LowBalanceGasLimit.Sign() <= 0 {
		return fmt.Errorf("low_balance_gas_limit must be > 0, got %s", p.LowBalanceGasLimit)
	}

	return nil
}

type Result struct {
	ChainSelector      uint64 `json:"chain_selector"`
	ChainName          string `json:"chain_name"`
	Family             string `json:"family"`
	Address            string `json:"address,omitempty"`
	Balance            string `json:"balance,omitempty"`             // base units (wei, lamports, ...)
	BalanceFormatted   string `json:"balance_formatted,omitempty"`   // human units
	Threshold          string `json:"threshold,omitempty"`           // base units (wei, lamports, ...)
	ThresholdFormatted string `json:"threshold_formatted,omitempty"` // human units
	Status             Status `json:"status"`
	Message            string `json:"message,omitempty"`
}

// Checker knows how to read the signer address and native balance for one chain family.
type Checker interface {
	Family() string
	Decimals(cldfchain.BlockChain) uint8
	Address(cldfchain.BlockChain) (string, error)
	Balance(context.Context, cldfchain.BlockChain) (*big.Int, error)
	EstimateThreshold(context.Context, cldfchain.BlockChain, *big.Int) (*big.Int, error)
}

// --- options -----------------------------------------------------------------

type config struct {
	checkers    map[string]Checker
	timeout     time.Duration
	concurrency int
	chainParams map[uint64]Params
	lowGasLimit *big.Int
}

var (
	defaultConcurrency = 16
	defaultTimeout     = 15 * time.Second
	defaultCheckers    = []Checker{&evm.BalanceChecker{} /* solanaChecker, aptosChecker, */}
	defaultLowGasLimit = big.NewInt(500_000) //nolint:mnd
)

type CheckOption func(*config)

func WithCheckers(rs ...Checker) CheckOption {
	return func(c *config) {
		for _, r := range rs {
			c.checkers[r.Family()] = r
		}
	}
}

func WithConcurrency(n int) CheckOption {
	return func(c *config) {
		if n > 0 {
			c.concurrency = n
		}
	}
}

func WithTimeout(d time.Duration) CheckOption { return func(c *config) { c.timeout = d } }

func WithLowGasLimit(l *big.Int) CheckOption { return func(c *config) { c.lowGasLimit = l } }

func WithChainParams(p map[uint64]Params) CheckOption { return func(c *config) { c.chainParams = p } }

// -----------------------------------------------------------------------------

// Check reads the signer balance on every chain and classifies it against thresholds.
// It never returns an error: per-chain failures are reported as StatusError.
func Check(ctx context.Context, chains cldfchain.BlockChains, opts ...CheckOption) []Result {
	cfg := config{
		checkers:    lo.KeyBy(defaultCheckers, func(r Checker) string { return r.Family() }),
		timeout:     defaultTimeout,
		concurrency: defaultConcurrency,
		lowGasLimit: defaultLowGasLimit,
		chainParams: map[uint64]Params{},
	}
	for _, o := range opts {
		o(&cfg)
	}

	chainsSlice := []cldfchain.BlockChain{}
	for _, chain := range chains.All() {
		chainsSlice = append(chainsSlice, chain)
	}

	results := make([]Result, len(chainsSlice))
	g := errgroup.Group{} // not WithContext: one chain failing must not cancel the others
	g.SetLimit(cfg.concurrency)

	for i, bc := range chainsSlice {
		g.Go(func() error {
			results[i] = checkOne(ctx, cfg, bc)
			return nil
		})
	}
	_ = g.Wait()

	return results
}

// --- helpers -----------------------------------------------------------------

func checkOne(ctx context.Context, cfg config, bc cldfchain.BlockChain) (res Result) {
	res = Result{
		ChainSelector: bc.ChainSelector(),
		ChainName:     bc.Name(),
		Family:        bc.Family(),
	}
	defer func() { // a buggy checker must never break the workflow
		if p := recover(); p != nil {
			res.Status, res.Message = StatusError, fmt.Sprintf("panic reading balance: %v", p)
		}
	}()

	checker, ok := cfg.checkers[bc.Family()]
	if !ok {
		res.Status, res.Message = StatusUnsupported, "no balance checker for family "+bc.Family()
		return res
	}
	decimals := checker.Decimals(bc)

	addr, err := checker.Address(bc)
	if err != nil {
		res.Status, res.Message = StatusError, "address: "+err.Error()
		return res
	}
	res.Address = addr

	cctx, cancel := context.WithTimeout(ctx, cfg.timeout)
	defer cancel()
	bal, err := checker.Balance(cctx, bc)
	if err != nil {
		res.Status, res.Message = StatusError, "balance: "+err.Error()
		return res
	}
	res.Balance = bal.String()
	res.BalanceFormatted = formatUnits(bal, decimals)

	lowBalanceThreshold, err := resolveThreshold(cctx, cfg, checker, bc)
	if err != nil {
		res.Status, res.Message = StatusError, err.Error()
		return res
	}
	res.Threshold = lowBalanceThreshold.String()
	res.ThresholdFormatted = formatUnits(lowBalanceThreshold, decimals)

	res.Status, res.Message = classify(bal, lowBalanceThreshold, decimals)

	return res
}

func classify(balance *big.Int, lowBalanceThreshold *big.Int, decimals uint8) (Status, string) {
	if lowBalanceThreshold == nil {
		if balance.Sign() == 0 {
			return StatusLow, "balance is zero"
		}

		return StatusUnconfigured, "no threshold configured"
	}
	if balance.Cmp(lowBalanceThreshold) < 0 {
		return StatusLow, fmt.Sprintf("balance (%s) below threshold (%s)",
			formatUnits(balance, decimals), formatUnits(lowBalanceThreshold, decimals))
	}

	return StatusOK, ""
}

func resolveThreshold(ctx context.Context, cfg config, checker Checker, bc cldfchain.BlockChain) (*big.Int, error) {
	chainParams := cfg.chainParams[bc.ChainSelector()] // zero value if the chain has no entry
	err := chainParams.Validate()
	if err != nil {
		return nil, fmt.Errorf("invalid balance params for chain %d: %w", bc.ChainSelector(), err)
	}

	if chainParams.LowBalanceThreshold != nil {
		return chainParams.LowBalanceThreshold, nil
	}
	if chainParams.LowBalanceGasLimit != nil {
		return checker.EstimateThreshold(ctx, bc, chainParams.LowBalanceGasLimit)
	}

	if cfg.lowGasLimit == nil || cfg.lowGasLimit.Sign() <= 0 { // WithLowGasLimit(nil / 0 / negative)
		return nil, fmt.Errorf("invalid default low gas limit %v", cfg.lowGasLimit)
	}

	return checker.EstimateThreshold(ctx, bc, cfg.lowGasLimit)
}
