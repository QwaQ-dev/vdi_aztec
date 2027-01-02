# Node.js to Aztec

This example prepares a BTC/USD read against the [local quorum](../README.md#run-a-local-quorum). The first two steps need Node ≥24.15, npm and Go 1.27.5, but no wallet. Run from the repository root.

## 1. Build the SDK and check the public keys

```bash
(cd client/aztec-sdk && npm ci && npm run build)
(cd oracle && go run ./cmd/vdi-commitment ../quorum/operator_set.json)
```

Expect **3 of 5** and a hexadecimal commitment. The registry must come from your own setup or an independently authenticated release. Never obtain both the certificate and your trust policy from the same unchecked HTTP response.

## 2. Prepare a price

Save this as `price.mjs` at the repository root. Run `node price.mjs`. The script reads only the public registry. It uses the exact descriptor string from local Compose, including key order and spacing.

```js
import { readFileSync } from 'node:fs';
import { execFileSync } from 'node:child_process';
import {
  VdiClient, forFeed, consumerConstructorArgs,
} from './client/aztec-sdk/dist/index.js';

const registry = JSON.parse(readFileSync('quorum/operator_set.json', 'utf8'));
const summary = execFileSync('go', [
  'run', './cmd/vdi-commitment', '../quorum/operator_set.json',
], { cwd: 'oracle', encoding: 'utf8' });
const commitment = summary.match(/operator_set_commitment:\s*(0x[\da-f]+)/i);
if (!commitment) throw Error('Missing operator commitment');

export const policy = {
  network: '{"ecosystem":"aztec","network":"testnet","deployment":"vdi-test"}',
  publicKeys: registry.operators.sort((a, b) => a.id - b.id)
    .map(op => op.pk_x + op.pk_y.slice(2)),
  operatorSetId: registry.id,
  operatorSetCommitment: BigInt(commitment[1]),
  maxTtl: 2400n, maxAge: 600n,
};
export const config = forFeed(policy, 'BTC/USD');
export const deployArgs = await consumerConstructorArgs(policy);
export const client = new VdiClient('http://127.0.0.1:8080/api');
const { header, preview } = await client.prepare(config);
if (preview.kind !== 'uint') throw Error('Expected price');
const digits = preview.value.toString().padStart(9, '0');
console.log('Unverified preview', header.roundId,
  digits.slice(0, -8) + '.' + digits.slice(-8), 'USD per BTC');
```

Expect a round and a price with eight decimal places. The SDK checks policy, structure and commitments, **not Schnorr signatures**. Never settle against this output. In a browser app, ship the reviewed public policy instead of importing Node filesystem or process APIs. For package installation see the [SDK guide](../client/aztec-sdk/README.md).

## 3. Connect your Aztec application

[Compile and generate bindings](../contracts/README.md). The following is application code, not another standalone script. Supply your generated VdiConsumerContract, connected wallet and account address (`from`), and the policy, config, client and deployArgs from step 2. Supply existingAddress as an AztecAddress or null. Import the SDK from your installed package. Deploy once for the entire registry; if the consumer already exists, use its trusted instance instead.

```js
import { Fr } from '@aztec-labs/aztec.js/fields';
import { Capsule } from '@aztec-labs/aztec.js/tx';
import { buildVdiCapsule } from '@vdi-protocol/aztec-sdk';
import { decodeConsumerResult, forFeed } from '@vdi-protocol/aztec-sdk';

// Use a trusted AztecAddress for an existing deployment.
// Set existingAddress to null only if you intend to deploy and pay fees.
const consumer = existingAddress
  ? VdiConsumerContract.at(existingAddress, wallet)
  : (await VdiConsumerContract.deploy(wallet, ...deployArgs).send({ from })).contract;
const prepared = await client.prepare(config);
const { header } = prepared;
const call = consumer.methods.consume_from_capsule(prepared.expectedFeed)
    .with({ capsules: [buildVdiCapsule(consumer.address, from, prepared, { Fr, Capsule })] });
const { result } = await call.simulate({ from });
const price = decodeConsumerResult(config.profile, result);
console.log('Simulation', header.roundId, price);

// Submit only when ready to pay fees and update the BTC/USD cursor.
const { receipt } = await call.send({ from });
console.log('Transaction', receipt.txHash);
```

Simulation alone does not change state. For a price-gated action, enforce the comparison on the private result **inside your contract**, not in JavaScript. For example, a 60,000 USD threshold at scale 8 is 6,000,000,000,000. Prevent duplicate claims in application state; the [shared consumer](../contracts/aztec/vdi_consumer/README.md) permits repeat reads.

## 4. Switch feeds without redeploying

```js
const eth = forFeed(policy, 'ETH/USD');
const quote = await client.prepare(eth);
const sim = await consumer.methods.consume_from_capsule(quote.expectedFeed)
    .with({ capsules: [buildVdiCapsule(consumer.address, from, quote, { Fr, Capsule })] }).simulate({ from });
console.log(decodeConsumerResult(eth.profile, sim.result));
```

BTC and ETH have the same numeric schema. The contract still verifies the expected feed ID separately. A calling contract should select that ID itself. The public replay cursor is per feed. See [session and beacon examples](project/multi-feed.md) for other result types.

## 5. Test a specific round

```js
const same = await client.prepare(config, {
  round: header.roundId, lastRound: header.roundId,
});
console.log(same.header.roundId === header.roundId);
```

This should print true while the data remains fresh. A newer accepted round can still invalidate the transaction. Fetch again and re-simulate; never extend expiry to force acceptance. For a complete wallet setup and tests across all four profiles, run the [local E2E](testing.md) and inspect its [working code](../client/aztec-sdk/tests/e2e/live.mjs).
