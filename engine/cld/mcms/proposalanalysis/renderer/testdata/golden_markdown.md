## Proposal — ccip (mainnet)


<details>
<summary><h3>Batch 1 — ethereum-mainnet (<code>5009297550715157269</code>)</h3></summary>



_Annotations:_
- batch.note: first batch

### Call 1 — OnRamp v1.5.0 :: `setRateLimiterConfig`

> [!CAUTION]
> Severity: **warning** · Risk: **high**

<table>
<tr><th align="left">Target</th><td><code>0x1111111111111111111111111111111111111111</code></td></tr>
<tr><th align="left">Value</th><td><code>1,500,000,000,000,000,000</code></td></tr>
<tr><th align="left">Calldata</th><td>selector <code>0xdeadbeef</code> · 5 bytes</td></tr>
</table>

**Inputs:**

<table>
<tr><th align="left">Parameter</th><th align="left">Value</th></tr>
<tr><td><b>target</b> <sub><code>address</code></sub><br><i>label: destination contract</i></td><td><code>0xAbCdEf1234567890abcdef1234567890abcdef12</code></td></tr>
<tr><td><b>amount</b> <sub><code>uint256</code></sub></td><td><code>1,000,000,000,000,000,000</code></td></tr>
<tr><td><b>enabled</b> <sub><code>bool</code></sub></td><td><code>true</code></td></tr>
<tr><td><b>proof</b> <sub><code>bytes</code></sub></td><td><code>0xdeadbeef</code></td></tr>
<tr><td><b>destChainConfigArgs</b><br><code>((uint64, (bool, uint16, uint32, uint32, uint32, uint8, uint8, uint16, uint32, uint16, uint16, bytes4, bool, uint16, uint32, uint32, uint64, uint32, uint32))[])</code><br><i>note: multi-chain destination configuration</i></td><td><table><tr><td>0</td><td><table><tr><td><b>DestChainSelector</b></td><td><code>aptos-testnet (743186221051783445)</code></td></tr><tr><td><b>DestChainConfig</b></td><td><table><tr><td><b>IsEnabled</b></td><td><code>true</code></td></tr><tr><td><b>MaxNumberOfTokensPerMsg</b></td><td><code>1</code></td></tr><tr><td><b>MaxDataBytes</b></td><td><code>30000</code></td></tr><tr><td><b>DestGasPerPayloadByteBase</b></td><td><code>0</code></td></tr><tr><td><b>DestDataAvailabilityMultiplierBps</b></td><td><code>0</code></td></tr><tr><td><b>ChainFamilySelector</b></td><td><code>0xac77ffec</code></td></tr><tr><td><b>GasMultiplierWeiPerEth</b></td><td><code>1100000000000000000</code></td></tr></table></td></tr></table></td></tr><tr><td>1</td><td><table><tr><td><b>DestChainSelector</b></td><td><code>sui-testnet (9762610643973837292)</code></td></tr><tr><td><b>DestChainConfig</b></td><td><table><tr><td><b>IsEnabled</b></td><td><code>true</code></td></tr><tr><td><b>MaxNumberOfTokensPerMsg</b></td><td><code>1</code></td></tr><tr><td><b>MaxDataBytes</b></td><td><code>16000</code></td></tr><tr><td><b>DestGasPerPayloadByteBase</b></td><td><code>16</code></td></tr><tr><td><b>DestDataAvailabilityMultiplierBps</b></td><td><code>1</code></td></tr><tr><td><b>ChainFamilySelector</b></td><td><code>0xc4e05953</code></td></tr><tr><td><b>GasMultiplierWeiPerEth</b></td><td><code>1100000000000000000</code></td></tr></table></td></tr></table></td></tr></table></td></tr>
</table>

**Changes:**

<table>
<tr><th align="left">Field</th><th align="left">Old</th><th align="left">New</th></tr>
<tr><td>outboundRateLimit</td><td><code>0</code></td><td><code>1,000,000</code></td></tr>
</table>

