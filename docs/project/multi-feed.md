# One consumer, 25 feeds

Deploy VdiConsumer once. Use the same address for BTC/USD, a stock exchange session and a drand beacon. **One call reads one certificate.** Switching feeds changes the call arguments, not the contract address.

## What changes between calls?

| Chosen at deployment | Selected on each read | Checked by the contract |
| --- | --- | --- |
| Network, operator set ID and commitment | Expected feed ID | The signed header matches the network, set and requested feed |
| Shared maximum TTL and observation age | A signed round and its artifacts | Time bounds and the last accepted round for this feed |
| Registry compiled into the contract | A matching SDK profile | Schema hash, aggregation ID and decoding rules for this feed |

BTC/USD and ETH/USD use the same USD schema at scale 8. A schema explains how to decode a number. It does not identify the asset. For a BTC loan, the lending contract must supply the trusted BTC/USD ID. If it lets the borrower choose both the certificate and the expected ID, a valid ETH quote could pass the wrong business check.

## Explore the registry without a wallet

From the repository root, build the SDK. This example uses the public local operator registry created by [local setup](../../README.md#run-a-local-quorum). No running operator or provider request is needed. It prints public metadata only.

```bash
(cd client/aztec-sdk && npm ci && npm run build)
```

Save as `registry.mjs` at the repository root and run `node registry.mjs`.

```js
import { readFileSync } from 'node:fs';
import { execFileSync } from 'node:child_process';
import {
  supportedFeeds, forFeed, vdiV2FeedId, consumerConstructorArgs,
} from './client/aztec-sdk/dist/index.js';

const registry = JSON.parse(readFileSync('quorum/operator_set.json', 'utf8'));
const report = execFileSync('go', [
  'run', './cmd/vdi-commitment', '../quorum/operator_set.json',
], { cwd: 'oracle', encoding: 'utf8' });
const match = report.match(/operator_set_commitment:\s*(0x[\da-f]+)/i);
if (!match) throw Error('Missing commitment');
export const policy = {
  network: '{"ecosystem":"aztec","network":"testnet","deployment":"vdi-test"}',
  operatorSetId: registry.id,
  operatorSetCommitment: BigInt(match[1]),
  publicKeys: registry.operators.sort((a, b) => a.id - b.id)
    .map(op => op.pk_x + op.pk_y.slice(2)),
  maxTtl: 2400n, maxAge: 600n,
};

const deployArgs = await consumerConstructorArgs(policy);
console.log('Constructor arguments:', deployArgs.length);
console.log('Supported feeds:', supportedFeeds.length);
const hex = bytes => Buffer.from(bytes).toString('hex');
for (const name of ['BTC/USD', 'ETH/USD', 'NYSE/MARKET_STATUS', 'DRAND/QUICKNET']) {
  const config = forFeed(policy, name);
  console.log(name, config.profile.kind,
    hex(await vdiV2FeedId(name)), hex(config.schemaHash));
}
```

Expect **5 constructor arguments** and **25 supported feeds**. The first two rows have different feed IDs and identical schema hashes. This checks the local registry, not the availability of a quote. For a different network use its authenticated public configuration, not these local defaults.

## Read three types at one address

In your application, use the installed SDK and a connected wallet. The [deployment walkthrough](../integration.md) supplies the trusted policy, bound consumer, client and sender. This example only simulates calls.

```js
import { Fr } from '@aztec-labs/aztec.js/fields';
import { Capsule } from '@aztec-labs/aztec.js/tx';
import { buildVdiCapsule } from '@vdi-protocol/aztec-sdk';
import { forFeed, decodeConsumerResult } from '@vdi-protocol/aztec-sdk';

async function read(name) {
  const config = forFeed(policy, name);
  const prepared = await client.prepare(config);
  const { header } = prepared;
  const { result } = await consumer.methods.consume_from_capsule(prepared.expectedFeed)
    .with({ capsules: [buildVdiCapsule(consumer.address, from, prepared, { Fr, Capsule })] }).simulate({ from });
  return {
    vdiRound: header.roundId,
    answer: decodeConsumerResult(config.profile, result),
  };
}

for (const name of ['BTC/USD', 'NYSE/MARKET_STATUS', 'DRAND/QUICKNET']) {
  const { vdiRound, answer } = await read(name);
  console.log(name, 'VDI round', vdiRound);
  if (answer.kind === 'uint') {
    console.log('Mantissa', answer.value, 'scale', answer.scale);
  } else if (answer.kind === 'market_status') {
    console.log('Regular session open:', answer.status === 'open');
  } else {
    console.log('Beacon round', answer.round, 'randomness', answer.randomness);
  }
}
```

A failed read is not a zero price or a closed market. Do not use simulation output to authorize settlement. Enforce the decision on the private result in the same transaction. The drand round identifies a beacon, not the VDI replay cursor.

## Check independent rounds

```js
import { vdiV2FeedId } from '@vdi-protocol/aztec-sdk';

async function lastAccepted(name) {
  const id = Array.from(await vdiV2FeedId(name));
  return (await consumer.methods.last_round(id).simulate({ from })).result;
}
console.log(await lastAccepted('BTC/USD'), await lastAccepted('ETH/USD'));
```

On a fresh instance both return `0n`. Simulation does not change them. Here is what happens after successful submissions, assuming valid signatures and fresh observations:

| Request | BTC cursor | ETH cursor | Outcome |
| --- | ---: | ---: | --- |
| BTC round 42 | 42 | 0 | First BTC read |
| ETH round 41 | 42 | 41 | Allowed even though BTC is at 42 |
| BTC round 42, same digest | 42 | 41 | Reuse allowed |
| BTC round 41 | 42 | 41 | Rejected as a rollback |
| BTC certificate with ETH expected ID | 42 | 41 | Rejected before updating either feed |

The [contract tests](../../contracts/aztec/vdi_consumer/vdi_consumer_test/src/lib.nr) exercise the two independent cursors and the substitution case. For the complete ABI see [Aztec consumer](../../contracts/aztec/vdi_consumer/README.md). For a new feed or schema see [registry changes](registry.md).
