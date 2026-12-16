---
"chainlink-deployments-framework": patch
---

fix(config): retry RPC manifest fetches for about 20s (6 attempts, backoff from 1s capped at 8s) instead of about 1.5s, since the manifest proxy can drop connections for several seconds and the shorter window still failed with `failed to fetch rpc manifest: EOF`
