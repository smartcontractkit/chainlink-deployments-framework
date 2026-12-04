## Proposal — ccip (mainnet)


<details>
<summary><h3>Batch 1 — ethereum-mainnet (<code>5009297550715157269</code>)</h3></summary>


### Call 1 — LockReleaseTokenPool 1.5.1 :: `applyChainUpdates`

<table>
<tr><th align="left">Target</th><td><code>0x1234567890abcdef1234567890abcdef12345678</code></td></tr>
</table>

**Inputs:**

<table>
<tr><th align="left">Parameter</th><th align="left">Value</th></tr>
<tr><td><b>remoteChainSelectorsToRemove</b> <sub><code>uint64[]</code></sub></td><td><code>&lt;nil&gt;</code></td></tr>
<tr><td><b>chainsToAdd</b> <sub><code>tuple[]</code></sub></td><td><code>(decoded)</code></td></tr>
</table>

**Changes:**

<table>
<tr><th align="left">Field</th><th align="left">Old</th><th align="left">New</th></tr>
<tr><td>outbound to bsc-mainnet capacity</td><td><code>1 USDC (1,000,000, decimals=6)</code></td><td><code>2 USDC (2,000,000, decimals=6)</code></td></tr>
<tr><td>outbound to bsc-mainnet rate</td><td><code>0.0001 USDC (100, decimals=6)</code></td><td><code>0.0002 USDC (200, decimals=6)</code></td></tr>
<tr><td>inbound from bsc-mainnet capacity</td><td><code>0</code></td><td><code>0.5 USDC (500,000, decimals=6)</code></td></tr>
<tr><td>inbound from bsc-mainnet rate</td><td><code>0</code></td><td><code>0.00005 USDC (50, decimals=6)</code></td></tr>
</table>

_Annotations:_
- ccip.token.symbol: USDC
- ccip.token.decimals: 6
- ccip.token.address: 0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48
- ccip.chain_update: bsc-mainnet (11344663589394136015) added
- ccip.rate_limiter: inbound from bsc-mainnet: rate limiter enabled


### Call 2 — BurnMintTokenPool 1.5.1 :: `applyChainUpdates`

> [!WARNING]
> Severity: **warning** · Risk: **medium**

<table>
<tr><th align="left">Target</th><td><code>0xabcdefabcdefabcdefabcdefabcdefabcdefabcd</code></td></tr>
</table>

**Inputs:**

<table>
<tr><th align="left">Parameter</th><th align="left">Value</th></tr>
<tr><td><b>remoteChainSelectorsToRemove</b> <sub><code>uint64[]</code></sub></td><td><table><tr><td>0</td><td><code>3734025351759498498</code></td></tr></table></td></tr>
<tr><td><b>chainsToAdd</b> <sub><code>tuple[]</code></sub></td><td><code>&lt;nil&gt;</code></td></tr>
</table>

_Annotations:_
- ccip.chain_update: avalanche-mainnet (6433500567565415381) removed


</details>


<details>
<summary>JSON</summary>

```json
{"schemaVersion":1,"domain":"ccip","environment":"mainnet","batches":[{"chainSelector":5009297550715157269,"chainName":"ethereum-mainnet","calls":[{"to":"0x1234567890abcdef1234567890abcdef12345678","name":"applyChainUpdates","contractType":"LockReleaseTokenPool","contractVersion":"1.5.1","data":"0x","inputs":[{"name":"remoteChainSelectorsToRemove","type":"uint64[]","display":"<nil>"},{"name":"chainsToAdd","type":"tuple[]","display":"(decoded)"}],"annotations":[{"name":"ccip.token.symbol","type":"string","value":"USDC"},{"name":"ccip.token.decimals","type":"uint8","value":"6"},{"name":"ccip.token.address","type":"string","value":"0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48"},{"name":"ccip.chain_update","type":"string","value":"bsc-mainnet (11344663589394136015) added"},{"name":"cld.diff","type":"diff","value":"1 USDC (1,000,000, decimals=6) -> 2 USDC (2,000,000, decimals=6)","diff":{"field":"outbound to bsc-mainnet capacity","old":"1 USDC (1,000,000, decimals=6)","new":"2 USDC (2,000,000, decimals=6)"}},{"name":"cld.diff","type":"diff","value":"0.0001 USDC (100, decimals=6) -> 0.0002 USDC (200, decimals=6)","diff":{"field":"outbound to bsc-mainnet rate","old":"0.0001 USDC (100, decimals=6)","new":"0.0002 USDC (200, decimals=6)"}},{"name":"ccip.rate_limiter","type":"string","value":"inbound from bsc-mainnet: rate limiter enabled"},{"name":"cld.diff","type":"diff","value":"0 -> 0.5 USDC (500,000, decimals=6)","diff":{"field":"inbound from bsc-mainnet capacity","old":"0","new":"0.5 USDC (500,000, decimals=6)"}},{"name":"cld.diff","type":"diff","value":"0 -> 0.00005 USDC (50, decimals=6)","diff":{"field":"inbound from bsc-mainnet rate","old":"0","new":"0.00005 USDC (50, decimals=6)"}}]},{"to":"0xabcdefabcdefabcdefabcdefabcdefabcdefabcd","name":"applyChainUpdates","contractType":"BurnMintTokenPool","contractVersion":"1.5.1","data":"0x","inputs":[{"name":"remoteChainSelectorsToRemove","type":"uint64[]","display":"[ 3734025351759498498 ]"},{"name":"chainsToAdd","type":"tuple[]","display":"<nil>"}],"annotations":[{"name":"ccip.chain_update","type":"string","value":"avalanche-mainnet (6433500567565415381) removed"},{"name":"cld.severity","type":"enum","value":"warning"},{"name":"cld.risk","type":"enum","value":"medium"}]}]}]}
```
</details>