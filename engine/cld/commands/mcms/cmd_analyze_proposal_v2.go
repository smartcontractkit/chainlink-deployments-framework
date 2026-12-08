package mcms

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/smartcontractkit/mcms/types"

	"github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/commands/flags"
	"github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/commands/text"
	cldfenvironment "github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/environment"
	"github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/mcms/proposalanalysis"
	proposalanalysisanalyzer "github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/mcms/proposalanalysis/analyzer"
	"github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/mcms/proposalanalysis/analyzer/addressresolver"
	analysisdecoder "github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/mcms/proposalanalysis/decoder"
	analysisrenderer "github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/mcms/proposalanalysis/renderer"
)

var (
	analyzeProposalV2Short = "Analyze proposal using the v2 analysis framework"

	analyzeProposalV2Long = text.LongDesc(`
		Analyzes a proposal and renders a human-readable report using the new
		proposal analysis framework.

		This command only supports timelock proposals and is intended to replace
		the legacy analyze-proposal command.

		By default the environment is read from the domain directory on disk. To
		build it from a BuildParams YAML document instead, with no domain directory
		needed, set the MCMS_ENV_BUILD_PARAMS environment variable (preferred, as the
		document carries secrets) or pass --env-build-params. The document then owns
		the domain and environment, so -e must be omitted. Every chain the proposal
		targets must be listed under networks, all listed networks are dialed, the
		address book is empty and addresses come only from the catalog.
	`)

	analyzeProposalV2Example = text.Examples(`
		# Analyze a proposal and print to stdout
		myapp mcms analyze-proposal-v2 -e staging -p ./proposal.json

		# Analyze and save to a file in markdown format
		myapp mcms analyze-proposal-v2 -e staging -p ./proposal.json -o analysis.md

		# Analyze using a BuildParams document instead of a domain directory
		MCMS_ENV_BUILD_PARAMS="$(cat params.yaml)" myapp mcms analyze-proposal-v2 -p ./proposal.json
	`)
)

type analyzeProposalV2Flags struct {
	environment   string
	proposalPath  string
	chainSelector uint64
	output        string
	rendererID    string
	buildParams   *cldfenvironment.BuildParams
}

func newAnalyzeProposalV2Cmd(cfg Config) *cobra.Command {
	var buildParams func() *cldfenvironment.BuildParams

	cmd := &cobra.Command{
		Use:     "analyze-proposal-v2",
		Short:   analyzeProposalV2Short,
		Long:    analyzeProposalV2Long,
		Example: analyzeProposalV2Example,
		RunE: func(cmd *cobra.Command, _ []string) error {
			f := analyzeProposalV2Flags{
				environment:   flags.MustString(cmd.Flags().GetString("environment")),
				proposalPath:  flags.MustString(cmd.Flags().GetString("proposal")),
				chainSelector: flags.MustUint64(cmd.Flags().GetUint64("selector")),
				output:        flags.MustString(cmd.Flags().GetString("output")),
				rendererID:    flags.MustString(cmd.Flags().GetString("renderer-id")),
				buildParams:   buildParams(),
			}

			return runAnalyzeProposalV2(cmd, cfg, f)
		},
	}

	flags.Environment(cmd)
	buildParams = withEnvBuildParams(cmd, cfg.deps())
	flags.Proposal(cmd)
	flags.ChainSelector(cmd, false)

	cmd.Flags().StringP("output", "o", "", "Output file to write analysis result")
	cmd.Flags().String("renderer-id", analysisrenderer.IDMarkdown, "Renderer ID for analysis output")

	return cmd
}

