# chainlink-deployments-framework

## 0.136.0

### Minor Changes

- [#1247](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1247) [`2b1efd4`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/2b1efd44105a64ccd733befbe81c213f85911d63) Thanks [@amit-momin](https://github.com/amit-momin)! - Added configurable RPC timeout metadata

## 0.135.0

### Minor Changes

- [#1245](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1245) [`7a5f9e1`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/7a5f9e1805045a728118aa1d87b3c95ae65f0469) Thanks [@jadepark-dev](https://github.com/jadepark-dev)! - feat(solana): add validator image and command flag overrides to the Solana CTF chain provider and test environment options. Callers can set a custom image and flags, for example to run Alpenglow validators with 100 ms slots.

## 0.134.3

### Patch Changes

- [#1241](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1241) [`386c759`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/386c75980d4e5b17c5bad3ec0988b686a7b8f6ca) Thanks [@agusaldasoro](https://github.com/agusaldasoro)! - fix(config): retry RPC manifest fetches for about 23s (6 attempts, backoff from 1s capped at 8s) instead of about 1.5s, since the manifest proxy can drop connections for several seconds and the shorter window still failed with `failed to fetch rpc manifest: EOF`

## 0.134.2

### Patch Changes

- [#1239](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1239) [`47fee70`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/47fee7093a0302c4b67ec9928e5d94cde7ed2cef) Thanks [@HelloKashif](https://github.com/HelloKashif)! - fix(config): retry RPC manifest fetches that fail on a dropped connection, a 429 or a 5xx, with exponential backoff, so a transient proxy error no longer fails the whole network load

## 0.134.1

### Patch Changes

- [#1236](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1236) [`87aaf57`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/87aaf57284735088ed318bd7fedce9e510cb5b4f) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(mcms): recover from a panic in a post-proposal hook in `execute-fork` and write the panic message to the report file

- [#1238](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1238) [`6cddee1`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/6cddee1bf626c87b989db75c8586acce3c7428d6) Thanks [@cawthorne](https://github.com/cawthorne)! - fix(solana): write the deployer keypair for the Solana CLI to a private temporary directory instead of the programs directory, so jobs that commit a run's changed files can't commit the deployer's private key

## 0.134.0

### Minor Changes

- [#1234](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1234) [`e488416`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/e4884162082320da82b924b3f61179df82b90ff9) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(proposalanalysis): the address resolver now shows each label next to the address it names, in struct and array values. It also looks up an address on the chain that its entry names, for example through `DestChainSelector`. A warning shows when the address exists only on an unrelated chain.

## 0.133.0

### Minor Changes

- [#1233](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1233) [`f937fea`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f937fea1578f02ad679497c5bcbde09b279cb520) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(proposalanalysis): resolve addresses in proposals to the contract name, version and qualifier in the datastore. The new `addressresolver` analyzers run by default in `analyze-proposal-v2` for every domain. Set `DisableDefaultProposalAnalyzers` in `MCMSConfig` to turn them off.

- [#1231](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1231) [`811e6c0`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/811e6c0a78962c6d952b6cbca826b8f16b66f70f) Thanks [@archseer](https://github.com/archseer)! - feat(proposalanalysis): add annotations about part of a parameter (`NewAnnotationAtPath`), rendered next to that value in the proposal tables

## 0.132.0

### Minor Changes

- [#1229](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1229) [`13f3b4b`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/13f3b4b237a6149744d11e7612c231ffa66dba76) Thanks [@archseer](https://github.com/archseer)! - feat(proposalanalysis): render the proposal analysis markdown as tables with call headings, severity alerts, EVM value and calldata, and Solana account roles, and embed the analysis as JSON for tools such as signing CLIs

## 0.131.0

### Minor Changes

- [#1221](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1221) [`d029156`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/d029156d22848eaf79b51c20fa3c09b217a34740) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat(chain): add balance.Check to warn when a signer's native balance is low

### Patch Changes

- [#1226](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1226) [`3219917`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/32199179e4500961a7dffb55479978e3a65a2b37) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(datastore): skip unchanged address refs when merging a datastore to the catalog

## 0.130.0

### Minor Changes

- [#1166](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1166) [`cd190bd`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/cd190bd606cf707362808c78981852fa26f3ba81) Thanks [@HelloKashif](https://github.com/HelloKashif)! - Add opt-in RPC discovery: set `rpc_manifest_url` (an HTTP(S) URL) in `domain.yaml` and networks with an empty `rpcs:` list are filled from the RPC manifest. YAML-defined RPCs always take precedence, and nothing is fetched when the setting is unset. A network can set `rpcs_mode: append` to keep its own `rpcs` first and add the manifest's provider RPCs after them; the default (`fallback`) uses yaml `rpcs` as-is. Provider RPC URLs are built on the manifest URL's host.

## 0.129.2

### Patch Changes

- [#1219](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1219) [`3b7f14a`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/3b7f14af6721724a285b9ecaa1015f1eadf0560f) Thanks [@DimitriosNaikopoulos](https://github.com/DimitriosNaikopoulos)! - chore: remove context cancelation from state generation and let the runner decide when to cancel

## 0.129.1

### Patch Changes

- [#1217](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1217) [`3fd0d02`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/3fd0d0203d0ed3ddddb22fe15a40a538bdd419ac) Thanks [@archseer](https://github.com/archseer)! - The proposal analyzer now picks the highest version when one address has several datastore refs of the same type, as a contract upgraded in place does (for example Router 1.6.0 and 2.1.0). Before, the ref read last won, so `mcms analyze-proposal-v2` could decode a call with the old version's decoder and fail on instructions only the new version has. The four copies of the address-mapping code in the analyzer now share one function.

## 0.129.0

### Minor Changes

- [#1215](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1215) [`55ce0d2`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/55ce0d203fe00a127eabe7e9e836f9edec068c95) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - The `mcms error-decode-evm` command now gives output that a program can read, and it can run without a domain directory. Use `--format json` to get one JSON object on stdout with the raw and decoded `revert_reason` and `underlying_reason`. Use `--error-file -` to read the error from stdin. Use `--env-build-params` or `MCMS_ENV_BUILD_PARAMS` to build the environment from a BuildParams document, as the analyze and convert commands do.
  
  The command also decodes custom errors that have arguments, for example errors from the CCIP router. Before, it read the first 4 bytes of the arguments as the selector, and it showed a wrong name such as `custom error 0x00000000`.

## 0.128.0

### Minor Changes

- [#1213](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1213) [`f8eb9aa`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f8eb9aa26b10eb42eca00dc73fec63e780f6e92a) Thanks [@archseer](https://github.com/archseer)! - feat(solana): sign with an Ed25519 AWS KMS key when `onchain.solana.use_kms_ed25519` is set

## 0.127.2

### Patch Changes

- [#1209](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1209) [`22faedc`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/22faedcbc7deba39575e3835a50413304614743a) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat: prepare fork tests for execution in Temporal workflows

- [#1211](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1211) [`e2ad868`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/e2ad868bf7c45cf0d7b1c15e8d951c766067d230) Thanks [@agusaldasoro](https://github.com/agusaldasoro)! - fix(solana): wait for the finalized commitment in `Chain.Confirm`, so confirmation no longer times out on clusters that do not report the confirmed commitment level

## 0.127.1

### Patch Changes

- [#1210](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1210) [`5d0e37a`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5d0e37af04b101f4fbf08503edbccf3648d4ddd9) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: increase buffers used in Catalog's gRPC connection to 16MB

- [#1206](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1206) [`b1b2eb9`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/b1b2eb974bf3a641e4fa9198209b94921b94a164) Thanks [@friedemannf](https://github.com/friedemannf)! - Add gRPC dial options to Canton RPC provider.
  Add gRPC health check service client to canton.Participant

## 0.127.0

### Minor Changes

- [#1200](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1200) [`464769a`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/464769a04396c4334f43d3b3d4810838a08b4c07) Thanks [@JohnChangUK](https://github.com/JohnChangUK)! - Callers can now add an Aptos function info lookup with the `analyzer.WithAptosFunctionInfo` proposal context option. The lookup takes a package, module and function name and returns the function info JSON, for example `chainlink-ccip-aptos/bindings.GetFunctionInfo(...).String()`. Lookups run in order before the `chainlink-aptos` bindings, so proposals that call CCIP 2.0 Aptos modules can be decoded. A lookup that returns invalid JSON or no entry for the function is skipped. Calls that still cannot be decoded show as a failed method in the report, as before.

### Patch Changes

- [#1202](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1202) [`c9cfaf3`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c9cfaf38ae56b307eeec364ec4cdc6fd018069c9) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(deps): update Seth to v1.52.0. This version enforces the TLS certificate check for HTTPS RPC connections. To skip the check for a local node, set `SETH_INSECURE_SKIP_VERIFY=true`.

## 0.126.0

### Minor Changes

- [#1199](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1199) [`0228782`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/0228782baa9d0061099c070bd961e212e793d36f) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - The `mcms` command group (`analyze-proposal-v2`, `convert-upf` and the deprecated `analyze-proposal`) can now build its environment from a BuildParams YAML document instead of reading a `domains/<domain>/` directory. Supply it with the `MCMS_ENV_BUILD_PARAMS` environment variable or the `--env-build-params` flag, the same document and names the `mcms` CLI uses. Without either, behavior is unchanged.
  
  Adds the `engine/cld/environment/envparams` package, which resolves the flag and variable, and `Deps.EnvironmentBuilder` and `Deps.Getenv` on the mcms commands.

### Patch Changes

- [#1197](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1197) [`765fdfd`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/765fdfd9970b629939b5f4b9726d17be6c5bb060) Thanks [@friedemannf](https://github.com/friedemannf)! - Bump chainlink-tron and remove gotron-sdk replace directive

## 0.125.0

### Minor Changes

- [#1193](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1193) [`f70c25f`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f70c25f299f59430015e39aca24b82feab6d7331) Thanks [@ecPablo](https://github.com/ecPablo)! - Adds timelock action to proposal analyzers

- [#1196](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1196) [`ded861a`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ded861a7b32b2f0cf9fc9fadad1f670a3f3665f2) Thanks [@ecPablo](https://github.com/ecPablo)! - Adds optional `notifications` routing of MCMS proposal notifications to Slack channels on `BuildParams`

## 0.124.1

### Patch Changes

- [#1191](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1191) [`1d57715`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/1d57715880d585d4d007596881ee074402360eee) Thanks [@giogam](https://github.com/giogam)! - fix(catalog): open a DataAccess stream per request instead of one long-lived stream, keeping a single stream for the duration of a transaction

## 0.124.0

### Minor Changes

- [#1189](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1189) [`a66eed6`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/a66eed6df45cf17174c881458c7033c7e58bb226) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat: minor improvements to EVM fork tests

## 0.123.3

### Patch Changes

- [#1184](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1184) [`724883a`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/724883ac436e894b2dd67c86f021cd4cb64f2813) Thanks [@HelloKashif](https://github.com/HelloKashif)! - Wait for deployed contract code to be visible via `eth_getCode` before returning from `NewDeploy`, to avoid downstream reads racing a lagging RPC backend right after deployment. Tests mocking `evm.Chain.Client` around a deploy now need to stub `CodeAt`.

## 0.123.2

### Patch Changes

- [#1182](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1182) [`710391f`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/710391f9ca8765be8f249b46e2a6455c794ad338) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - improve stellar support

## 0.123.1

### Patch Changes

- [#1180](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1180) [`21057ee`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/21057ee1ea3f5988e421d1e1906bc2e1b0b969e0) Thanks [@karen-stepanyan](https://github.com/karen-stepanyan)! - feat(stellar): Add Stellar MCM proposal analyzer

## 0.123.0

### Minor Changes

- [#1178](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1178) [`e6e2fa6`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/e6e2fa666d809908b22414a864142cdfc4588de3) Thanks [@friedemannf](https://github.com/friedemannf)! - Replace Canton authentication with chainlink-canton/authentication v1.0.0
  Bump chainlink-canton/contracts to v2.1.0

## 0.122.2

### Patch Changes

- [#1165](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1165) [`a5b7465`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/a5b74656ac387f9ecf3bcfca8940c215573a74d0) Thanks [@iljapavlovs](https://github.com/iljapavlovs)! - fix: confirm EVM deploys based on the returned tx instead of the chain type
  
  `DeployContract` skipped confirmation whenever `chain.IsZkSyncVM` was set, which also
  skipped it for EVM-emulator deploys on zkSync chains. Those return a real transaction, so a
  dropped tx was recorded in the address book as if it had landed. Confirmation now keys off
  `ContractDeploy.Tx`, which is nil only for native zkSync deploys.

## 0.122.1

### Patch Changes

- [#1167](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1167) [`587487f`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/587487fced3f8ccabe4c3a3bb114f68187fe3f3d) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - bump ctf/framework to 0.16.8

## 0.122.0

### Minor Changes

- [#1164](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1164) [`48ca2f6`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/48ca2f6b3036bbe6993e66919ecf9636fb5e95e6) Thanks [@karen-stepanyan](https://github.com/karen-stepanyan)! - feat(stellar): add KMS signing logic

- [#1159](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1159) [`684365b`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/684365b2a1a1551f654e2c17c0f9b1258555aa4c) Thanks [@jkongie](https://github.com/jkongie)! - feat!: add environment.Build to build an environment from parameters
  
  BREAKING CHANGE: `catalog.LoadCatalog` now takes a domain key, an
  environment key and a `cfgenv.CatalogConfig` instead of a domain.Domain
  and a *config.Config.

## 0.121.2

### Patch Changes

- [#1161](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1161) [`2004fe6`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/2004fe6b1852854bbcf65d6285981fe987c19b79) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - add an auth token for Sui gRPC

## 0.121.1

### Patch Changes

- [#1158](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1158) [`de066d1`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/de066d1180e446de5300fa944192066751629150) Thanks [@friedemannf](https://github.com/friedemannf)! - Add InteractiveSubmissionServiceClient to canton.Participant

## 0.121.0

### Minor Changes

- [#1153](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1153) [`3e1bcd2`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/3e1bcd2ac1da78743dd9bda5be74a7943bf782d6) Thanks [@ilija42](https://github.com/ilija42)! - fix(mcms): Move stellar signer usee in ChainAccessAdapter to the relayer repo

### Patch Changes

- [#1155](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1155) [`9083d1d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/9083d1dc8a6f001556186c7d352d502886331912) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - add retry logic for fund account endpoint for Sui

- [#1154](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1154) [`89a246e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/89a246ec79c02e4eb62c6643e32c2f2c88a9fc86) Thanks [@stackman27](https://github.com/stackman27)! - fix(canton): update experimental/analyzer to use chainlink-canton's restructured contracts/v2 bindings path, and migrate engine/cld/legacy CLI commands from olekukonko/tablewriter's v0.0.5 API to v1.x so no replace directive is needed

## 0.120.0

### Minor Changes

- [#1150](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1150) [`461a5e2`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/461a5e29664c70ef33ae7d1df4c16ccb8661764b) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(mcms): allow when proposal delay and on-chain minDelay are unset

## 0.119.0

### Minor Changes

- [#1146](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1146) [`5e14f12`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5e14f12ebceda1a37403d551f339424ad38c20cb) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix!: bump ccip-owner-contracts and mcms

### Patch Changes

- [#1144](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1144) [`91a2cfa`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/91a2cfa0855e8966750a0479545afe27755359ae) Thanks [@RensR](https://github.com/RensR)! - fix: stop parameter analyzers panicking on calls with no return values. runState indexed the output parameter slice even when annotating an input, so registering any ParameterAnalyzer crashed proposal analysis for nearly every state-changing call

## 0.118.1

### Patch Changes

- [#1142](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1142) [`08c7ea9`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/08c7ea95d65f623d7c978889ce7f8e4f84fad36d) Thanks [@ecPablo](https://github.com/ecPablo)! - handle evm outputs decoding properly when funcs have return values

- [#1139](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1139) [`ad42cde`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ad42cdea66d34dbad4970b463698e172d4b712a2) Thanks [@giogam](https://github.com/giogam)! - fix: derive catalog gRPC retry policy service name from the proto ServiceDesc so it always matches the generated service name

- [#1141](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1141) [`7e42a8c`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/7e42a8c4f3d275541feb06b239260ef4777036c3) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: use "latest" docker image in stellar chain tests

## 0.118.0

### Minor Changes

- [#1132](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1132) [`1e3c71d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/1e3c71d2889429a72900a1ed1fa40c884e9dc63d) Thanks [@ecPablo](https://github.com/ecPablo)! - Add `CLD_PROJECT_ROOT` env var to override domain folder root resolution, and unify the workspace-root resolution used by durable pipeline input generation onto the domain path helpers.

### Patch Changes

- [#1137](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1137) [`2df1813`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/2df181317158b87f055afc72a58c76c62e8e1153) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: skip fork tests when a network is marked as "zksync"

## 0.117.1

### Patch Changes

- [#1129](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1129) [`b2ec85b`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/b2ec85b52e121ea84e7c490275926624baeaf8e4) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - refactor(changeset): remove SetValidate validation restriction

## 0.117.0

### Minor Changes

- [#1118](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1118) [`9d58336`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/9d5833617a40a027f44f5d876e96ec47b24a574b) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(evm): per-chain gas defaults via network YAML

  Adds `gas_config` to EVM network metadata so domains can set default gas limit and price on the chain deployer at load time, and optionally cap deployer gas and `eth_estimateGas` via `max_tx_gas_limit`.

## 0.116.1

### Patch Changes

- [#1115](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1115) [`6690d94`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/6690d946b335d6b9d0d93e1f8a5aa50f611853d4) Thanks [@ChrisAmora](https://github.com/ChrisAmora)! - Fix domain scaffolding: the generated `cmd/main.go` hardcoded the `chainlink-deployments` repo in its self import while `go.mod` derived the module path from `{{.repo}}`.

## 0.116.0

### Minor Changes

- [#1106](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1106) [`e7fb227`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/e7fb22792ec426167ba1cbed24fcb771f7124eed) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(proposalanalyzer): expose timelock proposal in renderer

- [#1114](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1114) [`db8c279`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/db8c279c3dcbbeecacb24090eb6ba824764e7423) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(pipeline): correct timelock proposal delay from on-chain minDelay during durable-pipeline run

## 0.115.1

### Patch Changes

- [#1107](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1107) [`d33c1aa`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/d33c1aad76bd3cb44da9a6e715748d4a2520299e) Thanks [@simsonraj](https://github.com/simsonraj)! - Overrideable isZkSync via network metadata

## 0.115.0

### Minor Changes

- [#1095](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1095) [`2200387`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/22003878b61a38085f13d31469db23ca611b5670) Thanks [@ecPablo](https://github.com/ecPablo)! - Adds domain binary configuration

## 0.114.6

### Patch Changes

- [#1087](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1087) [`7f86d08`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/7f86d0804c9dc732c9c12deb642234c4810f9d90) Thanks [@RensR](https://github.com/RensR)! - Make `-c` / `-x` optional for `durable-pipeline run` when the input YAML contains exactly one changeset.

- [#1096](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1096) [`969858c`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/969858c2a6010b214bf754cb6382d5bbebf00d1f) Thanks [@ChrisAmora](https://github.com/ChrisAmora)! - Add Ed25519 AWS KMS signing support.

## 0.114.5

### Patch Changes

- [#1085](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1085) [`f1cd2c2`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f1cd2c2e04096ec20293095a757a7daafdea00bf) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - beef up address refs migration CLI

## 0.114.4

### Patch Changes

- [#1078](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1078) [`a5e342b`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/a5e342b8f4e3b5de6d68c32d90878f0b897423b4) Thanks [@dependabot](https://github.com/apps/dependabot)! - fix(offchain/jd): handle Stellar and Canton chain types in ChainTypeToFamily

- [#1086](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1086) [`5aa1489`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5aa14898f4aa9c10a9062f2ccf34510114f0458a) Thanks [@RensR](https://github.com/RensR)! - Sort address refs deterministically before writing address_refs JSON.

## 0.114.3

### Patch Changes

- [#1073](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1073) [`3161d2f`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/3161d2fc7dcc0a3d1acf30bb395d710453f1b0d1) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - upgrade chainlink-sui version

- [#1071](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1071) [`ed7f969`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ed7f9694541bfe1f1ddc23c58f2f246564bc8071) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(changesetoutput): mark Reports field as deprecated

## 0.114.2

### Patch Changes

- [#1062](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1062) [`cb19c70`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/cb19c70ae297063d0ccedc03d57e968d86c2a99a) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix(mcms): fix how the DataStore is loaded in fork tests

## 0.114.1

### Patch Changes

- [#1060](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1060) [`cf9bd17`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/cf9bd17cbc4ba06945edd7ef0a3612cb49c1b70c) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(evm): expose generic helper for gas-boost retries

## 0.114.0

### Minor Changes

- [#1051](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1051) [`f267cfc`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f267cfc059b65b060d805bae8c60244315556721) Thanks [@RensR](https://github.com/RensR)! - feat(cld): enhance support for YAML anchors for pipeline input files

## 0.113.0

### Minor Changes

- [#1057](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1057) [`5d53085`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5d530854294614b12fd24c6f7aab2296bafe5b2d) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(evm): allow gas bumping on contract.NewWrite

## 0.112.0

### Minor Changes

- [#1047](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1047) [`e389ad2`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/e389ad2f0f7e6cd32156fc3f38f616079335685c) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(operation): support gas bumping option for NewDeploy

### Patch Changes

- [#1050](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1050) [`56be0e3`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/56be0e324f86626e18503871bdbe967b682a5162) Thanks [@JohnChangUK](https://github.com/JohnChangUK)! - Bump `mcms` to v0.48.1 to pick up Canton enum encoding dependency updates.

## 0.111.1

### Patch Changes

- [#1045](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1045) [`f6a685f`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f6a685faae3b38f1b4ac016e3990d4ba29f2f28f) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix(fork-tests): don't use AddressBook/DataStore to filter chains

## 0.111.0

### Minor Changes

- [#1041](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1041) [`7ecc2db`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/7ecc2db9c8696a5965a173ce2a1fb2705b03dbca) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(utils): new ExecuteOnChainSequenceAndMerge util

  Execute sequence and merge output into an aggregate OnChainOutput.

### Patch Changes

- [#1040](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1040) [`6eebfec`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/6eebfec8cf3db15c9371cef32f2776bea7f83711) Thanks [@stackman27](https://github.com/stackman27)! - Wire Canton `ReadAsPartyIDs` from CLDF chain metadata through the MCMS chain access adapter.

  Bump `mcms` to pick up Canton participant `ReadAsPartyIDs` support in `sdk/canton`.

- [#1044](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1044) [`f9e7309`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f9e73090be4672dffd192c1359ead5753171c207) Thanks [@giogam](https://github.com/giogam)! - fix(datastore): preserve staged deletes across Merge composition

## 0.110.0

### Minor Changes

- [#797](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/797) [`52ef992`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/52ef992edefe1e43bfd4ce722cca7aaca8943e93) Thanks [@stackman27](https://github.com/stackman27)! - Extend Canton chain authentication with OAuth2 client credentials (CI) and authorization code (local dev) providers, using RFC 8414 metadata discovery aligned with chainlink-canton authentication packages.

- [#1031](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1031) [`ca31efb`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ca31efba19ceb83126e90a325042be5bdbd0f17b) Thanks [@JohnChangUK](https://github.com/JohnChangUK)! - feat(analyzer): implement Canton MCMS proposal analyzer

- [#1027](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1027) [`6a2444f`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/6a2444fc3ae79c23f16ef548f11029b5f02564b2) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(datastore): add FindUniqueRef and FindAndFormatRef query helpers

- [#1021](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1021) [`df502cb`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/df502cb014c275246c7d2880495a43070320f6c7) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(deployment): add OutputBuilder for changeset output and MCMS timelock proposals

- [#1030](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1030) [`f794f9d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f794f9d1d208095416437c3a6f3f0680985accf0) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(changeset): add sequenceutils.NewOnChainChangesetFromSequence for on-chain sequence changesets

### Patch Changes

- [#1033](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1033) [`f2ff7d3`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f2ff7d34c9e8a00293fd3810735743da3b59f971) Thanks [@stackman27](https://github.com/stackman27)! - Accept `ONCHAIN_CANTON_OKTA_*` environment variables as legacy aliases for Canton OAuth config and infer `client_credentials` when OAuth secrets are set without `ONCHAIN_CANTON_AUTH_STRATEGY`.

## 0.109.0

### Minor Changes

- [#1019](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1019) [`428f060`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/428f0600baa985c7e0a418a30d0799c9731bf27e) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(operations): introduce WithSequenceIdempotencyKey

## 0.108.0

### Minor Changes

- [#1016](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1016) [`782a4ec`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/782a4ece0188cca7e88051f51e447e41a1880b3e) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(operations): introduce WithIdempotencyKey

## 0.107.0

### Minor Changes

- [#1003](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1003) [`1893554`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/1893554404e39377c7f746587f41564381848ad0) Thanks [@jkongie](https://github.com/jkongie)! - feat: add `ExecChangeset` function to test runtime

### Patch Changes

- [#1015](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/1015) [`a60e2a9`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/a60e2a9c5a9cbcce03a49794a3ce98406584fae5) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - update ctf and SUI CLI

## 0.106.0

### Minor Changes

- [#964](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/964) [`e26812b`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/e26812b16ea34671db9f464739e09489be760375) Thanks [@DimitriosNaikopoulos](https://github.com/DimitriosNaikopoulos)! - (feat) Support catalog deletes for the datastore

### Patch Changes

- [#988](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/988) [`dcc55b7`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/dcc55b77fe07b6b3ff529e65173cfa3aec9c044e) Thanks [@stackman27](https://github.com/stackman27)! - Update chain metadata handling and analyzer improvements

## 0.105.0

### Minor Changes

- [#986](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/986) [`af2cb57`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/af2cb57d575a6f3338e675fc56f851378327275b) Thanks [@patricios-space](https://github.com/patricios-space)! - Use Metadata.ContractVersion instead of ContractTypeAndVersion

## 0.104.0

### Minor Changes

- [#979](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/979) [`68a7a80`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/68a7a80b6be0bde000aafd435089b994c38a2a23) Thanks [@patricios-space](https://github.com/patricios-space)! - Adopt ContractTypeAndVersion in upf Transaction.Metadata

## 0.103.0

### Minor Changes

- [#983](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/983) [`721c1ce`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/721c1cec87507df8d19ba4c64a1b2be7b609fe7d) Thanks [@ecPablo](https://github.com/ecPablo)! - add TonMCMSChainState type

- [#981](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/981) [`4da8eba`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/4da8eba6ddb0854bb7cddb250d323643c063cc36) Thanks [@patricios-space](https://github.com/patricios-space)! - Bump to Go 1.26.2, update several dependencies, and migrate from `pgx/v4` to `pgx/v5`.

## 0.102.0

### Minor Changes

- [#972](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/972) [`3c4dda3`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/3c4dda332301097e4e6461b2c46ca0fdea528611) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat: run post-proposal hooks even when the timelock execution fails

- [#976](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/976) [`d7e88c6`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/d7e88c6f5761fcced614d6cd8348d2b06870f191) Thanks [@ecPablo](https://github.com/ecPablo)! - add support for named api keys on cre api key secret

### Patch Changes

- [#973](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/973) [`bb15097`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/bb1509743925444a70f8c7c2ccfd44860328c55b) Thanks [@ecPablo](https://github.com/ecPablo)! - remove chainlink-ton/deployment dependency

## 0.101.1

### Patch Changes

- [#970](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/970) [`3dd9f6d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/3dd9f6d3ab4391ded8f1fdcd17778e9df8e46eae) Thanks [@skudasov](https://github.com/skudasov)! - migrate to Moby and new testcontainers-go

## 0.101.0

### Minor Changes

- [#965](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/965) [`75a8bce`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/75a8bcecfefca13619b779874eca2955f54545cc) Thanks [@ecPablo](https://github.com/ecPablo)! - Port new TON config to `propose.go`

## 0.100.0

### Minor Changes

- [#961](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/961) [`2bb6275`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/2bb6275da0f4d270c33527e276c51a5cb787d7f0) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix incorrect package name for contracts/mcms

- [#954](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/954) [`d0d1079`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/d0d1079692fd969f81031c5cd5db0ad1bac0c53c) Thanks [@DimitriosNaikopoulos](https://github.com/DimitriosNaikopoulos)! - (feat) Support in memory catalog deletes and save keys for later deleting them from the catalog

- [#959](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/959) [`4c845fb`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/4c845fbda91add525c03da2e7d362a1c83aff3a6) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat: add DataStore and BlockChains to HookEnv type

## 0.99.0

### Minor Changes

- [#958](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/958) [`190d67e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/190d67e026aecc9b486a23b3a6dc286de19006c0) Thanks [@ChrisAmora](https://github.com/ChrisAmora)! - port TimelockConfig to MCMS proposalutils

- [#942](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/942) [`1bd6d2d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/1bd6d2d5dceaca3aa09eaad203b4ffd0a708d79a) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat(mcms/analyzer): add Solana native programs to registry

## 0.98.0

### Minor Changes

- [#948](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/948) [`ebfd4ae`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ebfd4ae55dc58ca94f828ca9ea4d77a6f6704ac9) Thanks [@ecPablo](https://github.com/ecPablo)! - port link token types

## 0.97.0

### Minor Changes

- [#925](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/925) [`bd71875`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/bd71875f974bdf567807e5d1ac93671a93044555) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(operations-api): introduce `WithForceExecute` and new `ExecuteOperationN` options

  ### Migration: `ExecuteOperationN`

  **Signature**

  - Before: `ExecuteOperationN(..., opts ...ExecuteOption[IN, DEP])`
  - After: `ExecuteOperationN(..., opts ...ExecuteOperationNOption[IN, DEP])`

### Patch Changes

- [#946](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/946) [`beb1bcc`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/beb1bcca36d0256009d50e17d7b7498348b97fef) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - bump packages to address security vuln

- [#944](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/944) [`cb237fb`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/cb237fb42e0c3865a3074580d6eed1dab3e158c1) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - update ctf version to include updated sui default image

## 0.96.0

### Minor Changes

- [#941](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/941) [`7fec47c`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/7fec47ca4acb434e5e70092ff1702331ca62771b) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - chore: use remote chains selectors

## 0.95.2

### Patch Changes

- [#939](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/939) [`18b00e6`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/18b00e692520feabc26f3bf4a1e60c406a7a7a82) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - refactor(cld): remove archived changeset registry entries

- [#933](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/933) [`1313ab2`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/1313ab22026d448155e6c64763f4b24092a32ea5) Thanks [@ajaskolski](https://github.com/ajaskolski)! - fix: blockscout should show raw error on contract verification

## 0.95.1

### Patch Changes

- [#929](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/929) [`9d78329`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/9d7832998908ae575d658e15e154b92fac29be64) Thanks [@Fletch153](https://github.com/Fletch153)! - Bump chainlink-testing-framework/framework to pick up the Sui/Aptos CTF provider cwd-tar-race fix (upstream smartcontractkit/chainlink-testing-framework#2519). Resolves intermittent `archive/tar: write too long` flakes in `Test_CTFChainProvider_Initialize` for the Sui and Aptos providers.

- [#938](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/938) [`9565eff`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/9565effdc96e2349a037ecf3cfcd25cceb5c2b48) Thanks [@AnieeG](https://github.com/AnieeG)! - Fix/update anvil startup to use offical anvil image, adding --no-storage-caching option to start up

## 0.95.0

### Minor Changes

- [#928](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/928) [`2b4b616`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/2b4b61682ae0fe49209527edccb592772a5bdd2c) Thanks [@ecPablo](https://github.com/ecPablo)! - add contract binding types to proposalutils

- [#923](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/923) [`54f8ccb`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/54f8ccb486d027e83cb14d47bdce70f2c7c536e2) Thanks [@ecPablo](https://github.com/ecPablo)! - port proposalutils helpers from engine/cld/mcms/proposalutils/ so they are part of the framework

### Patch Changes

- [#924](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/924) [`062a409`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/062a409d5953a9f0e395ecaadd401fb2e119d0b4) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: populate Config attribute in hook params

## 0.94.1

### Patch Changes

- [#919](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/919) [`267e083`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/267e0832565028ccbc97e96e7a947cd61c26cbfb) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: use "changeset uuids" to associate proposal operations and changesets

## 0.94.0

### Minor Changes

- [#906](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/906) [`18c4387`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/18c43878dde904ab231663c6d4115e8ae3daba52) Thanks [@ecPablo](https://github.com/ecPablo)! - Add workflow.yaml, project.yaml, and context.yaml generation helpers for CRE CLI runner

## 0.93.1

### Patch Changes

- [#878](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/878) [`96b99d6`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/96b99d68d27b1fcb75983ef7addc3be6576debbb) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat: add post-proposal-execution hooks

- [#911](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/911) [`5c68f8d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5c68f8dfafe661c7fe29533f530f028879385672) Thanks [@friedemannf](https://github.com/friedemannf)! - Bump chainlink-testing-framework to v0.15.13

## 0.93.0

### Minor Changes

- [#896](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/896) [`0f6bdb1`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/0f6bdb1d6636a474727e298f77ca709669ab0086) Thanks [@ecPablo](https://github.com/ecPablo)! - add wrapper object for CRE to allow CLI and Go API implementations to coexist

### Patch Changes

- [#898](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/898) [`59b7400`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/59b74000cadd72d311c44cbb38b7623cbca4208e) Thanks [@ecPablo](https://github.com/ecPablo)! - remove hmac keys in favor of api key for cre

- [#902](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/902) [`aba964b`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/aba964b14498ac7b0ccd1ad45ff571025a7a7d80) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(input): remove handling of object format

  Object format for input YAML is no longer supported; only array format is supported.

- [#894](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/894) [`4a9a5cc`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/4a9a5cc9b32a72614ca3d012124e75bb02f1c7aa) Thanks [@ajaskolski](https://github.com/ajaskolski)! - refactor: verification modular cmd use network cfg from cld

- [#889](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/889) [`aa6fdfd`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/aa6fdfdbd37c1534beb248f5d878245d658a3f81) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(mcms): render proposal parameters in collapsible code blocks

## 0.92.0

### Minor Changes

- [#892](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/892) [`1745660`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/17456607061640f6a921d54b5fb764a55e3a80c6) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(cld)!: remove Archive() method from RegistryProvider interface

  Migration guide:

  - Remove Archive() method from RegistryProvider interface implementations

## 0.91.0

### Minor Changes

- [#877](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/877) [`540ea5e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/540ea5ed95f897f63ce892b4f2a2d650f43025bf) Thanks [@ecPablo](https://github.com/ecPablo)! - Add CRE CLI runner object.

- [#884](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/884) [`74837dc`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/74837dccc8f321af2403a19ae4a86bd7b0e82399) Thanks [@ecPablo](https://github.com/ecPablo)! - add wasm and config resolution types for cre workflows

### Patch Changes

- [#891](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/891) [`7b39baf`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/7b39baf248934d448161aca0a28f259c64ecf67e) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - chore: enable preset admin accounts in the evm simulated provider

## 0.90.1

### Patch Changes

- [#880](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/880) [`95463e8`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/95463e8d8f97178441471378e1b5595f8a454c02) Thanks [@ajaskolski](https://github.com/ajaskolski)! - refactor: clears delegation usage for modular cmds

## 0.90.0

### Minor Changes

- [#874](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/874) [`89964c0`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/89964c0bb856972b8f77dfcd2bbf7afa724c56e8) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(engine/test): support executing registered changesets from a YAML file at test runtime

## 0.89.0

### Minor Changes

- [#876](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/876) [`5d69a79`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5d69a798f22b4b544e2df61c0a6cff0e30f90b7a) Thanks [@ajaskolski](https://github.com/ajaskolski)! - feat: add additional verifiers to evm cmd

- [#870](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/870) [`c8456cb`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c8456cbc6982c9cd6afaa135a89e517ca97134d2) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - refactor(cld/runtime): export input yaml parsing functions from pipeline/input package

## 0.88.1

### Patch Changes

- [#858](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/858) [`b05a8f2`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/b05a8f2c279335e655d359be011804e5b56c9e80) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(mcms/analyzer/renderer): inline complex parameter values in markdown

- [#853](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/853) [`7b0467c`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/7b0467c5db46e3ad52ef75d3f6271dbb750ec7dc) Thanks [@finleydecker](https://github.com/finleydecker)! - fix: make RPC health check timeout configurable

## 0.88.0

### Minor Changes

- [#861](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/861) [`ec0bb20`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ec0bb205e98139cae0dc8a9faea5f74c3581ba54) Thanks [@ecPablo](https://github.com/ecPablo)! - add CRE configuration fields to domain config

## 0.87.0

### Minor Changes

- [#835](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/835) [`3f8ba39`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/3f8ba393ef2204ebb66db1ebcc054d2fcfaf3f42) Thanks [@giogam](https://github.com/giogam)! - feat(state): add --datastore flag (file|catalog) for state generate; defaults to domain.yaml when unset

## 0.86.3

### Patch Changes

- [#850](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/850) [`71cae14`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/71cae14da078d48c7e84505bb371460319facd37) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - chore: replace converters builder with chainwrappers helper in mcms cmds

- [#848](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/848) [`6938f6d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/6938f6d308d219265d80997ef93d532f81f5a180) Thanks [@ecPablo](https://github.com/ecPablo)! - fix error decoding and skip zksync chains

## 0.86.2

### Patch Changes

- [#851](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/851) [`98b91fb`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/98b91fbe957be50515d373f9ed60d1e57e784237) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix: preserve json number accuracy on marshal and unmarshal

- [#847](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/847) [`fa1639e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/fa1639e74a340818933a3d3e292d5532c363e6c5) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - chore: use mcms chainwrappers helpers

## 0.86.1

### Patch Changes

- [#844](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/844) [`97cef23`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/97cef2341a5e3b80c0847046ca72950e60f72fb6) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat: add signer methods to mcms adapters

## 0.86.0

### Minor Changes

- [#826](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/826) [`bc7e435`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/bc7e435710fc04f35f7a5600b3cda70bfc3c6d74) Thanks [@ajaskolski](https://github.com/ajaskolski)! - feat: extract from cld ccip and make domain agnostic verification cmd for contracts

### Patch Changes

- [#836](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/836) [`27021a9`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/27021a9111e43ef5ebc4a1297324c48aef61cce6) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - update aptos mcms to also handle curse mcms

## 0.85.1

### Patch Changes

- [#831](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/831) [`5db3a2d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5db3a2d6048db7968089864f50f9d67b6e2eddb3) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - read bot token from SLACK_BOT_TOKEN env var for slack hook

## 0.85.0

### Minor Changes

- [#816](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/816) [`2af08f1`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/2af08f1ee22db5211693833c2b8861f42390b7a4) Thanks [@friedemannf](https://github.com/friedemannf)! - Add InternalEndpoints to Canton Chain
  Bump CTF to v0.15.0

- [#813](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/813) [`a415992`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/a415992e6000a3e4d46ad8521cbe2e26cb13a16f) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Add Slack notification hooks (Notify and Result) in new engine/cld/hooks/slack package

## 0.84.0

### Minor Changes

- [#780](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/780) [`a06e7ee`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/a06e7ee2e8bdcb95094c3f75ae6b1605fc805093) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Add pre/post changeset execution hook types and executeHook helper

- [#801](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/801) [`7313881`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/73138818b6913d380523788259e98f83d490020b) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Add global hook registration to ChangesetsRegistry

- [#800](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/800) [`30b67b6`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/30b67b6e6c758899781651aecbe69fe33fbcf67d) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(mcms): new analyze-proposal-v2 command

- [#805](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/805) [`182fb35`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/182fb350ecdc4a72d700752e97eaeb2948e7aa66) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Wire hook execution into ChangesetsRegistry.Apply() with global and per-changeset pre/post hooks

- [#796](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/796) [`ed1a889`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ed1a88961c1676ba07be9cf43a1b5e37dc5ecdbd) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Add per-changeset hook registration via WithPreHooks/WithPostHooks fluent API

### Patch Changes

- [#806](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/806) [`c3f5598`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c3f55983528fd277728c27107ce171489e9f6bc4) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Add unit tests for hook types, ExecuteHook helper, and fluent API hook integration

- [#808](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/808) [`f4843cd`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f4843cd4c95ba31eb3b30957b37d122aa8d88e83) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Add integration tests for full hook lifecycle through the registry provider pattern

- [#811](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/811) [`64d0d13`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/64d0d13960976b7b5e424d0525bde925efcb9686) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(cli): correct template-input YAML indentation for map slice structs

## 0.83.0

### Minor Changes

- [#783](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/783) [`a13109f`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/a13109f4b3f10675b79846298857877fb78b1e58) Thanks [@stackman27](https://github.com/stackman27)! - feat: add Canton chain support for CLD engine and chainlink-deployments

  Add Canton as a supported chain so it can be loaded from the chainlink-deployments repo via the CLD engine.

  - **Config**: `CantonConfig` with `JWTToken`, env binding `ONCHAIN_CANTON_JWT_TOKEN`, and `CantonMetadata` for network participant config
  - **Chain loader**: Canton RPC chain loader in `engine/cld/chains`; loads from network metadata + JWT secret
  - **MCMS adapter**: `CantonChains()` on `ChainsFetcher` and `CantonChain(selector)` on `ChainAccessAdapter`
  - **Tests**: Config env tests and optional YAML test data updated for Canton; MCMS adapter tests for Canton chain access

  Existing RPC and CTF Canton providers in `chain/canton/provider` are unchanged; they are now wired into the engine and MCMS adapter.

## 0.82.3

### Patch Changes

- [#790](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/790) [`a50026f`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/a50026fee89624fc6563ff867b1d114a62f31e21) Thanks [@ecPablo](https://github.com/ecPablo)! - bump mcms lib to v0.36.3

## 0.82.2

### Patch Changes

- [#787](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/787) [`ee3889f`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ee3889fcdbab5fe54dfec46b0341012b91e278d2) Thanks [@friedemannf](https://github.com/friedemannf)! - Bump chainlink-testing-framework to v0.14.7

## 0.82.1

### Patch Changes

- [#779](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/779) [`139427a`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/139427a6a4d656fd7e26656e9d38007c435826ba) Thanks [@ecPablo](https://github.com/ecPablo)! - fix convert UPF to support all non evm chain families in getProposalSigners

## 0.82.0

### Minor Changes

- [#761](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/761) [`3f9ccf1`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/3f9ccf1aba64ed74cb742f392061e5d6cd941dc5) Thanks [@krebernisak](https://github.com/krebernisak)! - Changed TON chain client type, use retry strategy

### Patch Changes

- [#758](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/758) [`b35d411`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/b35d411da4d0276113e1a4e5da9a75f881589ea8) Thanks [@jkongie](https://github.com/jkongie)! - Bump `go-ethereum` to v1.17.0

## 0.81.2

### Patch Changes

- [#748](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/748) [`3fdcce9`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/3fdcce9373b8f1007ee8dc34b8b32a7778826700) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(mcms): updated proposal decoder to include contract version and contract type

- [#757](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/757) [`7d0d5bf`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/7d0d5bf2014a1e5ab30f71b658a7f8733b569a57) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - chore: bump mcms to v0.36.1 and chain-selectors to v1.0.97

- [#746](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/746) [`05dfc74`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/05dfc74d70014e5a66aa17af5dc2d01cb3602cbb) Thanks [@ecPablo](https://github.com/ecPablo)! - fix fork tests so that deployer keys for the forked chain are replaced with the anvil keys

## 0.81.1

### Patch Changes

- [#752](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/752) [`e07d0ff`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/e07d0ffb55c4f852178e6231621dd70a1ce82196) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(engine): support big int in changeset

## 0.81.0

### Minor Changes

- [#737](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/737) [`e839073`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/e83907322b13d9d57d3af9d28dcc0f1c5fdf101f) Thanks [@friedemannf](https://github.com/friedemannf)! - feat(chain): update Canton support to support clients and authentication

  - Add gRPC service clients to Canton chain output
  - Add UserID and PartyID to Canton chain output
  - Remove JWTProvider and replace with oauth2.TokenSource for authentication

## 0.80.2

### Patch Changes

- [#738](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/738) [`812cae8`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/812cae863419ae45fb61065febcafe025de28713) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(operations): preserve numeric precision in typeReport

## 0.80.1

### Patch Changes

- [#719](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/719) [`f4aad62`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f4aad622da5542df6077e079fa80c6bef96b6db9) Thanks [@ajaskolski](https://github.com/ajaskolski)! - refactor(modular-cmds): create addressbook modular command and delegate legacy one to it

- [#730](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/730) [`c6b6eae`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c6b6eaee11979342afa0514d83bfbf61630cb8a8) Thanks [@krebernisak](https://github.com/krebernisak)! - Bump github.com/smartcontractkit/chainlink-ton@83535910e2c0 and use bounded trace to confirm tx

- [#728](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/728) [`3a7f8d0`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/3a7f8d006d32cd6bc93f84ec563ffee4cf53b744) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - chore: bump CTF to v0.14.0

- [#716](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/716) [`8c0cc40`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/8c0cc40200a596209a6fb96034e70e0f355c29d1) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Migration reference fix

- [#714](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/714) [`c4522c1`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c4522c10051901509e13ad376c7a6b84eee9e4f1) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - add Stellar support for mcms adapters, RPC provider, chain config, and blockchain

- [#723](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/723) [`9e501d5`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/9e501d5aba4951ddc0ca4f5223183324bc00641b) Thanks [@RodrigoAD](https://github.com/RodrigoAD)! - Fix sui timelock decoder

- [#725](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/725) [`8ce7726`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/8ce7726f079e004179499c2ec2c507aaf22b41a9) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - add a ctf provider for Stellar

- [#729](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/729) [`901ba0b`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/901ba0ba050f7bef7e980e0276bafe325eb57172) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - chore: bump chain-selectors to v1.0.96

- [#720](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/720) [`b296b7d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/b296b7df28a63cb47172c5f9646b7596e7d4324c) Thanks [@krebernisak](https://github.com/krebernisak)! - Revert chainlink-ccip/chains/solana to 85accaf3d28d (availabel contract release)

- [#733](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/733) [`9fcb21e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/9fcb21e1b796d651f549433227d8f301cc970e03) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - chore: bump mcms to v0.36.0

## 0.80.0

### Minor Changes

- [#713](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/713) [`643bbb7`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/643bbb7a5399676c7464016865da838f12568820) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - refactor: update stale migration terminology to changeset

  Replace legacy "migration" terminology with "changeset" throughout
  comments, variable names, and error messages for consistency with
  durable pipelines.

  Changes include:

  - Rename function params: loadMigration → loadChangesets
  - Rename variables: migDirPath → dirPath, migration → registry
  - Rename test mocks: mockMigrationDS → mockSourceDS
  - Update doc comments and error messages
  - Remove dead commented-out migration test code

### Patch Changes

- [#707](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/707) [`52eb9f5`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/52eb9f5c03669ec1dd3f5ed47a91e88580e2d42a) Thanks [@patricios-space](https://github.com/patricios-space)! - bump chainlink-ton and mcms to bring latest version that uses new exit code interface

- [#705](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/705) [`50640db`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/50640db4e54fc2db5ba3f3c85a1972a39bb43a4e) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - remove migration archive functionality

- [#709](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/709) [`461acc5`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/461acc5d01dce2746612f4257351fffeb4fd4388) Thanks [@ajaskolski](https://github.com/ajaskolski)! - refactor: adds modular cmd for datastore

- [#715](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/715) [`124dfef`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/124dfefcbdab4560180576f43a7188c5825880b8) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - chore: add ton to mcms chain access adapter

- [#712](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/712) [`3584647`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/3584647f6d4beb977e1d2a6be329b2a5002d6603) Thanks [@ecPablo](https://github.com/ecPablo)! - reduce log level of skipping chains logs from WARN to INFO

- [#710](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/710) [`3c33586`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/3c335869163771fb1888c0fc96840b1dc6de94f2) Thanks [@ecPablo](https://github.com/ecPablo)! - fix nil values handling during upf yaml marshalling

- [#708](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/708) [`d357cb6`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/d357cb66da774a6ce3c4cbff6e5455ffa28cf517) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: run health check and try multiple RPCs in fork tests

- [#711](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/711) [`a72317e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/a72317e5f6cc0e9c7fe50e027dfbd73602fd653b) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Rename all "Migration" terminology in domain layer methods to
  "Changeset" for consistency with durable pipelines terminology.

  EnvDir:

  - MergeMigrationDataStore -> MergeChangesetDataStore
  - MergeMigrationDataStoreCatalog -> MergeChangesetDataStoreCatalog
  - MergeMigrationAddressBook -> MergeChangesetAddressBook
  - RemoveMigrationAddressBook -> RemoveChangesetAddressBook

  ArtifactsDir:

  - MigrationDirPath -> ChangesetDirPath
  - CreateMigrationDir -> CreateChangesetDir
  - RemoveMigrationDir -> RemoveChangesetDir
  - MigrationDirExists -> ChangesetDirExists
  - MigrationOperationsReportsFileExists -> ChangesetOperationsReportsFileExists
  - LoadAddressBookByMigrationKey -> LoadAddressBookByChangesetKey
  - LoadDataStoreByMigrationKey -> LoadDataStoreByChangesetKey

  Internal helpers:

  - loadDataStoreByMigrationKey -> loadDataStoreByChangesetKey
  - loadAddressBookByMigrationKey -> loadAddressBookByChangesetKey

  Parameter renames: migKey/migkey -> csKey

  BREAKING CHANGE: All public domain layer methods with "Migration" in
  their name have been renamed to use "Changeset" instead. Update all
  callers to use the new method names.

## 0.79.0

### Minor Changes

- [#629](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/629) [`ff9bb14`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ff9bb14c5ed31ad86470b7ddb085ab6a3292c5da) Thanks [@huangzhen1997](https://github.com/huangzhen1997)! - Adds TON blockchain analyzer support

- [#704](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/704) [`d4a24a9`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/d4a24a9fff8c3894eca94521dd2c9ad487b75bd2) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - - Removed legacy migration CLI commands that have been superseded by durable pipelines:

  - `migration run` - Use `durable-pipeline run` instead
  - `migration list` - Use `durable-pipeline list` instead
  - `migration latest` - No longer supported
  - `migration address-book` - Use top-level `address-book` command instead
  - `migration datastore` - Use top-level `datastore` command instead

  - Removed the following files:
    - `engine/cld/legacy/cli/commands/migration.go`
    - `engine/cld/legacy/cli/commands/migration_test.go`
    - `engine/cld/legacy/cli/commands/migration_helper.go`

- [#701](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/701) [`78d475f`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/78d475feb2a4f9de969cfa283fd514df272a1166) Thanks [@krebernisak](https://github.com/krebernisak)! - Add TON chain.Confirm fn

## 0.78.0

### Minor Changes

- [#695](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/695) [`36b8a3d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/36b8a3de5b4718fd9239c8b550c148b793c1a200) Thanks [@jkongie](https://github.com/jkongie)! - Adds methods to determine the network type of a Chain

  - `chain.NetworkType()` - Returns the network type determined by delegating to the `chain-selectors` package
  - `chain.IsNetworkType(chainsel.NetworkTypeMainnet)` - Returns a boolean if the network type matches

### Patch Changes

- [#694](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/694) [`b00e038`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/b00e038c1f196308b7df363427ac93efe2ec5c54) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(engine/test): support multiple mcms deployments

  Fix MCMS test helpers to support multiple deployments on same chain

  This resolves an issue where MCMS test helpers failed when multiple MCMS
  instances were deployed on the same chain, causing "multiple CallProxy
  addresses found in datastore" errors.

## 0.77.0

### Minor Changes

- [#683](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/683) [`324fe82`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/324fe82d8a9a21b289801ee4bf5d83a7718a8d55) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Add top-level address-book and datastore CLI commands

### Patch Changes

- [#693](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/693) [`8bd9ada`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/8bd9ada1b84f30e3443acc8a2a80b0cde9bf393c) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Add legacy env var support for TON

## 0.76.1

### Patch Changes

- [#686](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/686) [`1c0ef79`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/1c0ef79a820f2f15f67917073230914cde13a46a) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(network): stop loading all yamls in .config

- [#687](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/687) [`4f51470`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/4f5147096fe6eb583225637a20987ffec0f07820) Thanks [@friedemannf](https://github.com/friedemannf)! - Bump CTF to v0.13.9

## 0.76.0

### Minor Changes

- [#682](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/682) [`66c13fc`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/66c13fce85df13a41edd8fff5875a3f771e38fed) Thanks [@jkongie](https://github.com/jkongie)! - Bumps the go version to 1.25.5 in the scaffolded `go.mod`

- [#681](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/681) [`c83e6ba`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c83e6ba1e8275285215d4555e3f4a9e77aaa68d5) Thanks [@pavel-raykov](https://github.com/pavel-raykov)! - [CRE-491] Bump ccip deps.

- [#673](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/673) [`70e4478`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/70e4478e137a02da802bf77b324fefd26b101d47) Thanks [@friedemannf](https://github.com/friedemannf)! - feat: add Canton support

  Adds a Canton RPC and CTF provider implementation
  Adds a Canton JWT Provider interface as well as a StaticJWTProvider implementation to be used with non-expiring JWTs

### Patch Changes

- [#674](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/674) [`2f6f512`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/2f6f512566f86e9eed502f1f4991844bf397a0fb) Thanks [@jadepark-dev](https://github.com/jadepark-dev)! - add optional port field in ton ctf provider

## 0.75.1

### Patch Changes

- [#675](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/675) [`595b463`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/595b463ebb1834a97f99cf2c7559f0a0d0f09f28) Thanks [@ajaskolski](https://github.com/ajaskolski)! - fix(migration):include configuration check for datastore type all

## 0.75.0

### Minor Changes

- [#670](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/670) [`0a320ef`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/0a320efc8afe4d52f6569b46ac81aa95ba7a14e4) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(engine): allow configuration for SUI chain in test engine

### Patch Changes

- [#668](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/668) [`ff9c85a`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ff9c85a1c09ec9ba78e3073758e64502381e7a58) Thanks [@jkongie](https://github.com/jkongie)! - Bump `go-ethereum` to v1.16.8

## 0.74.3

### Patch Changes

- [#660](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/660) [`a8928d5`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/a8928d583390d89d496eb20269ca949bb55a59db) Thanks [@ecPablo](https://github.com/ecPablo)! - fix: avoid loading proposal ctx if the provider is nil
  chore: add deprecation warning to mcmsv2 commands

- [#666](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/666) [`d5bcb7c`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/d5bcb7cdf936230ddfa5f1cbff7774b3e4864ea5) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(jd): remove wsrpc from error message

- [#655](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/655) [`3791c84`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/3791c84cfd90e75e3b60261750e982ea5ac1a22d) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat: log from, to and raw data in forktests

- [#658](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/658) [`504cfaa`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/504cfaa183399c6d86ee4b36d71239518322c8f3) Thanks [@ecPablo](https://github.com/ecPablo)! - fix proposal analyzer render issues with array details

## 0.74.2

### Patch Changes

- [#656](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/656) [`bdf4104`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/bdf410480189a3d2e568478d61c57b7bc45d1b5a) Thanks [@friedemannf](https://github.com/friedemannf)! - Bump CTF to v0.12.6

## 0.74.1

### Patch Changes

- [#653](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/653) [`173d35e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/173d35ed67760c432bbd4d9886b28089be05aa4f) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(jd): keep wsrpc field as storage

  Looks like WSRPC field cant be removed completely for now as Chainlink repo uses WSRPC field of the JDConfig as temporary storage for lookup later, it requires a refactor on the Chainlink side to address this, in the mean time to unblock the removal of wsrpc in the CLD, we temporary restore the storage functionality of the field.

## 0.74.0

### Minor Changes

- [#643](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/643) [`ade5b2c`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ade5b2cc3ed79cd28903da8a7c9e507db977a479) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(JD): remove WSRPC field from JDConfig

  The WSRPC in JDConfig was never needed as it was never used. Only GRPC field is needed.

### Patch Changes

- [#649](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/649) [`fea4ff3`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/fea4ff3d632cb2ec0f5affeb61a13240c8a0736e) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(JD): restore WSRPC field to help with graceful migration in chainlink repo and CLD repo

## 0.73.0

### Minor Changes

- [#647](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/647) [`e76e685`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/e76e685b8885108f6de1cd2e1d0aed9aa238a2d4) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(jd): new mapper function for chain family

  Maps JD proto ChainType to the chain selector family string

- [#637](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/637) [`fba3c78`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/fba3c78eee1ace74883373a114e202dc65ca7063) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(operations): introduce RegisterOperationRelaxed

### Patch Changes

- [#639](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/639) [`724f6f9`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/724f6f9d9d38a534c4b6ca386db506c3b4ec1fc6) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(pipeline): remove support for object format for payload in input yaml file

## 0.72.0

### Minor Changes

- [#633](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/633) [`006c70a`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/006c70afd9aa8fd5f6e7cb66bea41740e5f0d9b2) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat(mcms): fetch pipeline PR data before decoding a proposal

### Patch Changes

- [#634](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/634) [`143bdc3`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/143bdc3f1cc3fe707b6427cc64d8fc447812c4e2) Thanks [@DimitriosNaikopoulos](https://github.com/DimitriosNaikopoulos)! - patch: update rpc regex for anvil to include tailscale urls

- [#630](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/630) [`f0ede8e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f0ede8ef3fb91f4cdec1c2061ae478093314c84f) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix(mcms): use proposalContextProvider in mcmsv2's get-op-count and is-timelock-done commands

## 0.71.4

### Patch Changes

- [#625](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/625) [`ea28b23`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ea28b239855994124c1b44a7fe3073fee364cb82) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(catalog): load from catalog when mode is all

## 0.71.3

### Patch Changes

- [#620](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/620) [`ac4ad05`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ac4ad054866ef21d77ac457fa0bc1b4606621ba7) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix(mcms): re-fetch mcm opCount on "txNonce too large" error

## 0.71.2

### Patch Changes

- [#618](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/618) [`e67e1e0`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/e67e1e0a1ae228445a2534d61035623b29aa5426) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: abort execute-chain if an operation fails due to txNonce too large

## 0.71.1

### Patch Changes

- [#615](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/615) [`8045d1f`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/8045d1f47dd99c4d7cc5fba253c2ea5aeab4ac6a) Thanks [@jkongie](https://github.com/jkongie)! - Bump `golang.org/x/crypto` to v0.45.0

- [#616](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/616) [`4430663`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/4430663c1c2e93bbb88ff74f26edb5de42405946) Thanks [@jkongie](https://github.com/jkongie)! - Override `js-yaml` to use version v3.14.2

## 0.71.0

### Minor Changes

- [#604](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/604) [`c0b7401`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c0b740129be9c1c5f20f38899a7afd154dc75eed) Thanks [@ecPablo](https://github.com/ecPablo)! - add error decode command

## 0.70.0

### Minor Changes

- [#605](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/605) [`49d9309`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/49d9309e2d629466172547a13ec3f0bb066ac024) Thanks [@jadepark-dev](https://github.com/jadepark-dev)! - add TON container with config option

### Patch Changes

- [#607](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/607) [`b56241c`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/b56241c94059bba6f1074ba1a2ccc2b7cb2eb5a3) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix: allow empty payload field in input file

## 0.69.0

### Minor Changes

- [#600](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/600) [`bf1ed32`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/bf1ed32d94eb4e5d600b114b992098bafd09983b) Thanks [@jkongie](https://github.com/jkongie)! - Adds a new load option `WithChains` for loading the test engine environment

  This option is useful if you want to manually construct and configure chains before adding
  them to the environment instead of using the existing predefined chain loader options.

## 0.68.2

### Patch Changes

- [#588](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/588) [`d1febae`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/d1febae4f3ac585643b4e42c38ac0bed0b05f7e8) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix(mcms): make proposalContextProvider a required param of BuildMCMSv2Cmd

- [#595](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/595) [`95f96d9`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/95f96d9b2cd55a6fbbadd0728f2dd072d6fb88c2) Thanks [@finleydecker](https://github.com/finleydecker)! - Added -eth flag to the evm nodes fund command. Example: users can now use "-eth 10" to fund nodes up to 10 eth. Also added a new line separator to the current balance log to improve readability.

- [#594](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/594) [`5936b3b`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5936b3b6c1bde3f9b4ec9ed85e0adfe8b3fd84e4) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix(mcms): improve error handling in confirmTransaction

## 0.68.1

### Patch Changes

- [#596](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/596) [`2d45dcc`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/2d45dccaa26f3d88654c018f4c88398f6e15b893) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix: set sui default image to mysten/sui-tools:devnet-v1.61.0

- [#598](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/598) [`c38ded5`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c38ded56a3edeab59e780ea6c390b0d1680d3a32) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - fix(engine/test): default SUI image to CTF Provider

## 0.68.0

### Minor Changes

- [#586](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/586) [`f3a2a36`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f3a2a36fa860430ae86bfe692824205c36b9200c) Thanks [@jkongie](https://github.com/jkongie)! - Updates Test Engine Sui container to use a specific devnet image and generate different deploy keys for each container

### Patch Changes

- [#585](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/585) [`7760d13`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/7760d1301f777545f8bbe5a86eb4200d8a34e26c) Thanks [@jadepark-dev](https://github.com/jadepark-dev)! - Clean up TON CTF Provider, update test infra methods

## 0.67.0

### Minor Changes

- [#573](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/573) [`f7a31c2`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f7a31c2b79a846f36b4b6116222c5498b5b3742f) Thanks [@DimitriosNaikopoulos](https://github.com/DimitriosNaikopoulos)! - add grpc keepalive, retries and connection closure functionality

- [#580](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/580) [`0baab99`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/0baab9933ad267632f44ef0ec928cfb25b50481e) Thanks [@jadepark-dev](https://github.com/jadepark-dev)! - expose TON CTF configs to caller

- [#577](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/577) [`a1074b1`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/a1074b15fe62936ebd4b19e2941cc9a144416c1d) Thanks [@jkongie](https://github.com/jkongie)! - Updates `go-ethereum` to v1.16.7

- [#579](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/579) [`5d15395`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5d153955f7b8b48f8f36d1585eda337940aaff01) Thanks [@giogam](https://github.com/giogam)! - feat: adds 'all' datastore config option

## 0.66.1

### Patch Changes

- [#574](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/574) [`2077cd6`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/2077cd61f5f18d6d9c5c009d30394b4269d1663e) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: handle ports in regexp used to identify public rpc urls

## 0.66.0

### Minor Changes

- [#571](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/571) [`8db262d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/8db262d0549378a3565e5445c5180baf8d72b3d0) Thanks [@jkongie](https://github.com/jkongie)! - Bump chain-selectors package to v1.0.81

### Patch Changes

- [#570](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/570) [`eb74395`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/eb743959612d2506ba0888f6e2d0996744ec657b) Thanks [@skudasov](https://github.com/skudasov)! - Adds a new EVM Confirm Functor which allows the user to specify a custom wait interval for checking confirmation.
  Example

  ```golang
  		p, err := cldf_evm_provider.NewRPCChainProvider(
  			d.ChainSelector,
  			cldf_evm_provider.RPCChainProviderConfig{
  				DeployerTransactorGen: cldf_evm_provider.TransactorFromRaw(
  					getNetworkPrivateKey(),
  				),
  				RPCs: []rpcclient.RPC{
  					{
  						Name:               "default",
  						WSURL:              rpcWSURL,
  						HTTPURL:            rpcHTTPURL,
  						PreferredURLScheme: rpcclient.URLSchemePreferenceHTTP,
  					},
  				},
  				ConfirmFunctor: cldf_evm_provider.ConfirmFuncGeth(
  					30*time.Second,
  					// set custom confirm ticker time because Anvil's blocks are instant
  					cldf_evm_provider.WithTickInterval(5*time.Millisecond),
  				),
  			},
  		).Initialize(context.Background())
  ```

## 0.65.0

### Minor Changes

- [#568](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/568) [`109b6f8`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/109b6f83cf7363665f02bba420fc149d677fccc0) Thanks [@giogam](https://github.com/giogam)! - feat: adds HMAC authentication support for catalog remote

- [#559](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/559) [`57ee135`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/57ee135753c5e7cabb5c14777d8fdf043f8b90a0) Thanks [@ecPablo](https://github.com/ecPablo)! - Add support to decode proposals that use EIP-1967 proxies

- [#562](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/562) [`aa38817`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/aa38817cb9b737abbc0af8de275521f8b5e5ee06) Thanks [@jkongie](https://github.com/jkongie)! - Removes the import of a root `go.mod` from a scaffolded domain

- [#567](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/567) [`d06057a`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/d06057a020107659cf0b0e3697b43006bdb784f6) Thanks [@JohnChangUK](https://github.com/JohnChangUK)! - Sui MCMS upgrade

### Patch Changes

- [#530](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/530) [`dc2c113`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/dc2c113025c1c22f1384e33b1a10535df4ccfa30) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix: make config files and chain credentials optional

## 0.64.0

### Minor Changes

- [#556](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/556) [`0e60a11`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/0e60a11bcc6dee70dfd01d3cf89027935f53082c) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat(mcms): check MCM state before calling SetRoot or Execute

### Patch Changes

- [#565](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/565) [`ba781b4`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ba781b4ba8a7744546f4b6132b18f0162aca3cad) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix(mcms): check if anvil config is valid after selecting the rpc

## 0.63.0

### Minor Changes

- [#560](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/560) [`ed679a7`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ed679a72ab740098c18ad1750c80d81782e12d95) Thanks [@huangzhen1997](https://github.com/huangzhen1997)! - bump sui binding version

### Patch Changes

- [#561](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/561) [`280ce37`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/280ce37cdcc0981e55168ba099f909720d5912e1) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: computation of the txNonce attribute in the upf converter

## 0.62.0

### Minor Changes

- [#555](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/555) [`844d9d3`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/844d9d31b29fbc6122a9ef23e7216bdebc2a1bbe) Thanks [@amit-momin](https://github.com/amit-momin)! - Specified Solana image to enable arm64 runtime architecture

## 0.61.0

### Minor Changes

- [#552](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/552) [`32b13c5`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/32b13c5964a6d9234bb0342140ff8ca14c36da79) Thanks [@ajaskolski](https://github.com/ajaskolski)! - feat: add catalog service integration for datastore operations

  Features:

  - Add catalog service support for datastore management as alternative to local file storage
  - Add `MergeMigrationDataStoreCatalog` method for catalog-based datastore persistence
  - Existing `MergeMigrationDataStore` method continues to work for file-based storage (no breaking changes)
  - Add unified `MergeDataStoreToCatalog` function for both initial migration and ongoing merge operations
  - All catalog operations are transactional to prevent data inconsistencies
  - Add `DatastoreType` configuration option (`file`/`catalog`) in domain.yaml to control storage backend
  - Add new CLI command `datastore sync-to-catalog` for initial migration from file-based to catalog storage in CI
  - Add `SyncDataStoreToCatalog` method to sync entire local datastore to catalog
  - CLI automatically selects the appropriate merge method based on domain.yaml configuration
  - Catalog mode does not modify local files - all updates go directly to the catalog service

  Configuration:

  - Set `datastore: catalog` in domain.yaml to enable catalog mode
  - Set `datastore: file` or omit the setting to use traditional file-based storage
  - CLI commands automatically detect the configuration and use the appropriate storage backend

- [#549](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/549) [`3e33b93`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/3e33b93b9b99f25dfb25ad38f0baf4815245da2d) Thanks [@jkongie](https://github.com/jkongie)! - Improve JD Memory client to be aligned with the Job Distributor implementation

## 0.60.1

### Patch Changes

- [#553](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/553) [`8d6a9f7`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/8d6a9f72b7a32dabf41e744b8f90fcfd55d0c960) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix(mcms): select public rpc for fork tests

- [#551](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/551) [`cf4de66`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/cf4de6687f910b5d2c9f02094414902be4d55644) Thanks [@giogam](https://github.com/giogam)! - fix(catalog): updates errors in remote implementation

## 0.60.0

### Minor Changes

- [#541](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/541) [`909e6f4`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/909e6f4f60f7bf96feff049550ec43fbcf31bd73) Thanks [@ecPablo](https://github.com/ecPablo)! - refactor proposal analyzer to add a text renderer and move templates to separate files

- [#535](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/535) [`b7c8d06`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/b7c8d06de2e0ccc1918fb2c5195a9ea7e78833b4) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(engine): load catalog into datastore

### Patch Changes

- [#547](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/547) [`2229818`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/2229818268aaf0d37346b54f464708259b48578d) Thanks [@jkongie](https://github.com/jkongie)! - Bump chain-selectors to v1.0.77

- [#534](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/534) [`9572077`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/95720772c2866478571b1550f4eb557a7b6e2264) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(catalog): use enum instead of string

## 0.59.1

### Patch Changes

- [#544](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/544) [`ea1859a`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ea1859abb1f93028dd4421912a8a624190743083) Thanks [@friedemannf](https://github.com/friedemannf)! - Bump CTF to v0.11.3

## 0.59.0

### Minor Changes

- [#536](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/536) [`d35d8de`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/d35d8dee7937065b91945995b9f19c621d4111d5) Thanks [@jkongie](https://github.com/jkongie)! - JD Memory Client now supports filtering in `ListNodes`

- [#542](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/542) [`5b3a421`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5b3a4215b61ff2c4abdfe8da449a21cedb23f87e) Thanks [@jkongie](https://github.com/jkongie)! - Aligns MemoryJobDistributor `ProposeJob` and `RevokeJob` to have the same functionality as the JobDistributor service

- [#540](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/540) [`35d9189`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/35d9189e56bcf6ebfbecd91d5f482b48fa2555a3) Thanks [@jkongie](https://github.com/jkongie)! - JD Memory Client now supports filtering in `ListJobs`

## 0.58.1

### Patch Changes

- [#532](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/532) [`f2a3b3e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f2a3b3e574c1e01c83013cd4704b9b5773e95481) Thanks [@vyzaldysanchez](https://github.com/vyzaldysanchez)! - Display nodes versions when running the `jd node list` command.

## 0.58.0

### Minor Changes

- [#514](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/514) [`406cb82`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/406cb82e83841d6bd59ea51f30dd42d9c063b5e8) Thanks [@DimitriosNaikopoulos](https://github.com/DimitriosNaikopoulos)! - Handle Catalog ResponseStatus errors as grpc errors

- [#518](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/518) [`99ee634`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/99ee634219c860412cbcbb1c72ee54665591fe8d) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(offchain): new JD in memory client

- [#522](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/522) [`0cbed61`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/0cbed61c14a6e42259251908584d0cf072a19a8c) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(engine): integrate memory JD to test runtime

- [#529](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/529) [`4bb40fa`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/4bb40fa07966170287ca272bb4b3f8f30eefeb99) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(catalog): new datastore field in domain.yaml

  Field `datastore` is introduced to configure in future where should the data be written to, either file(json) - current behaviour or remote on the catalog service.
  By default, this field will be set to file for backwards compatibility.

- [#520](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/520) [`2cc6462`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/2cc6462f255a46ab560bb2f2c26e29c2da59f378) Thanks [@ecPablo](https://github.com/ecPablo)! - improve decoded proposal error to use bullets instead of tables

- [#517](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/517) [`5220e9a`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5220e9ac21cdeea6b9e1bb67e8a0e5f96118d30e) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(engine/test): support memory catalog

### Patch Changes

- [#527](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/527) [`8041f81`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/8041f810b501341e0b0650ad266079acf11b79e3) Thanks [@giogam](https://github.com/giogam)! - chore: remove Catalog field from Environment struct

- [#524](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/524) [`41b8c65`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/41b8c65ad3f443f8591f9be842c090a888305fce) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix: remove dep on chainlink-common

## 0.57.0

### Minor Changes

- [#482](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/482) [`62ed5d0`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/62ed5d05c11f7307e58c7dc1cc057ea22188229e) Thanks [@rodrigombsoares](https://github.com/rodrigombsoares)! - Implement SUI proposal analyzer

- [#510](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/510) [`8fd65fe`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/8fd65fe3e8e7964cd95b00b077ab32e5175552c6) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat: enable strict yaml unmarshalling

  When unmarshalling from yaml input for pipelines, if there is a field not defined in the struct, an error will be returned. This helps catch typos and misconfigurations early.

- [#512](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/512) [`c035859`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c03585984f44c1a9e4adea94770844c3e6defbfd) Thanks [@jkongie](https://github.com/jkongie)! - Adds a new option to test engine environment loading for setting NodeIDs

  `WithNodeIDs` - option to set NodeIDs into the test environment

### Patch Changes

- [#507](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/507) [`3ba8202`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/3ba820224cce3188b32fa4ff14653761fb5033c7) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(catalog/memory): convert to true inmemory implementation

  Remove dependency on pgtest

- [#515](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/515) [`e458ad5`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/e458ad5956c9bcae29b2c1628dfd43e630276041) Thanks [@vyzaldysanchez](https://github.com/vyzaldysanchez)! - Add extra info(workflow key and p2p key bundles) when logging JD nodes on a table format.

## 0.56.0

### Minor Changes

- [#503](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/503) [`08dcbfb`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/08dcbfb55c4f98a887194435cb9b353fa4e79f1c) Thanks [@jkongie](https://github.com/jkongie)! - Loading the test engine environment now accepts two new options

  - `WithDatastore` - Allows setting a custom datastore for the environment.
  - `WithAddressBook` - Allows setting a custom address book for the environment.

- [#505](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/505) [`602bf03`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/602bf03fc196692616dd90a5861bf69326b50781) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - refactor(catalog): rename MemoryDatastore

  NewMemoryDataStore -> NewMemoryCatalogDataStore

- [#508](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/508) [`5761e5a`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5761e5aa9264d8bed071a65be03c1b364d8d4932) Thanks [@jkongie](https://github.com/jkongie)! - Adds a new option to test engine environment loading for setting an offchain client.

  - `WithOffchainClient` option to set an offchain client into the test environment

### Patch Changes

- [#504](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/504) [`4a11d81`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/4a11d81939b8f465dce99626002a683cfd082c65) Thanks [@ecPablo](https://github.com/ecPablo)! - improve error display for cases where revert has no data using tracing with anvil and searching for revert reasons on abi registry

## 0.55.1

### Patch Changes

- [#499](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/499) [`57c4e9b`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/57c4e9b919e37d36950e111e9d5a0fa4b7c59cd9) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(catalog/memory): remove unused MemoryDataStoreConfig

- [#502](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/502) [`5abc4df`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5abc4dfca2f8556bc9bf737c1961f8b1accbddf3) Thanks [@RodrigoAD](https://github.com/RodrigoAD)! - Add extra alias for Sui deployer key env var

## 0.55.0

### Minor Changes

- [#492](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/492) [`7243af8`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/7243af8be1d93101d0655c3424d60f6dcdcd883e) Thanks [@jkongie](https://github.com/jkongie)! - update aptos dep to v1.9.1

- [#474](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/474) [`fdcf28d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/fdcf28d6dfaa06c3bdfd92acae2c5e414479c4af) Thanks [@ecPablo](https://github.com/ecPablo)! - add predecessors and opcount calculation logic to proposalutils package.

### Patch Changes

- [#496](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/496) [`fea372c`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/fea372c81f6cd0a49c1793cd3f87686842669a1d) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix: update db controller to accept context

- [#498](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/498) [`ce51cbe`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ce51cbefa3d92af9fa91bb5a6dcb531d69b76f54) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: anvil env should check for addresses from DataStore as well

- [#495](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/495) [`126609e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/126609e1400ac56142d751291ec9cab83d716216) Thanks [@ecPablo](https://github.com/ecPablo)! - get delay for advancing time from the proposal instead of constant value

- [#497](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/497) [`976d232`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/976d232b8ea5263f743f2885d50cbd18a5712b48) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(catalog/memory): remove dependency on testing.T

## 0.54.1

### Patch Changes

- [#489](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/489) [`63fda69`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/63fda69d0c909cbb4cc6104a68cb03a92f4b12be) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat(mcms): query Timelock contract for CallProxy address

- [#478](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/478) [`f318c97`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f318c973efa79278e12d2fa3c1b4eb52daa178bf) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: restore owner after mcm.SetConfig() in fork tests with --test-signer

## 0.54.0

### Minor Changes

- [#481](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/481) [`1f7f6bc`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/1f7f6bc9be80a9522680022868448847b62ba20a) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(operations): introduce AsUntypedRelaxed

### Patch Changes

- [#484](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/484) [`fb9d9bf`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/fb9d9bfef7456052e4c07fc4bba3c9b16e5b4bd5) Thanks [@jkongie](https://github.com/jkongie)! - Fixes test engine MCMS execution when multiple proposals have the same `validUntil` timestamp.

  A salt override is added to each timelock proposal persisted to the state to ensure unique operation
  IDs in test environments where multiple proposals may have identical timestamps. This salt is used
  in the hashing algorithm to determine the root of the merkle tree.

- [#479](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/479) [`930e469`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/930e469560608b9ec32a398393862b9fbc4d663a) Thanks [@jkongie](https://github.com/jkongie)! - Fixes MCMS Execution failing to Set Root in the test engine

- [#475](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/475) [`8d9ded3`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/8d9ded34541c2f47211832cfbbb7906b40c5746f) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix(mcms): check for PostOpCountReached errors in Solana as well

## 0.53.0

### Minor Changes

- [#469](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/469) [`a24665b`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/a24665bd8fdf430e66ba5157902826e05002e080) Thanks [@jkongie](https://github.com/jkongie)! - Adds support for Sui and Tron chains in the test engine

- [#473](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/473) [`d2bdd22`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/d2bdd22c0f0948c8c2c00707d20e7f0f634e5d91) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat: add --changeset-index flag for array format YAML files

  Add support for running changesets by index position to handle duplicate
  changeset names in array format input files.

- [#467](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/467) [`fe7e75b`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/fe7e75b20c5369e2566408848c387d40efa56a6d) Thanks [@jkongie](https://github.com/jkongie)! - Adds a new test engine task to sign and execute all pending proposals

  A new test engine runtime task has been added to improve the experience
  of signing and executing MCMS proposals. This new task will sign and
  execute all pending proposals that previous ChangesetTasks have generated.

  ```
  signingKey, _ := crypto.GenerateKey() // Use your actual MCMS signing key here instead
  runtime.Exec(
      SignAndExecuteProposalsTask([]*ecdsa.PrivateKey{signingKey},
  )
  ```

## 0.52.0

### Minor Changes

- [#463](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/463) [`aba39dc`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/aba39dcef98a36a296ae8794c5cbdd3cf1763225) Thanks [@finleydecker](https://github.com/finleydecker)! - Bump chain-selectors

## 0.51.0

### Minor Changes

- [#429](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/429) [`1703535`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/17035351f97836c3ac9b21bc9aa08c68be602c1f) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Adding Jira package

### Patch Changes

- [#459](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/459) [`98c0ebc`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/98c0ebcd969a96c8026df5f4328040026ae8051b) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix: preserve large integers in YAML to JSON conversion

  Fixes TestSetDurablePipelineInputFromYAML_WithPathResolution by preventing
  large integers from being converted to scientific notation during JSON
  marshaling, which causes issues when unmarshaling to big.Int.

  **Problem:**

  - YAML parsing converts large numbers like `2000000000000000000000` to `float64(2e+21)`
  - JSON marshaling converts `float64(2e+21)` to scientific notation `"2e+21"`
  - big.Int cannot unmarshal scientific notation, causing errors

## 0.50.1

### Patch Changes

- [#456](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/456) [`4b10eea`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/4b10eea297fbf759da9c3b1586bd2bc58a78387c) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - disable jd in fork env

## 0.50.0

### Minor Changes

- [#452](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/452) [`41464d4`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/41464d42dae680365ae303f8b75ed5483abd30a2) Thanks [@jkongie](https://github.com/jkongie)! - Add `runtime.New()` convenience function for runtime initialization

  Provides a simpler way to create runtime instances using functional options for environment configuration.

- [#445](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/445) [`967a01b`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/967a01b612f313b6dadf9defc8d1cafad9cb9927) Thanks [@jkongie](https://github.com/jkongie)! - Adds tasks to the test engine runtime to sign and execute MCMS proposals

- [#451](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/451) [`0e64684`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/0e646842a1b0b2d65d06d649b3893d1508dfe223) Thanks [@jkongie](https://github.com/jkongie)! - Adds new convenience method `environment.New` to the test engine to bring up a new test environment

  The `environment.New` method is a wrapper around the environment loading struct and allows the user
  to load a new environment without having to instantiate the `Loader` struct themselves.

  The `testing.T` argument has been removed and it's dependencies have been replaced with:

  - A `context.Context` argument to the `Load` and `New` functions
  - A new functional option `WithLogger` which overrides the default noop logger.

  While this is a breaking change, the test environment is still in development and is not in actual usage yet.

### Patch Changes

- [#454](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/454) [`d87d8ef`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/d87d8ef1a5bfc9b20ee981636ea8e7ea7992922a) Thanks [@DimitriosNaikopoulos](https://github.com/DimitriosNaikopoulos)! - Bump CTF to fix docker security dependency

- [#455](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/455) [`4788ba4`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/4788ba47adabdf3de0a89d44dbcf14440fc4feec) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: update ValidUntil when running "mcmsv2 reset-proposal"

## 0.49.1

### Patch Changes

- [#425](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/425) [`5583eba`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5583ebabf916d5188b6e21c4ae35c4ac44b2b462) Thanks [@giogam](https://github.com/giogam)! - feat(environment): use network config chains instead of addressbook

## 0.49.0

### Minor Changes

- [#437](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/437) [`2224427`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/22244276bcb7c192a81530e6d4434f371684fbb6) Thanks [@jkongie](https://github.com/jkongie)! - **[BREAKING]** Refactored `LoadOffchainClient` to use functional options

  ## Function Signature Changed

  **Before:**

  ```go
  func LoadOffchainClient(ctx, domain, env, config, logger, useRealBackends)
  ```

  **After:**

  ```go
  func LoadOffchainClient(ctx, domain, cfg, ...opts)
  ```

  ## Migration Required

  - `logger` → `WithLogger(logger)` option (optional, has default)
  - `useRealBackends` → `WithDryRun(!useRealBackends)` ⚠️ **inverted logic**
  - `env` → `WithCredentials(creds)` option (optional, defaults to TLS)
  - `config` → `config.Offchain.JobDistributor`

  **Example:**

  ```go
  // Old
  LoadOffchainClient(ctx, domain, "testnet", config, logger, false)

  // New
  LoadOffchainClient(ctx, domain, config.Offchain.JobDistributor,
      WithLogger(logger),
      WithDryRun(true), // Note: inverted!
  )

  ```

- [#428](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/428) [`e172683`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/e172683ff4f28c79ed865a4224e8e2e04b0953e8) Thanks [@jkongie](https://github.com/jkongie)! - Adds a test engine runtime for executing changesets in unit/integration tests

- [#443](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/443) [`9e6bc1d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/9e6bc1dcbb3803fc4c85794b194c08224a073ada) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat: introduce template-input command for generating YAML input

  This commit introduces a new template-input command that generates YAML input templates from Go struct types for durable pipeline changesets. The command uses reflection to analyze changeset input types and produces well-formatted YAML templates with type comments to guide users in creating valid input files.

- [#440](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/440) [`7f1af5d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/7f1af5d0a3514f80aec08c3bab29a2ac4276b340) Thanks [@RodrigoAD](https://github.com/RodrigoAD)! - add support for sui in mcms commands

## 0.48.2

### Patch Changes

- [#435](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/435) [`d8a740e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/d8a740e8e9d044994d33158c7423091c3f45e137) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(OnlyLoadChainsFor)!: remove migration name parameter for environment option

  BREAKING CHANGE: The `environment` option in `OnlyLoadChainsFor` no longer accepts a migration name parameter. The name parameter was only used for logging which is not necessary.

  ### Usage Migration

  **Before:**

  ```go
  environment.OnlyLoadChainsFor("analyze-proposal", chainSelectors), cldfenvironment.WithoutJD())
  ```

  **After:**

  ```go
  environment.OnlyLoadChainsFor(chainSelectors), cldfenvironment.WithoutJD())
  ```

## 0.48.1

### Patch Changes

- [#430](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/430) [`b90b6e5`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/b90b6e5698be831cb2d36490ad268bd9eec9058a) Thanks [@jkongie](https://github.com/jkongie)! - Fixes dry run Job Distributor being used by default

## 0.48.0

### Minor Changes

- [#424](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/424) [`c241756`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c2417566058ff4dd502a17d9b28242e26968406a) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat: enhance OnlyLoadChainsFor to support loading no chains when no chains is provided, eg OnlyLoadChainsFor()

- [#408](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/408) [`2861467`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/286146723b3c9e1b5dccdebdf28eb67af8737cfd) Thanks [@jkongie](https://github.com/jkongie)! - Adds the ability to load an environment in a test engine. This is intended for use in unit and integration tests.

- [#421](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/421) [`de7bd86`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/de7bd8630bba8aab219b8c7d46b37e8d546633f1) Thanks [@giogam](https://github.com/giogam)! - feat(datastore): require DataStore in environment Load

## 0.47.0

### Minor Changes

- [#410](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/410) [`deda430`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/deda430af37545dfee2c69618fa7931525411a49) Thanks [@ecPablo](https://github.com/ecPablo)! - Add CLI command to reset proposals

- [#405](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/405) [`f8dab56`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f8dab5616f77830495a12c318c4cd5a9017c1ca5) Thanks [@jkongie](https://github.com/jkongie)! - [BREAKING] Simplifies the function signature of `environment.Load` and `environment.LoadForkedEnvironment`

## 0.46.0

### Minor Changes

- [#411](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/411) [`8d4e755`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/8d4e7550c77d7c321f4b7f07c62e78bc161d6b04) Thanks [@ajaskolski](https://github.com/ajaskolski)! - feat: add ctf geth provider

### Patch Changes

- [#417](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/417) [`c53af0e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c53af0e083223063e657c9911ded5fce11a9ab98) Thanks [@giogam](https://github.com/giogam)! - chore: removes ocr type aliases from deployment package

- [#416](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/416) [`c72eaff`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c72eaff8f972c030a90be15ec164d5992153ec2a) Thanks [@friedemannf](https://github.com/friedemannf)! - Bump CTF to v0.10.24

- [#418](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/418) [`181501a`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/181501a738507fadd278158f0e6b8742cef2fd1d) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix: update findWorkspaceRoot to not check for root go.mod

## 0.45.2

### Patch Changes

- [#409](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/409) [`b3bd891`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/b3bd8917d6d188c861cbefa36575647eb0d54849) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: embed Anvil's MCMS layout file instead of loading it from the filesystem

- [#396](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/396) [`d79b3c0`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/d79b3c080458ea41b6d69d6149dff37ecf791a9f) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(scaffold): sanitize env name for go package name

## 0.45.1

### Patch Changes

- [#292](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/292) [`42dc440`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/42dc440931f27d2dffdf95f95048e155222d045e) Thanks [@stackman27](https://github.com/stackman27)! - fixes for sui provider

## 0.45.0

### Minor Changes

- [#403](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/403) [`ba78126`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ba78126e1050c7d9a6a788d43e9a58e439eda07f) Thanks [@ecPablo](https://github.com/ecPablo)! - port MCMS v2 CLI commands from CLD repo

## 0.44.0

### Minor Changes

- [#391](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/391) [`35282b9`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/35282b99b3fbba58729ba47395f11c1adc682222) Thanks [@jadepark-dev](https://github.com/jadepark-dev)! - TON provider - liteserver connection string support

- [#386](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/386) [`8102d0e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/8102d0ef1c94e6a52421b8ce415094631c7770bc) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(chain): add support for converting string address to bytes for each chain

### Patch Changes

- [#399](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/399) [`96b85a9`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/96b85a9918202e5b9ce577e75c73032e1a361a04) Thanks [@giogam](https://github.com/giogam)! - chore: moves durable-pipelines commands

- [#397](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/397) [`90fe2a8`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/90fe2a8c29631bcd9599524f9540b3d03bc8578e) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat: migrate migration command from CLD

## 0.43.0

### Minor Changes

- [#382](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/382) [`0de5d03`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/0de5d036ff3761856a7f5d61a48c01b7c7275ca9) Thanks [@jkongie](https://github.com/jkongie)! - Remove DeployerSeed field from Tron and Ton Chain

- [#384](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/384) [`6a9e263`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/6a9e2636cc24690b0ec54be064c631756d4e02e7) Thanks [@ecPablo](https://github.com/ecPablo)! - Adds proposal analyzer package to experimental

## 0.42.0

### Minor Changes

- [#373](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/373) [`14af85c`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/14af85cf91cab7cb971c22285ac7f894de04fab1) Thanks [@nicolasgnr](https://github.com/nicolasgnr)! - Adding TON support to CLD

- [#381](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/381) [`2b56b8a`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/2b56b8a3edf78bc9891cff6c9922e66b0f9d2b5f) Thanks [@DimitriosNaikopoulos](https://github.com/DimitriosNaikopoulos)! - feat: migrate jd commands to framework

- [#379](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/379) [`237e390`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/237e390a86ad8fd000bf59ed4ef8fa5a65438630) Thanks [@jkongie](https://github.com/jkongie)! - Private Key Generators for Chain Providers no longer expose the private key as a public field

### Patch Changes

- [#375](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/375) [`0b48f42`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/0b48f4218fcb025c1d9f43f27e5b4fb3ead70c9d) Thanks [@giogam](https://github.com/giogam)! - chore: moves ocr_secrets deployment -> offchain/ocr

- [#374](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/374) [`cc451a0`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/cc451a060d31af1ebec445a871d0de5957e80a9c) Thanks [@giogam](https://github.com/giogam)! - chore(deployment): removes multiclient aliases

- [#370](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/370) [`b978df4`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/b978df4abac430dcbb1655a246e5a16f882bf96a) Thanks [@ajaskolski](https://github.com/ajaskolski)! - feat: migrate evm commands from cld

## 0.41.0

### Minor Changes

- [#369](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/369) [`208aac1`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/208aac10a18740a99179a7d6aff5bd753901eee8) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(command): migrate env command

- [#364](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/364) [`12c9d4d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/12c9d4d52865b8bd50a7157e071e75d1326ac249) Thanks [@jkongie](https://github.com/jkongie)! - Remove migration file from the scaffold. Pipelines is the preferred way to run Changesets.

- [#368](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/368) [`9b3255e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/9b3255e41dfd3104703256da0bbdf890f78365fc) Thanks [@DimitriosNaikopoulos](https://github.com/DimitriosNaikopoulos)! - Migrate fork environment and anvil to framework

### Patch Changes

- [#365](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/365) [`0c50737`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/0c5073749981e6cf478a0465590efff88d249abb) Thanks [@giogam](https://github.com/giogam)! - chore: duplicates multiclient and rpc_config in chain/evm

## 0.40.0

### Minor Changes

- [#363](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/363) [`6fa7125`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/6fa71251f39b58037fff33f4dda6c65a6e9851fe) Thanks [@DimitriosNaikopoulos](https://github.com/DimitriosNaikopoulos)! - Add load environment to framework

### Patch Changes

- [#360](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/360) [`5bd5575`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5bd557547d295f2fc8012ccb8924d1b1d0da5ec8) Thanks [@giogam](https://github.com/giogam)! - feat: updates domains scaffold

## 0.39.0

### Minor Changes

- [#357](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/357) [`8289afa`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/8289afa366c63d9288251b4c355f65135537b517) Thanks [@jkongie](https://github.com/jkongie)! - Moves `environment.Config` to `config.Config`

- [#352](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/352) [`5088d9c`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5088d9c99c8bdae6f00d4190ef8f0b1766394cb6) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix: migrate Update Node from CLD

### Patch Changes

- [#355](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/355) [`63d8f65`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/63d8f65e3f156862d00ed4562fbdc9d460b8a1e7) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Fix flaky test in TestRegisterNode_Success_Plugin

- [#358](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/358) [`6ef6875`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/6ef6875d8d498f55c9bc89d6969c20006297cc71) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - Migrate LoadCatalogStore and LoadJDClient to engine

- [#356](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/356) [`fd159c8`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/fd159c8e15ae31aacefeb9dea7b5c947c97b5ad6) Thanks [@giogam](https://github.com/giogam)! - feat(environment): removes getLegacyNetworkTypes

## 0.38.0

### Minor Changes

- [#349](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/349) [`811b2b5`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/811b2b5b0d60614e3d3df4e7e96d88282b4e35d5) Thanks [@DimitriosNaikopoulos](https://github.com/DimitriosNaikopoulos)! - Add scaffolding to the framework

- [#350](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/350) [`0344f12`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/0344f129ce2b6d4f6af1df2abbb1c52763667fa3) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat: migrate ProposeJob and RegisterNode from CLD to CLDF

- [#347](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/347) [`6639d28`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/6639d285c03ab8e92ca649508c5bba0fe22e2e51) Thanks [@jkongie](https://github.com/jkongie)! - Remove unused `changeset.RequireDeployerKeyBalance` method as it is unused.

- [#351](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/351) [`2587c25`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/2587c254390f7a0e9f50aace28b12ea8b6878223) Thanks [@jkongie](https://github.com/jkongie)! - Adds an `environment.LoadConfig` method to load all config for an environment

## 0.37.1

### Patch Changes

- [#338](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/338) [`d207c3b`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/d207c3b4f9bd9a6adf8171cb333e325c45588bd6) Thanks [@giogam](https://github.com/giogam)! - feat: load network types from domain config

- [#344](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/344) [`cf1cc45`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/cf1cc4586605d13276edb2033fdd68942e78946a) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(operations): handle missing case causing Operations APi unable to serialize certain Marshalable struct

- [#345](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/345) [`ba11ea0`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ba11ea024b8d8796aa834dbab2b60b977f3b0595) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - Migrated Dry Run JD Client from CLD

## 0.37.0

### Minor Changes

- [#341](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/341) [`365c01c`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/365c01c097e1d165953b51ff3c67bebe087f15fb) Thanks [@jkongie](https://github.com/jkongie)! - [Breaking] Change CognitoAuth field names

- [#335](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/335) [`1602a8d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/1602a8d105c74a1d0070ff1617c05b9e2ab3cac6) Thanks [@DimitriosNaikopoulos](https://github.com/DimitriosNaikopoulos)! - Add changeset registry

## 0.36.0

### Minor Changes

- [#336](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/336) [`ed5dc34`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ed5dc34958880d38cfa0c48e24181dfeaf8fd4f0) Thanks [@jkongie](https://github.com/jkongie)! - Adds a struct to generate Cognito oauth tokens for Job Distributor

- [#340](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/340) [`c9e6857`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c9e6857091dd0a761e2c469dc3c60f8cf8551f60) Thanks [@jkongie](https://github.com/jkongie)! - Adds `cli` package to `engine/cld/legacy`

### Patch Changes

- [#327](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/327) [`8d0cbfb`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/8d0cbfb6581d6611609a08d50414506086221514) Thanks [@giogam](https://github.com/giogam)! - feat: adds domain config

- [#328](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/328) [`240a44f`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/240a44f7d17afb9343ca09a402cbe60d2e9c0fd7) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(sui): use correct docker image on arm64

- [#332](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/332) [`d577271`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/d57727139630cd31da5cfa4c4d74d8174dd2e347) Thanks [@ajaskolski](https://github.com/ajaskolski)! - refactor: move environment network from cld

- [#337](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/337) [`b3bdffc`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/b3bdffcd0346d329fc4e6a37397dec4cf277bc27) Thanks [@giogam](https://github.com/giogam)! - chore: refactor camelCase with snake_case

## 0.35.0

### Minor Changes

- [#324](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/324) [`399f4bb`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/399f4bb7e12093888dec713b2f043cd471f3e30c) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Changeset framework to CLDF

## 0.34.1

### Patch Changes

- [#319](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/319) [`34bcf7f`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/34bcf7f2f5e8b90a4297ef457f3dcb31e95a16f3) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - add prefix to proposal if timestamp is available

## 0.34.0

### Minor Changes

- [#316](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/316) [`7c113b3`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/7c113b3a30f017fd8541d45d38cfbf93f6120405) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Move config resolver framework into CLDF

### Patch Changes

- [#318](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/318) [`fb41871`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/fb41871d33d5ba8c0df1cc7f1bca2dee8137684c) Thanks [@giogam](https://github.com/giogam)! - feat: adds ci config files path methods

- [#278](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/278) [`51ef269`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/51ef2692b7108894649a8ead612e502724e5b80f) Thanks [@cgruber](https://github.com/cgruber)! - Adds an in-memory catalog implementation for testing.

## 0.33.0

### Minor Changes

- [#312](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/312) [`4ef3084`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/4ef30847da776685b9bd38c67f9487bd10182a83) Thanks [@jkongie](https://github.com/jkongie)! - [BREAKING] Fixes domain config path getters to have more consistent naming

### Patch Changes

- [#313](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/313) [`0f3e368`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/0f3e3687e00101917787e6893ca549dd268ec0a5) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(anvil): fix nil pointer when T is not provided

## 0.32.0

### Minor Changes

- [#308](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/308) [`11daf8d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/11daf8de3cb89d01525988fcc427a45cf56ca29f) Thanks [@jkongie](https://github.com/jkongie)! - Adds additional config related file path getter methods to Domains

- [#311](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/311) [`ae71e08`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ae71e085d407cd0102a6c5a571678bdeb77cf5bf) Thanks [@ecPablo](https://github.com/ecPablo)! - Add support for gas limit option on raw signer generator

## 0.31.0

### Minor Changes

- [#303](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/303) [`c22683e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c22683ebe97aba5755cef1492220a3c2b05cec2a) Thanks [@RodrigoAD](https://github.com/RodrigoAD)! - Add Sui chain

- [#306](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/306) [`f876eea`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f876eeac15b6e4ac6921ba96d2323f346cd22a5d) Thanks [@faisal-chainlink](https://github.com/faisal-chainlink)! - Added optional configs for Sui CTF provider config to allow specifying image and platform.

## 0.30.0

### Minor Changes

- [#297](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/297) [`c092120`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c0921203f73f596d024cdcb2d4bc180056688652) Thanks [@jkongie](https://github.com/jkongie)! - Allow users to marshal and unmarshal env config directly

- [#298](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/298) [`c754f68`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c754f68e56e44e95dd0a46deb6c5d864e2c194f5) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat: New EVM CTF Anvil Provider

### Patch Changes

- [#300](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/300) [`4ff7f93`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/4ff7f9323e82524f73385ad41cdc3f1e5220e938) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - Moved analyze.go from chainlink repo

- [#296](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/296) [`b4ba277`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/b4ba2773290fdbc5be5c4210ab184bdab7258132) Thanks [@RodrigoAD](https://github.com/RodrigoAD)! - Fix message encoding in Sui signing

## 0.29.0

### Minor Changes

- [#294](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/294) [`6e35a51`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/6e35a51007ab51169cf258c532cbfadd7caf83ab) Thanks [@ajaskolski](https://github.com/ajaskolski)! - refactor: extract chains network and minimal env dependency from cld

## 0.28.0

### Minor Changes

- [#288](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/288) [`762cddd`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/762cddd7ce357c5a5d37154a51170c91fec83686) Thanks [@RodrigoAD](https://github.com/RodrigoAD)! - Add Sui env config support

- [#269](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/269) [`b25a886`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/b25a8865f7d6d59c7821a6d8bb10372fc9941781) Thanks [@vreff](https://github.com/vreff)! - #changed bump chainlink-common, update Keystore to implement extended Keystore interface

- [#289](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/289) [`6a5acfb`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/6a5acfbb6e01999aafcc9cf9f3621bb803e3f7e0) Thanks [@jkongie](https://github.com/jkongie)! - Network configuration is now validated on load. It ensures that the type and chain selector are present, as well as at least one RPC.

- [#283](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/283) [`f89cfad`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f89cfada6ea8de2b91f5a17cd5881d1efdd71079) Thanks [@jkongie](https://github.com/jkongie)! - [BREAKING] JobDistributorConfig.Auth is now a pointer to indicate that it is an optional field

### Patch Changes

- [#291](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/291) [`af3df24`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/af3df247572945d736a0b098cbb34703eab8ea24) Thanks [@jkongie](https://github.com/jkongie)! - Fixes legacy env vars fallback for certain fields on the env.Config

## 0.27.0

### Minor Changes

- [#276](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/276) [`55e476b`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/55e476ba237aaf2aadf3e0327a649a3b0ce925e2) Thanks [@jkongie](https://github.com/jkongie)! - Bump the mcms library to v0.21.1

### Patch Changes

- [#281](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/281) [`9c26dea`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/9c26deaf567f67f14eaae88cbc58f76fb6d180a2) Thanks [@ajaskolski](https://github.com/ajaskolski)! - chore(domain): export SetupTestDomainsFS and rootPath for easier granular refactor

## 0.26.0

### Minor Changes

- [#279](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/279) [`7ffac78`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/7ffac78a9ce16170c77db3bc87e9bb9a311c8cfa) Thanks [@ajaskolski](https://github.com/ajaskolski)! - refactor(engine): domain move view state from cld to cldf

## 0.25.0

### Minor Changes

- [#272](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/272) [`10bd095`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/10bd0955f1b81033d39a6a338b8337f63c2dab1a) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - Introdce KMS signer for TRON

- [#277](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/277) [`372d4c5`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/372d4c51481f5e16420efa36ff5aeaa9f8f69481) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(tron): signer generator no longer lazy loads

### Patch Changes

- [#245](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/245) [`5215932`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/52159327fe87bd88cb23e17fd422fd1b5ab76c01) Thanks [@cgruber](https://github.com/cgruber)! - Implement transactional logic in Catalog backed datastore APIs.

## 0.24.0

### Minor Changes

- [#270](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/270) [`38e003a`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/38e003a9baf16313515bd8344e729e7a220b5a7b) Thanks [@jkongie](https://github.com/jkongie)! - [BREAKING] Removes `WithRPCURLTransformer` load option with 2 separated options targeting HTTP and WS separately (`WithHTTPURLTransformer` and `WithWSURLTransformer`).

- [#261](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/261) [`023116b`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/023116b9b4eb7f9e0e645f67b72af6ce159d217c) Thanks [@ajaskolski](https://github.com/ajaskolski)! - refactor: moved domain from cld pkg/migrations to cldf

## 0.23.0

### Minor Changes

- [#257](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/257) [`f051994`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f0519945aca878c4a6728a26c0c818aea5498e5b) Thanks [@RodrigoAD](https://github.com/RodrigoAD)! - Add Sui chain providers for RPC and CTF

- [#264](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/264) [`b9ef148`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/b9ef148b8e2b29d5651b6552ef2bd60120dd0aad) Thanks [@eduard-cl](https://github.com/eduard-cl)! - Update chainlink-evm gethwrappers version

## 0.22.0

### Minor Changes

- [#249](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/249) [`01b951b`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/01b951bc5bf9c1ba8edd1a620819a2c023409edd) Thanks [@ajaskolski](https://github.com/ajaskolski)! - refactor: migrates nodes management logic from cld

- [#259](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/259) [`1d96752`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/1d9675226efc16bff68b23772e70ceb6da962582) Thanks [@jkongie](https://github.com/jkongie)! - [BREAKING] The Load function of Network Config has been changed to simplify the URL transformation option

- [#258](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/258) [`0e7b13c`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/0e7b13c5f817d2da1a019ebfd95520f215a10e1c) Thanks [@jkongie](https://github.com/jkongie)! - Adds configuration loading to the CLD engine

- [#251](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/251) [`6c1338e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/6c1338e66edfe0cccaeae91aaa1a1dd9074999da) Thanks [@ajaskolski](https://github.com/ajaskolski)! - refactor: adds files and json utils from cld

### Patch Changes

- [#252](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/252) [`4d57885`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/4d57885f3b3248a499f1a22744f8418144000236) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - BREAKING: remove deployment.OffchainClient. Use offchain.Client instead

  Migration Guide:

  ```
  cldf "github.com/smartcontractkit/chainlink-deployments-framework/deployment" -> cldf_offchain "github.com/smartcontractkit/chainlink-deployments-framework/offchain"
  cldf.OffchainClient -> offchain.Client
  ```

- [#256](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/256) [`afca1be`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/afca1be4cfc6a7e32694a069289ef27f00105e0a) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - use dev tagged image for TON CTF Provider

- [#253](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/253) [`f8876aa`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f8876aa46bfdde3f06c8f98d133d27f5320cfd14) Thanks [@eduard-cl](https://github.com/eduard-cl)! - Refactor the Tron package options to be pointers in order to support optional configuration.

## 0.21.0

### Minor Changes

- [#246](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/246) [`cf4cb13`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/cf4cb131a1ec9cf021e3ca29e4422f641bc23e2b) Thanks [@jkongie](https://github.com/jkongie)! - Adds a network configuration package to the CLD engine

- [#241](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/241) [`440d5ea`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/440d5ea70c6138075aa908309512cd062b8c52ce) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat: new CTF provider for JD

### Patch Changes

- [#243](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/243) [`e45f09f`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/e45f09fdb65a1dd355355a757a7af6e0ded6eec2) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - remove gogo/protobuf replace use v1.3.2

## 0.20.0

### Minor Changes

- [#236](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/236) [`01e7343`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/01e73431465cd84c334ae234b388a0b918dd2854) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat: new JD client and offchain provider for JD

## 0.19.0

### Minor Changes

- [#219](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/219) [`c797129`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c797129296135df9cab9a991d93db8e0c44ae02c) Thanks [@eduard-cl](https://github.com/eduard-cl)! - feat: introduce tron chain provider and ctf provider

## 0.18.0

### Minor Changes

- [#230](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/230) [`149c03f`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/149c03f6028011d5dd7cd40f739fa89f32c4462d) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - introduce Catalog GRPC client

### Patch Changes

- [#229](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/229) [`4ea8e79`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/4ea8e790a12017348783df9079c3c86fd72664fd) Thanks [@giogam](https://github.com/giogam)! - Catalog Datastore #2

## 0.17.3

### Patch Changes

- [#222](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/222) [`fe4e84e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/fe4e84ede1ca415f9ff277c3996da8f5d97b58c8) Thanks [@stackman27](https://github.com/stackman27)! - update sui sdk

## 0.17.2

### Patch Changes

- [#220](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/220) [`1d13a2d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/1d13a2d622460265c65be012e3a5946df650fd9f) Thanks [@tt-cll](https://github.com/tt-cll)! - updates solana close

## 0.17.1

### Patch Changes

- [#215](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/215) [`d748632`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/d748632cbb80494ca17dbbdf62a3252c0e08d418) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix: improve log message on multiclient healthcheck

## 0.17.0

### Minor Changes

- [#212](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/212) [`c4279c9`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c4279c96bc1e14b3ec7e2093de90b58f5a7ecd27) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(ton): new ctf provider

## 0.16.0

### Minor Changes

- [#208](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/208) [`a3fd06a`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/a3fd06aa3e0d36d20dac3b2888cc93a4897ee372) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(evm): support signing hash

  Introduce a new field on the Evm Chain struct `SignHash` which accepts a hash a signs it , returning the signature.

  This feature has been requested by other teams so they dont have to use the `bind.TransactOpts` to perform signing.

  FYi This has BREAKING CHANGE due to interface and field rename, i decided to not have alias because the usage is limited to CLD which i will update immediately. after this is merged.

  Migration guide:

  ```
  interface TransactorGenerator -> SignerGenerator
  field ZkSyncRPCChainProviderConfig.SignerGenerator -> ZkSyncRPCChainProviderConfig.ZkSyncSignerGen
  ```

## 0.15.1

### Patch Changes

- [#202](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/202) [`61bee71`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/61bee71ccebcdedd3097005cccbc2c1c6bd413c9) Thanks [@jkongie](https://github.com/jkongie)! - Additional users generated by the Simulated EVM Chain Provider are now prefunded

- [#203](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/203) [`60d5bd2`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/60d5bd22518eef7ffd6014b56197bba0c20692c9) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix: handle empty data on parseErrorFromABI

## 0.15.0

### Minor Changes

- [#198](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/198) [`68696ef`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/68696ef5ac683418c7da7a3e1693fc09dbe0537f) Thanks [@jkongie](https://github.com/jkongie)! - Adds a `Backend` method to the `SimClient` to return the underlying simulated backend

- [#201](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/201) [`b57839d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/b57839d68b0109997e1e42a1b6abb941337b833f) Thanks [@jkongie](https://github.com/jkongie)! - Adds a new ZkSync Chain Provider

## 0.14.0

### Minor Changes

- [#184](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/184) [`e39a622`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/e39a622603a2e84e0789c2c6441533ccd89fee5c) Thanks [@jkongie](https://github.com/jkongie)! - Adds a Simulated EVM Chain Provider using the go-ethereum `simulated` package as the backend.

- [#186](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/186) [`8c6b0eb`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/8c6b0eb6c58ddb6361a554bfd634bf4e312b6250) Thanks [@jkongie](https://github.com/jkongie)! - Adds an EVM RPC Chain Provider

### Patch Changes

- [#192](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/192) [`5375acd`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5375acd99f52398a01de97107154c1c76860adda) Thanks [@jkongie](https://github.com/jkongie)! - The ZkSync Chain Provider will retry up to 10 times to boot the container

- [#197](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/197) [`bf0aa29`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/bf0aa294ddd0e2d419207039c57476c15e5b0a83) Thanks [@jkongie](https://github.com/jkongie)! - The websocket url in the Solana Chain Provider is now optional

- [#187](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/187) [`3d8c945`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/3d8c945d92915b28f771662a49fe38db42d3d1ba) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(operations): optimization on dynamic execution

## 0.13.1

### Patch Changes

- [#177](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/177) [`bf62b62`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/bf62b62cb4b8afdafc234f805888b94cf503e293) Thanks [@giogam](https://github.com/giogam)! - feat(datastore): adds ChainMetadata

- [#180](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/180) [`2da17fa`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/2da17fa445fc2f00d590ccbd977aef127717dec9) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(operations): fix nil OperationRegistry on ExecuteSequence

## 0.13.0

### Minor Changes

- [#174](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/174) [`4a4f9b2`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/4a4f9b2d9e0ff5e45f89e609379d470c28f0bc93) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat: support dynamic execution of operation

- [#166](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/166) [`f5a2ca9`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f5a2ca9248e22b653a723f75b2a55f7e37675312) Thanks [@jkongie](https://github.com/jkongie)! - Adds a zkSync CTF provider under the EVM Chain

## 0.12.1

### Patch Changes

- [#172](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/172) [`d162d8a`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/d162d8a2d38c19d1f63683b7ed7631f895f01a01) Thanks [@jkongie](https://github.com/jkongie)! - Change ccip-solana version to match chainlink/deployment

## 0.12.0

### Minor Changes

- [#165](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/165) [`5df5ef6`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5df5ef63dfbbf926c0507743c196a58c267320c4) Thanks [@jkongie](https://github.com/jkongie)! - [BREAKING] The `chain.Provider` `Initialize` method now requires a context to be provided.

- [#152](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/152) [`662acb2`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/662acb2f43991d56f6e554968904420cc7b7ef21) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(operations): introduce ExecutionOperationN

### Patch Changes

- [#162](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/162) [`af44a35`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/af44a357d6976071aba41a52d438a5f8faed1ed5) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Remove address book types that arent used

- [#161](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/161) [`fb0c82e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/fb0c82e6ddc54d3466dfe80cbb331319936e9cbd) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Revert PR 156 as not needed in CLDF

- [#154](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/154) [`88373b1`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/88373b1beeefb01e350327abd6f8a607fe556a54) Thanks [@jkongie](https://github.com/jkongie)! - Solana Chain now provides a SendAndConfirm method which is intended to replace the Confirm method.

- [#163](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/163) [`bbf7434`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/bbf743441b8da517369f9dc3d622f87341ae37e6) Thanks [@jkongie](https://github.com/jkongie)! - Update chainlink-testing-framework/framework packages to 0.9.0 to fix a flakey test

- [#164](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/164) [`8019439`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/80194395e077d1d6255869dc00771b8cbe3e92d3) Thanks [@jkongie](https://github.com/jkongie)! - Adds a Solana CTF Chain Provider which returns a chain backend by a testing container

## 0.10.0

### Minor Changes

- [#156](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/156) [`e92e849`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/e92e8498d3276d210cbf3e4383deb99e26d82718) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Added custom JSON marshaling methods to AddressBookMap and AddressesByChain types to ensure deterministic JSON output with chain selectors ordered numerically and addresses ordered alphabetically (case-insensitive).

## 0.9.1

### Patch Changes

- [#149](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/149) [`7af7a51`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/7af7a51d8f414e49bcb4cfd8937225ff24e586cf) Thanks [@giogam](https://github.com/giogam)! - feat(datastore) remove generics from the top level api

- [#150](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/150) [`1134c51`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/1134c51f19c79d8c51ca8bc5fb165b905b416167) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix: ChildOperationReports not set correctly

## 0.9.0

### Minor Changes

- [#132](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/132) [`f2929a9`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f2929a9489f00b67e9c0825bf80af447b505b1bd) Thanks [@DimitriosNaikopoulos](https://github.com/DimitriosNaikopoulos)! - feat: reorder bad RPCs if they fail all retries

### Patch Changes

- [#148](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/148) [`105798d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/105798d85db65ac8d96fb20247d15e5f10ff22d2) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - remove NewCLDFEnvironment in favour of NewEnvironment

- [#141](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/141) [`c80685e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c80685e2099cd04ae43e89292e52294d736bfff7) Thanks [@giogam](https://github.com/giogam)! - feat(datastore): removes Clone requirement for custom metadata types

## 0.8.2

### Patch Changes

- [#146](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/146) [`e7804b8`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/e7804b878e63441b9fe9559366fcb2d438877bc1) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - refactor: use chain sel from loop instead of chain.ChainSelector()

- [#137](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/137) [`925f216`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/925f216f2b4dccbc8e0200d9beadb393338ece3d) Thanks [@jkongie](https://github.com/jkongie)! - Fixes Aptos Chain Providers return a Chain pointer instead of value

## 0.8.1

### Patch Changes

- [#133](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/133) [`06ecd68`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/06ecd6875ebc08a0e4edb0171ae41e914ec335b9) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - remove legacy chains field

- [#138](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/138) [`41ec05c`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/41ec05cea2718fb5fc6d34706e45e183db336220) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - support returning BlockChain that are pointers

## 0.8.0

### Minor Changes

- [#134](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/134) [`a09cfcb`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/a09cfcbfc07d144d3f96fe728c8ebbc8e0be9277) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - New blockchain.AllChains() and NewBlockChainFromSlice constructor

### Patch Changes

- [#136](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/136) [`ae801d5`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ae801d51846f59147d5f69295cdcaf549467ea04) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - rename AllChains to All

## 0.7.0

### Minor Changes

- [#128](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/128) [`a4fe4bf`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/a4fe4bfe51a946a9a9d9840908510cca550e512f) Thanks [@jkongie](https://github.com/jkongie)! - Remove unused `deployment.AllDeployerKeys` function

### Patch Changes

- [#123](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/123) [`aa4c5e6`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/aa4c5e6ed87b70349d8a5763429c7ec12329853b) Thanks [@jkongie](https://github.com/jkongie)! - Adds Aptos Chain providers for RPC and CTF backed chains

## 0.6.0

### Minor Changes

- [#125](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/125) [`870e061`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/870e061809d9e20acd6ce13022d2150f59d55df4) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat: expose error and attempts on the inputHook

## 0.5.1

### Patch Changes

- [#114](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/114) [`20b09f9`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/20b09f90628d03171e03c2caa9fd47bccb94b867) Thanks [@jkongie](https://github.com/jkongie)! - Add `Exists` and `ExistsN` methods to `Blockchains` to test for the existence of a chain for the provided selector/s

- [#117](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/117) [`92c030d`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/92c030db30a01c602f21b09b2b6a6766dea4065c) Thanks [@giogam](https://github.com/giogam)! - feat(datastore): Implement Stringer for ContractMetadata and AddressRef Keys

- [#115](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/115) [`3f32425`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/3f32425197babacd1baf406756cfb458276651b6) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix: remove unused error return value

- [#119](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/119) [`bb450f4`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/bb450f4de6fe286f942d5e87a0e7a05af357c7ef) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - ListChainSelectors can filter multiple families

- [#112](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/112) [`91ac227`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/91ac2274033650e3cfbfe72815e639e61e3e0229) Thanks [@jkongie](https://github.com/jkongie)! - Adds a `Family` method to the `Blockchain` interface

- [#116](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/116) [`8eaef28`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/8eaef2828ad73614868927af32e4a67666014aee) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - chains: update sui & ton to compose ChainMetadata

- [#118](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/118) [`afc5f2f`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/afc5f2f300a8588af2061b1dea238d2774d2212c) Thanks [@giogam](https://github.com/giogam)! - feat(datastore): removes EnvMetadataKey implementation

## 0.5.0

### Minor Changes

- [#108](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/108) [`c1e68b7`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/c1e68b7ddbe869671d9c61b4d1d45e77d801a1c2) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat: new blockchains field in environment

- [#98](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/98) [`bdddc37`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/bdddc37b7cb7c01833c8019e9baff8dc88f664a8) Thanks [@cfal](https://github.com/cfal)! - add Sui chain support

- [#110](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/110) [`e52fe33`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/e52fe33bd77f1eb67e384d4dccc9bd12d0b9d1b8) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat: add ton chain

## 0.4.0

### Minor Changes

- [#100](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/100) [`a975e70`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/a975e70cc0c4652543e1b8fa5c68aa8d691c32ef) Thanks [@jkongie](https://github.com/jkongie)! - The deprecated `Proposals` field on the `ChangesetOutput` has been removed in favour of `MCMSTimelockProposals`

## 0.3.0

### Minor Changes

- [#95](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/95) [`6ea8603`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/6ea86035fc3effc6da0d7047c59e940f1340061b) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat: Concurrency support for Operations API

## 0.2.0

### Minor Changes

- [#88](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/88) [`18c3cf2`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/18c3cf210bcd1cd780d0f707337da8aed47bbc23) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - Adding RPC client health check after successful dial

## 0.1.3

### Patch Changes

- [#84](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/84) [`b3fec25`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/b3fec25041be39e035eb7fcbfb3139948bb621d9) Thanks [@giogam](https://github.com/giogam)! - feat(multiclient): adds timeouts to retryWithBackups and dialWithRetry

## 0.1.2

### Patch Changes

- [#85](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/85) [`4285f35`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/4285f359dbd872203590661e27512f9d2672a7bd) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(chain): refactor solana DeployProgram to accept ProgramBytes

## 0.1.1

### Patch Changes

- [#81](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/81) [`ba1cd63`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ba1cd6338dd7e0efc087e579ffe6c2f6dd5d8b3f) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix incorrect error message order

- [#83](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/83) [`a3b78c6`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/a3b78c6e1caa60a0dac056f5af2678fa44802831) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - enhance multiclient logging

## 0.1.0

### Minor Changes

- [#69](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/69) [`ee24199`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ee24199564bd04fa66dc24152b0cbc263d37f7ac) Thanks [@tt-cll](https://github.com/tt-cll)! - adds solana program close and support for deploying without extended buffers

### Patch Changes

- [#74](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/74) [`98904ba`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/98904ba591ae12bbeb9ef48b15c0bcc990e934c8) Thanks [@giogam](https://github.com/giogam)! - feat(multiclient): wraps debug calls with retry logic

## 0.0.14

### Patch Changes

- [#39](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/39) [`08e4660`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/08e46605ecb71276b7a35aa94887473da5ee08fb) Thanks [@jkongie](https://github.com/jkongie)! - BREAKING: Operations retry logic is now opt in. Use the `WithRetry` method in your `ExecuteOperation` call to enable retries

## 0.0.13

### Patch Changes

- [#64](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/64) [`f05efd9`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f05efd9b0e417da9e6b0fd53372566584ad65520) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - migrate more helpers for writing changesets

## 0.0.12

### Patch Changes

- [#62](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/62) [`e31e3ea`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/e31e3eab10cd8cbb10a3ee17ae4202fb7f9f495f) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - Add more helpers from chainlink/deployment which are useful for writing changesets

## 0.0.11

### Patch Changes

- [#59](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/59) [`5d5a317`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/5d5a317363b549ac372b9f1c0430ff9566d4314d) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - better multiclient logging and expose dial attempts and delay as config

## 0.0.10

### Patch Changes

- [#51](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/51) [`4e85039`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/4e85039f9692ff325f60a863801a1db674fad32e) Thanks [@bytesizedroll](https://github.com/bytesizedroll)! - set multiclient retry to 1

## 0.0.9

### Patch Changes

- [#49](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/49) [`937b6c9`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/937b6c91874b5b5fe0749141a95071d2d4725026) Thanks [@giogam](https://github.com/giogam)! - feat(multiclient): wraps HeaderByNumber calls with retry logic

## 0.0.8

### Patch Changes

- [#43](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/43) [`1691ef8`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/1691ef8020546b400b0ec939616b8dea187f94cb) Thanks [@giogam](https://github.com/giogam)! - feat(multiclient): adds debug logs to ethclient direct calls

## 0.0.7

### Patch Changes

- [#44](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/44) [`f3f046f`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/f3f046f4fd3b0e24aac0abeb5208dafa7f8ba263) Thanks [@ajaskolski](https://github.com/ajaskolski)! - chore:updates for aptos from chainlink

## 0.0.6

### Patch Changes

- [#40](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/40) [`4331827`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/43318272cbc9a58723c6e54bbdaaa2c98ef6d3b2) Thanks [@ajaskolski](https://github.com/ajaskolski)! - feat: migrate chains and environment from chainlink repo
  feat: migrate changeset and changeset output from chainlink repo

## 0.0.5

### Patch Changes

- [#35](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/35) [`b9ae659`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/b9ae659fd4e27010fa29fcc8dac11fb55f2efe24) Thanks [@ajaskolski](https://github.com/ajaskolski)! - feat: migrate ocr secrets

- [#36](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/36) [`455301e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/455301ea3e5672e70dd5887b1675f6ec29cf577a) Thanks [@ajaskolski](https://github.com/ajaskolski)! - feat:add OffchainClient interface

- [#31](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/31) [`416e1a4`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/416e1a42c537591a3c8a7f37cfcf6f54aeb9ee1a) Thanks [@jkongie](https://github.com/jkongie)! - Datastore labels are now serialized into JSON as an array of strings

- [#33](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/33) [`520d47b`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/520d47bf82a9500bb7109e22559698ea6431f548) Thanks [@jkongie](https://github.com/jkongie)! - Adds an `operations/optest` package containing test utility functions.

- [#30](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/30) [`2d3c56c`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/2d3c56cfbc4878ad8b705915def695a2fffc9d7b) Thanks [@akuzni2](https://github.com/akuzni2)! - Add an address filter to datastore

## 0.0.4

### Patch Changes

- [#23](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/23) [`da5bdfa`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/da5bdfa13fbaee4f51900b5a92ea5b450968fff4) Thanks [@ajaskolski](https://github.com/ajaskolski)! - Add datastore

- [#25](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/25) [`6de2361`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/6de236197630f604950c683af601f776f3e44444) Thanks [@giogam](https://github.com/giogam)! - feat: adds datastore conversion utilities

## 0.0.3

### Patch Changes

- [#14](https://github.com/smartcontractkit/chainlink-deployments-framework/pull/14) [`ce85835`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/ce858356ce2da7cd2a5ccc607f8569d2641096e5) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - downgrade go-etherum to align with chainlink repo

## 0.0.2

### Patch Changes

- [`31f0a6e`](https://github.com/smartcontractkit/chainlink-deployments-framework/commit/31f0a6ec6ad3289c3bd84e9f4f8765033a5b94cd) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - First release Test