_Annotations:_
- ccip.lane: ethereum -> arbitrum


### Call 2 — ERC20 :: `transfer`

<table>
<tr><th align="left">Target</th><td><code>0x2222222222222222222222222222222222222222</code></td></tr>
</table>

**Inputs:**

<table>
<tr><th align="left">Parameter</th><th align="left">Value</th></tr>
<tr><td><b>to</b> <sub><code>address</code></sub></td><td><code>0xdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef</code></td></tr>
<tr><td><b>value</b> <sub><code>uint256</code></sub></td><td><code>500</code></td></tr>
</table>

_Annotations:_
- memo: &lt;img src=x onerror=alert(1)> is escaped


</details>

<details>
<summary><h3>Batch 2 — binance_smart_chain-testnet (<code>13264668187771770619</code>)</h3></summary>


### Call 1 — `pause`

<table>
<tr><th align="left">Target</th><td><code>0x3333333333333333333333333333333333333333</code></td></tr>
</table>

</details>

<details>
<summary><h3>Batch 3 — solana-devnet (<code>16423721717087811551</code>)</h3></summary>


### Call 1 — TestReceiver 2.1.0 :: `ApproveSender`

<table>
<tr><th align="left">Target</th><td><code>CbYiUaBi9nx1m3XhADWTdPoN25zeg5qDFBpbEfWKmrCL</code></td></tr>
<tr><th align="left">Value</th><td><code>0</code></td></tr>
</table>

**Inputs:**

<table>
<tr><th align="left">Parameter</th><th align="left">Value</th></tr>
<tr><td><b>Params</b><br><code>example_ccip_receiver_v2.SenderParams</code></td><td><table><tr><td><b>chain_selector</b></td><td><code>3016212468291539606</code></td></tr><tr><td><b>remote_sender</b></td><td><code>0x000000000000000000000000c6e670b7027978670d949d34784375f9b6d13f67</code></td></tr></table></td></tr>
<tr><td><b>Config</b> <sub><code>solana.PublicKey</code></sub></td><td><code>8uRiAeyAYax6guFgTNhQ9FaboxttBri23zjKfu9ee8VX</code></td></tr>
<tr><td><b>Authority</b> <sub><code>solana.PublicKey</code></sub></td><td><code>GoFoFfEDgALWRTw5dSY3VZQSwbFpvBEhDv1sFAWzYpbf</code></td></tr>
</table>

**Accounts:**

<table>
<tr><th>#</th><th align="left">Account</th><th align="left">Role</th><th align="left">Input</th></tr>
<tr><td>0</td><td><code>8uRiAeyAYax6guFgTNhQ9FaboxttBri23zjKfu9ee8VX</code></td><td><b>WRITE</b></td><td>Config</td></tr>
<tr><td>1</td><td><code>GoFoFfEDgALWRTw5dSY3VZQSwbFpvBEhDv1sFAWzYpbf</code></td><td><b>WRITE</b>, <b>SIGN</b></td><td>Authority</td></tr>
<tr><td>2</td><td><code>SysvarRent111111111111111111111111111111111</code></td><td>read-only</td><td></td></tr>
</table>

</details>


<details>
<summary>JSON</summary>

