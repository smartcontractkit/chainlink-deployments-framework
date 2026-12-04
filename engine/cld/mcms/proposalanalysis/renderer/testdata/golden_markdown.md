## Proposal — ccip (mainnet)


<details>
<summary><h3>Batch 1 — ethereum-mainnet (<code>5009297550715157269</code>)</h3></summary>



_Annotations:_
- batch.note: first batch

#### Call 1

- [ ] **OnRamp v1.5.0** `setRateLimiterConfig` ⚠ **warning** 🔴 risk: **high**

**Target:** `0x1111111111111111111111111111111111111111`

**Inputs:**

- **`target`** (`address`):
  <details open>
  <summary>Value</summary>

  ```text
  0xAbCdEf1234567890abcdef1234567890abcdef12
  ```
  </details>
  - _label: destination contract_
- **`amount`** (`uint256`):
  <details open>
  <summary>Value</summary>

  ```text
  1,000,000,000,000,000,000
  ```
  </details>
- **`enabled`** (`bool`):
  <details open>
  <summary>Value</summary>

  ```text
  true
  ```
  </details>
- **`proof`** (`bytes`):
  <details open>
  <summary>Value</summary>

  ```text
  0xdeadbeef
  ```
  </details>
- **`destChainConfigArgs`** (`((uint64,(bool,uint16,uint32,uint32,uint32,uint8,uint8,uint16,uint32,uint16,uint16,bytes4,bool,uint16,uint32,uint32,uint64,uint32,uint32))[])`):
  <details open>
  <summary>Value</summary>

  ```text
  [
    {
      "DestChainSelector": "aptos-testnet (743186221051783445)",
      "DestChainConfig": {
        "IsEnabled": true,
        "MaxNumberOfTokensPerMsg": 1,
        "MaxDataBytes": 30000,
        "DestGasPerPayloadByteBase": 0,
        "DestDataAvailabilityMultiplierBps": 0,
        "ChainFamilySelector": "0xac77ffec",
        "GasMultiplierWeiPerEth": 1100000000000000000
      }
    },
    {
      "DestChainSelector": "sui-testnet (9762610643973837292)",
      "DestChainConfig": {
        "IsEnabled": true,
        "MaxNumberOfTokensPerMsg": 1,
        "MaxDataBytes": 16000,
        "DestGasPerPayloadByteBase": 16,
        "DestDataAvailabilityMultiplierBps": 1,
        "ChainFamilySelector": "0xc4e05953",
        "GasMultiplierWeiPerEth": 1100000000000000000
      }
    }
  ]
  ```
  </details>
  - _note: multi-chain destination configuration_


**Changes:**

- **outboundRateLimit:** ~~0~~ -> **1,000,000**


_Annotations:_
- ccip.lane: ethereum -> arbitrum


#### Call 2

- [ ] **ERC20** `transfer`

**Target:** `0x2222222222222222222222222222222222222222`

**Inputs:**

- **`to`** (`address`):
  <details open>
  <summary>Value</summary>

  ```text
  0xdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef
  ```
  </details>
- **`value`** (`uint256`):
  <details open>
  <summary>Value</summary>

  ```text
  500
  ```
  </details>


</details>

<details>
<summary><h3>Batch 2 — binance_smart_chain-testnet (<code>13264668187771770619</code>)</h3></summary>


#### Call 1

- [ ] `pause`

**Target:** `0x3333333333333333333333333333333333333333`

</details>


<details>
<summary>JSON</summary>

```json
{"schemaVersion":1,"domain":"ccip","environment":"mainnet","batches":[{"chainSelector":5009297550715157269,"chainName":"ethereum-mainnet","annotations":[{"name":"batch.note","type":"string","value":"first batch"}],"calls":[{"to":"0x1111111111111111111111111111111111111111","name":"setRateLimiterConfig","contractType":"OnRamp","contractVersion":"v1.5.0","data":"0x","inputs":[{"name":"target","type":"address","display":"0xAbCdEf1234567890abcdef1234567890abcdef12","annotations":[{"name":"label","type":"string","value":"destination contract"}]},{"name":"amount","type":"uint256","display":"1,000,000,000,000,000,000"},{"name":"enabled","type":"bool","display":"true"},{"name":"proof","type":"bytes","display":"0xdeadbeef"},{"name":"destChainConfigArgs","type":"((uint64,(bool,uint16,uint32,uint32,uint32,uint8,uint8,uint16,uint32,uint16,uint16,bytes4,bool,uint16,uint32,uint32,uint64,uint32,uint32))[])","display":"[\n  {\n    \"DestChainSelector\": \"aptos-testnet (743186221051783445)\",\n    \"DestChainConfig\": {\n      \"IsEnabled\": true,\n      \"MaxNumberOfTokensPerMsg\": 1,\n      \"MaxDataBytes\": 30000,\n      \"DestGasPerPayloadByteBase\": 0,\n      \"DestDataAvailabilityMultiplierBps\": 0,\n      \"ChainFamilySelector\": \"0xac77ffec\",\n      \"GasMultiplierWeiPerEth\": 1100000000000000000\n    }\n  },\n  {\n    \"DestChainSelector\": \"sui-testnet (9762610643973837292)\",\n    \"DestChainConfig\": {\n      \"IsEnabled\": true,\n      \"MaxNumberOfTokensPerMsg\": 1,\n      \"MaxDataBytes\": 16000,\n      \"DestGasPerPayloadByteBase\": 16,\n      \"DestDataAvailabilityMultiplierBps\": 1,\n      \"ChainFamilySelector\": \"0xc4e05953\",\n      \"GasMultiplierWeiPerEth\": 1100000000000000000\n    }\n  }\n]","annotations":[{"name":"note","type":"string","value":"multi-chain destination configuration"}]}],"annotations":[{"name":"cld.severity","type":"enum","value":"warning"},{"name":"cld.risk","type":"enum","value":"high"},{"name":"ccip.lane","type":"string","value":"ethereum -> arbitrum"},{"name":"cld.diff","type":"diff","value":"0 -> 1,000,000","diff":{"field":"outboundRateLimit","old":"0","new":"1,000,000"}}]},{"to":"0x2222222222222222222222222222222222222222","name":"transfer","contractType":"ERC20","data":"0x","inputs":[{"name":"to","type":"address","display":"0xdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef"},{"name":"value","type":"uint256","display":"500"}]}]},{"chainSelector":13264668187771770619,"chainName":"binance_smart_chain-testnet","calls":[{"to":"0x3333333333333333333333333333333333333333","name":"pause","data":"0x","inputs":[]}]}]}
```
</details>