func runAnalyzeProposalV2(cmd *cobra.Command, cfg Config, f analyzeProposalV2Flags) error {
	ctx := cmd.Context()
	deps := cfg.deps()

	proposalCfg, err := LoadProposalConfig(ctx, cfg.Logger, cfg.Domain, deps, cfg.ProposalContextProvider,
		ProposalFlags{
			ProposalPath:  f.proposalPath,
			ProposalKind:  string(types.KindTimelockProposal),
			Environment:   f.environment,
			ChainSelector: f.chainSelector,
			BuildParams:   f.buildParams,
		},
		acceptExpiredProposal,
	)
	if err != nil {
		return fmt.Errorf("error creating config: %w", err)
	}

	if proposalCfg.TimelockProposal == nil {
		return errors.New("expected proposal be a timelock proposal")
	}

	markdownRenderer, err := analysisrenderer.NewMarkdownRenderer()
	if err != nil {
		return fmt.Errorf("create markdown renderer: %w", err)
	}

	engine := proposalanalysis.NewAnalyzerEngine()
	if registerErr := engine.RegisterRenderer(markdownRenderer); registerErr != nil {
		return fmt.Errorf("register renderer %q: %w", "markdown", registerErr)
	}
	if rendererErr := registerProposalRenderers(engine, cfg.ProposalRenderers); rendererErr != nil {
		return rendererErr
	}
	if analyzerErr := registerProposalAnalyzers(engine, proposalAnalyzers(cfg)); analyzerErr != nil {
		return analyzerErr
	}
	rendererID := strings.TrimSpace(f.rendererID)

	var evmABIMappings map[string]string
	var solanaDecoders map[string]analysisdecoder.DecodeInstructionFn
	if proposalCfg.ProposalCtx != nil {
		if proposalCfg.ProposalCtx.GetEVMRegistry() != nil {
			evmABIMappings = proposalCfg.ProposalCtx.GetEVMRegistry().GetAllABIs()
		}
		if proposalCfg.ProposalCtx.GetSolanaDecoderRegistry() != nil {
			solanaDecoders = proposalCfg.ProposalCtx.GetSolanaDecoderRegistry().Decoders()
		}
	}

	analyzedProposal, err := engine.Run(ctx, proposalanalysis.RunRequest{
		Domain:      cfg.Domain,
		Environment: &proposalCfg.Env,
		DecoderConfig: analysisdecoder.Config{
			EVMABIMappings: evmABIMappings,
			SolanaDecoders: solanaDecoders,
		},
	}, proposalCfg.TimelockProposal)
	if err != nil {
		return fmt.Errorf("run analysis engine: %w", err)
	}

	var out bytes.Buffer
	if err := engine.RenderTo(&out, rendererID, analysisrenderer.RenderRequest{
		Domain:           cfg.Domain.Key(),
		EnvironmentName:  proposalCfg.EnvStr,
		TimelockProposal: proposalCfg.TimelockProposal,
	}, analyzedProposal); err != nil {
		return fmt.Errorf("render analysis output: %w", err)
	}

	if f.output == "" {
		cmd.Println(out.String())
		return nil
	}

	if err := os.WriteFile(f.output, out.Bytes(), 0o600); err != nil {
		return err
	}

	return nil
}

// proposalAnalyzers returns the analyzers to register: the framework defaults,
// then the domain's own. Setting DisableDefaultProposalAnalyzers leaves only the
// domain's own.
func proposalAnalyzers(cfg Config) []proposalanalysisanalyzer.BaseAnalyzer {
	if cfg.DisableDefaultProposalAnalyzers {
		return cfg.ProposalAnalyzers
	}

	return append(addressresolver.Analyzers(), cfg.ProposalAnalyzers...)
}

func registerProposalAnalyzers(engine proposalanalysis.AnalyzerEngine, analyzers []proposalanalysisanalyzer.BaseAnalyzer) error {
	for _, analyzer := range analyzers {
		if err := engine.RegisterAnalyzer(analyzer); err != nil {
			return fmt.Errorf("register proposal analyzer %q: %w", analyzer.ID(), err)
		}
	}

	return nil
}

func registerProposalRenderers(engine proposalanalysis.AnalyzerEngine, renderers []analysisrenderer.Renderer) error {
	for _, renderer := range renderers {
		if err := engine.RegisterRenderer(renderer); err != nil {
			return fmt.Errorf("register proposal renderer %q: %w", renderer.ID(), err)
		}
	}

	return nil
}
