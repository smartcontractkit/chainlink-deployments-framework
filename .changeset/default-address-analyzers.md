---
"chainlink-deployments-framework": minor
---

feat(proposalanalysis): resolve addresses in proposals to the contract name, version and qualifier in the datastore. The new `addressresolver` analyzers run by default in `analyze-proposal-v2` for every domain. Set `DisableDefaultProposalAnalyzers` in `MCMSConfig` to turn them off.
