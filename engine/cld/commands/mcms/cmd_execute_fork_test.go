package mcms

import (
	"errors"
	"testing"

	"github.com/smartcontractkit/mcms"
	"github.com/stretchr/testify/require"

	"github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/changeset"
	cldfenv "github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/environment"
	"github.com/smartcontractkit/chainlink-deployments-framework/pkg/logger"
)

func TestRunPostProposalHooks_Panic(t *testing.T) {
	t.Parallel()

	const selector = uint64(1)

	newForkCfg := func() *forkConfig {
		return &forkConfig{
			chainSelector:    selector,
			timelockProposal: &mcms.TimelockProposal{},
			forkedEnv: cldfenv.ForkedEnvironment{
				ForkClients:  map[uint64]cldfenv.ForkedOnchainClient{selector: nil},
				ChainConfigs: map[uint64]cldfenv.ChainConfig{selector: {}},
			},
		}
	}

	tests := []struct {
		name           string
		loadChangesets func(string) (*changeset.ChangesetsRegistry, error)
		wantPanicMsg   string
		wantErr        string
	}{
		{
			name: "panic with a string",
			loadChangesets: func(string) (*changeset.ChangesetsRegistry, error) {
				panic("boom")
			},
			wantPanicMsg: "post-proposal hooks panicked: boom",
		},
		{
			name: "panic with an error",
			loadChangesets: func(string) (*changeset.ChangesetsRegistry, error) {
				panic(errors.New("nil pointer in hook"))
			},
			wantPanicMsg: "post-proposal hooks panicked: nil pointer in hook",
		},
		{
			name: "plain error is not a panic",
			loadChangesets: func(string) (*changeset.ChangesetsRegistry, error) {
				return nil, errors.New("cannot load")
			},
			wantErr: "cannot load",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := runPostProposalHooks(logger.Nop(), newForkCfg(), Config{LoadChangesets: tt.loadChangesets}, nil, "")
			require.Error(t, err)

			_, isPanic := errors.AsType[postProposalHooksPanicError](err)
			if tt.wantPanicMsg == "" {
				require.False(t, isPanic)
				require.ErrorContains(t, err, tt.wantErr)

				return
			}

			require.True(t, isPanic)
			require.EqualError(t, err, tt.wantPanicMsg)

			// The report file must show the panic message.
			report := newForkTestReport(selector, ForkTestFailedError{stage: "PostProposalHooks", cause: err})
			require.Equal(t, forkTestStatusFailure, report.Status)
			require.Equal(t, "PostProposalHooks", report.Step)
			require.Equal(t, tt.wantPanicMsg, report.Details)
		})
	}
}
