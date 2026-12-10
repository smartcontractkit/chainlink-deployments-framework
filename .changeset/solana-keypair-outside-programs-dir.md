---
"chainlink-deployments-framework": patch
---

fix(solana): write the deployer keypair for the Solana CLI to a private temporary directory instead of the programs directory, so jobs that commit a run's changed files can't commit the deployer's private key
