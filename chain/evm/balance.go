package evm

import (
	"context"
	"fmt"
	"math/big"

	chainsel "github.com/smartcontractkit/chain-selectors"

	"github.com/smartcontractkit/chainlink-deployments-framework/chain/internal/common"
	"github.com/smartcontractkit/chainlink-deployments-framework/internal/cast"
)

type BalanceChecker struct {
}

func (BalanceChecker) Family() string {
	return chainsel.FamilyEVM
}

func (BalanceChecker) Decimals(common.BlockChain) uint8 {
	return 18
}

func (b BalanceChecker) Address(c common.BlockChain) (string, error) {
	evmChain, err := cast.As[Chain](c)
	if err != nil {
		return "", err
	}
	if evmChain.DeployerKey == nil {
		return "", fmt.Errorf("no deployer key configured for chain %s", evmChain.Name())
	}

	return evmChain.DeployerKey.From.Hex(), nil
}

func (BalanceChecker) Balance(ctx context.Context, c common.BlockChain) (*big.Int, error) {
	evmChain, err := cast.As[Chain](c)
	if err != nil {
		return nil, err
	}
	if evmChain.DeployerKey == nil {
		return nil, fmt.Errorf("no deployer key configured for chain %s", evmChain.Name())
	}

	return evmChain.Client.BalanceAt(ctx, evmChain.DeployerKey.From, nil)
}

func (BalanceChecker) EstimateThreshold(ctx context.Context, c common.BlockChain, lowGasLimit *big.Int) (*big.Int, error) {
	evmChain, err := cast.As[Chain](c)
	if err != nil {
		return nil, err
	}

	gasPrice, err := evmChain.Client.SuggestGasPrice(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get gas price for chain %s: %w", evmChain.Name(), err)
	}

	return new(big.Int).Mul(lowGasLimit, gasPrice), nil
}