```json
{"schemaVersion":1,"domain":"ccip","environment":"mainnet","batches":[{"chainSelector":5009297550715157269,"chainName":"ethereum-mainnet","annotations":[{"name":"batch.note","type":"string","value":"first batch"}],"calls":[{"to":"0x1111111111111111111111111111111111111111","name":"setRateLimiterConfig","contractType":"OnRamp","contractVersion":"v1.5.0","data":"0xdeadbeef01","additionalFields":{"value":1500000000000000000},"inputs":[{"name":"target","type":"address","display":"0xAbCdEf1234567890abcdef1234567890abcdef12","annotations":[{"name":"label","type":"string","value":"destination contract"}]},{"name":"amount","type":"uint256","display":"1,000,000,000,000,000,000"},{"name":"enabled","type":"bool","display":"true"},{"name":"proof","type":"bytes","display":"0xdeadbeef"},{"name":"destChainConfigArgs","type":"((uint64,(bool,uint16,uint32,uint32,uint32,uint8,uint8,uint16,uint32,uint16,uint16,bytes4,bool,uint16,uint32,uint32,uint64,uint32,uint32))[])","display":"[\n  {\n    \"DestChainSelector\": \"aptos-testnet (743186221051783445)\",\n    \"DestChainConfig\": {\n      \"IsEnabled\": true,\n      \"MaxNumberOfTokensPerMsg\": 1,\n      \"MaxDataBytes\": 30000,\n      \"DestGasPerPayloadByteBase\": 0,\n      \"DestDataAvailabilityMultiplierBps\": 0,\n      \"ChainFamilySelector\": \"0xac77ffec\",\n      \"GasMultiplierWeiPerEth\": 1100000000000000000\n    }\n  },\n  {\n    \"DestChainSelector\": \"sui-testnet (9762610643973837292)\",\n    \"DestChainConfig\": {\n      \"IsEnabled\": true,\n      \"MaxNumberOfTokensPerMsg\": 1,\n      \"MaxDataBytes\": 16000,\n      \"DestGasPerPayloadByteBase\": 16,\n      \"DestDataAvailabilityMultiplierBps\": 1,\n      \"ChainFamilySelector\": \"0xc4e05953\",\n      \"GasMultiplierWeiPerEth\": 1100000000000000000\n    }\n  }\n]","annotations":[{"name":"note","type":"string","value":"multi-chain destination configuration"}]}],"annotations":[{"name":"cld.severity","type":"enum","value":"warning"},{"name":"cld.risk","type":"enum","value":"high"},{"name":"ccip.lane","type":"string","value":"ethereum -> arbitrum"},{"name":"cld.diff","type":"diff","value":"0 -> 1,000,000","diff":{"field":"outboundRateLimit","old":"0","new":"1,000,000"}}]},{"to":"0x2222222222222222222222222222222222222222","name":"transfer","contractType":"ERC20","data":"0x","inputs":[{"name":"to","type":"address","display":"0xdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef"},{"name":"value","type":"uint256","display":"500"}],"annotations":[{"name":"memo","type":"string","value":"<img src=x onerror=alert(1)> is escaped"}]}]},{"chainSelector":13264668187771770619,"chainName":"binance_smart_chain-testnet","calls":[{"to":"0x3333333333333333333333333333333333333333","name":"pause","data":"0x","inputs":[]}]},{"chainSelector":16423721717087811551,"chainName":"solana-devnet","calls":[{"to":"CbYiUaBi9nx1m3XhADWTdPoN25zeg5qDFBpbEfWKmrCL","name":"ApproveSender","contractType":"TestReceiver","contractVersion":"2.1.0","data":"0x010203","additionalFields":{"accounts":[{"IsSigner":false,"IsWritable":true,"PublicKey":"8uRiAeyAYax6guFgTNhQ9FaboxttBri23zjKfu9ee8VX"},{"IsSigner":true,"IsWritable":true,"PublicKey":"GoFoFfEDgALWRTw5dSY3VZQSwbFpvBEhDv1sFAWzYpbf"},{"IsSigner":false,"IsWritable":false,"PublicKey":"SysvarRent111111111111111111111111111111111"}],"value":0},"inputs":[{"name":"Params","type":"example_ccip_receiver_v2.SenderParams","display":"{\n  \"chain_selector\": 3016212468291539606,\n  \"remote_sender\": \"0x000000000000000000000000c6e670b7027978670d949d34784375f9b6d13f67\"\n}"},{"name":"Config","type":"solana.PublicKey","display":"8uRiAeyAYax6guFgTNhQ9FaboxttBri23zjKfu9ee8VX"},{"name":"Authority","type":"solana.PublicKey","display":"GoFoFfEDgALWRTw5dSY3VZQSwbFpvBEhDv1sFAWzYpbf"}]}]}]}
```
</details>