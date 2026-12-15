---
"chainlink-deployments-framework": patch
---

fix(config): retry RPC manifest fetches that fail on a dropped connection, a 429 or a 5xx, with exponential backoff, so a transient proxy error no longer fails the whole network load
