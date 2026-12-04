## Proposal — ccip (mainnet)


<details>
<summary><h3>Batch 1 — ethereum-mainnet (<code>5009297550715157269</code>)</h3></summary>


#### Call 1

- [ ] **LockReleaseTokenPool 1.5.1** `applyChainUpdates`

**Target:** `0x1234567890abcdef1234567890abcdef12345678`

**Inputs:**

- **`remoteChainSelectorsToRemove`** (`uint64[]`):
  <details open>
  <summary>Value</summary>

  ```text
  <nil>
  ```
  </details>
- **`chainsToAdd`** (`tuple[]`):
  <details open>
  <summary>Value</summary>

  ```text
  (decoded)
  ```
  </details>


**Changes:**

- **outbound to bsc-mainnet capacity:** ~~1 USDC (1,000,000, decimals=6)~~ -> **2 USDC (2,000,000, decimals=6)**
- **outbound to bsc-mainnet rate:** ~~0.0001 USDC (100, decimals=6)~~ -> **0.0002 USDC (200, decimals=6)**
- **inbound from bsc-mainnet capacity:** ~~0~~ -> **0.5 USDC (500,000, decimals=6)**
- **inbound from bsc-mainnet rate:** ~~0~~ -> **0.00005 USDC (50, decimals=6)**


_Annotations:_
- ccip.token.symbol: USDC
- ccip.token.decimals: 6
- ccip.token.address: 0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48
- ccip.chain_update: bsc-mainnet (11344663589394136015) added
- ccip.rate_limiter: inbound from bsc-mainnet: rate limiter enabled


#### Call 2

- [ ] **BurnMintTokenPool 1.5.1** `applyChainUpdates` ⚠ **warning** 🟡 risk: **medium**

**Target:** `0xabcdefabcdefabcdefabcdefabcdefabcdefabcd`

**Inputs:**

- **`remoteChainSelectorsToRemove`** (`uint64[]`):
  <details open>
  <summary>Value</summary>

  ```text
  [ 3734025351759498498 ]
  ```
  </details>
- **`chainsToAdd`** (`tuple[]`):
  <details open>
  <summary>Value</summary>

  ```text
  <nil>
  ```
  </details>


_Annotations:_
- ccip.chain_update: avalanche-mainnet (6433500567565415381) removed


</details>


<details>
<summary>JSON</summary>

```json
{"schemaVersion":1,"domain":"ccip","environment":"mainnet","batches":[{"chainSelector":5009297550715157269,"chainName":"ethereum-mainnet","calls":[{"to":"0x1234567890abcdef1234567890abcdef12345678","name":"applyChainUpdates","contractType":"LockReleaseTokenPool","contractVersion":"1.5.1","data":"0x","inputs":[{"name":"remoteChainSelectorsToRemove","type":"uint64[]","display":"<nil>"},{"name":"chainsToAdd","type":"tuple[]","display":"(decoded)"}],"annotations":[{"name":"ccip.token.symbol","type":"string","value":"USDC"},{"name":"ccip.token.decimals","type":"uint8","value":"6"},{"name":"ccip.token.address","type":"string","value":"0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48"},{"name":"ccip.chain_update","type":"string","value":"bsc-mainnet (11344663589394136015) added"},{"name":"cld.diff","type":"diff","value":"1 USDC (1,000,000, decimals=6) -> 2 USDC (2,000,000, decimals=6)","diff":{"field":"outbound to bsc-mainnet capacity","old":"1 USDC (1,000,000, decimals=6)","new":"2 USDC (2,000,000, decimals=6)"}},{"name":"cld.diff","type":"diff","value":"0.0001 USDC (100, decimals=6) -> 0.0002 USDC (200, decimals=6)","diff":{"field":"outbound to bsc-mainnet rate","old":"0.0001 USDC (100, decimals=6)","new":"0.0002 USDC (200, decimals=6)"}},{"name":"ccip.rate_limiter","type":"string","value":"inbound from bsc-mainnet: rate limiter enabled"},{"name":"cld.diff","type":"diff","value":"0 -> 0.5 USDC (500,000, decimals=6)","diff":{"field":"inbound from bsc-mainnet capacity","old":"0","new":"0.5 USDC (500,000, decimals=6)"}},{"name":"cld.diff","type":"diff","value":"0 -> 0.00005 USDC (50, decimals=6)","diff":{"field":"inbound from bsc-mainnet rate","old":"0","new":"0.00005 USDC (50, decimals=6)"}}]},{"to":"0xabcdefabcdefabcdefabcdefabcdefabcdefabcd","name":"applyChainUpdates","contractType":"BurnMintTokenPool","contractVersion":"1.5.1","data":"0x","inputs":[{"name":"remoteChainSelectorsToRemove","type":"uint64[]","display":"[ 3734025351759498498 ]"},{"name":"chainsToAdd","type":"tuple[]","display":"<nil>"}],"annotations":[{"name":"ccip.chain_update","type":"string","value":"avalanche-mainnet (6433500567565415381) removed"},{"name":"cld.severity","type":"enum","value":"warning"},{"name":"cld.risk","type":"enum","value":"medium"}]}]}]}
```
</details>