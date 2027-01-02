# Aztec Capsules

The wallet supplies the certificate through PXE. The only private read on VdiConsumer is `consume_from_capsule(expected_feed)`. The expected ID comes from the application, not the certificate. There is no alternate method accepting raw certificate arguments.

## Aztec testnet · VDI 0.3.0

- VdiConsumer: `0x10d378d5c55e3277904e799f19d146ead8b5de83e682f776b16f6ef33c53cd36`
- Contract class: `0x0e80d7402e5916bd157fac9262776292ffe3c86e7307bdda8fce142ab34060a8`
- Deployment transaction: `0x1e76b0c0e4e3100650d89d1b64a430cede49d2ce2bc7361ec44c2892901315ee` (finalized, block 138531)
- Operator set 200 · 3 of 5 · max TTL 2400 s · max observation age 1800 s
- Commitment: `0x1882800b99fe37b401634230a8ed00810bab3358bbd023c554ef7a331205dfdf`

Use the [SDK preset](../../client/aztec-sdk/src/testnet.ts) and [generated binding](../../contracts/README.md). Supply a connected wallet, the binding and an Explorer API base URL ending in /api that serves set 200. An HTTP endpoint is not a source of trusted keys. The descriptor in this deployment ends with a literal slash; do not normalize it.

```js
import { AztecAddress } from '@aztec-labs/aztec.js/addresses';
import { aztecTestnet, VdiClient } from '@vdi-protocol/aztec-sdk';

const policy = aztecTestnet.policy;
const client = new VdiClient(explorerApiUrl);
const consumer = VdiConsumerContract.at(AztecAddress.fromStringUnsafe(aztecTestnet.address), wallet);
```

## Read BTC/USD directly

Use Aztec.js 6.2.0 and the [deployment policy and consumer binding](../integration.md). Here `from` is your account address, `consumer` is the bound contract and `client` is a VdiClient pointing at an operator or Explorer API.

```js
import { Fr } from '@aztec-labs/aztec.js/fields';
import { Capsule } from '@aztec-labs/aztec.js/tx';
import { createCapsuleClient, vdiV2FeedId, forFeed, decodeConsumerResult } from '@vdi-protocol/aztec-sdk';

const vdi = createCapsuleClient(client, policy, { Fr, Capsule });
const name = 'BTC/USD';
const capsule = await vdi.getCapsule(name, { consumer: consumer.address, scope: from });
const expected = Array.from(await vdiV2FeedId(name));
const read = consumer.methods.consume_from_capsule(expected).with({ capsules: [capsule] });
const { result } = await read.simulate({ from });
console.log(decodeConsumerResult(forFeed(policy, name).profile, result));
```

Simulation does not update state. To submit the read, call `await read.send({ from })`. Enforce financial decisions inside the private transaction, not against a preview or simulation in JavaScript.

## Two prices inside one dApp

The [example contract](../../contracts/aztec/vdi_consumer/vdi_example/src/main.nr) calls the consumer twice. Its BTC and ETH IDs are fixed. In a real application also pin the trusted consumer address instead of letting a borrower choose a verifier.

Here `app` is the deployed VdiExample binding. The capsule target stays the **consumer**. The scope changes to **the immediate caller**, now the dApp. Include that scope when simulating and submitting with the embedded wallet.

```js
const capsules = await Promise.all(['BTC/USD', 'ETH/USD'].map(name =>
  vdi.getCapsule(name, { consumer: consumer.address, scope: app.address })
));
const pair = app.methods.prices(consumer.address).with({ capsules });
const options = { from, additionalScopes: [app.address] };
const { result: [btc, eth] } = await pair.simulate(options);
console.log('USD mantissas, scale 8', btc, eth);
const { receipt } = await pair.send(options);
console.log(receipt.txHash);
```

## What PXE looks up

The lookup key is the consumer address, the big-endian 32-byte feed ID as a Field, and the caller scope. Feed IDs have a zero prefix. BTC and ETH occupy different slots even when their schema hashes match. Two rounds of the same feed cannot share the same slot and scope in one request.

The [SDK](../../client/aztec-sdk/src/capsule.ts) serializes 884 fields in [Noir order](../../contracts/aztec/vdi_consumer/vdi_consumer_contract/src/capsule.nr). PXE supplies untrusted witness data. The circuit verifies the signed header, quorum and artifacts; the public call checks block time and per-feed replay state. The decoded return stays private, but the public cursor and digest can link a read to a published round.

| Failure | Check |
| --- | --- |
| Missing capsule | Attach it to this interaction and match target, feed and scope |
| Scope not allowed | Include the expected dApp address in additionalScopes, not an arbitrary address from the API |
| Invalid attestation | Check the trusted registry, network descriptor, schema and exact signed bytes |
| Stale or older round | Fetch a fresh certificate and rebuild the capsule; do not reset the cursor |
