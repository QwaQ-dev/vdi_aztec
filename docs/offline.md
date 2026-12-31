# Try V2 offline

No provider credentials, wallet, Go toolchain or live server required. Use Node ≥24.15 and npm from the repository root. After installing dependencies the example runs entirely offline.

```bash
(cd client/typescript && npm ci && npm run build)
```

Save as `offline.mjs` in the repository root and run `node offline.mjs`. This reads a frozen AZTEC/USD test vector and turns the certificate into eight capsule components plus the expected feed ID.

```js
import { readFileSync } from 'node:fs';
import { prepareConsumption } from './client/typescript/dist/index.js';

const fixture = JSON.parse(readFileSync('spec/v2-vectors.json', 'utf8'));
const v = fixture.vectors[0];
const q = fixture.quorum_vector;
const bytes = hex => Buffer.from(hex.slice(2), 'hex');
const base64 = hex => bytes(hex).toString('base64');
const wire = {
  header: base64(v.header_hex),
  certificate: base64(q.certificate_hex),
  valueCbor: base64(v.value_cbor_hex),
  schemaCbor: base64(v.schema_cbor_hex),
  manifestCbor: base64(v.manifest_cbor_hex),
};
const config = {
  network: v.network_descriptor, feed: 'AZTEC/USD',
  profile: { kind: 'uint', scale: 6 },
  schemaHash: bytes(v.schema_hash_hex),
  operatorSetId: 100, publicKeys: q.public_keys_hex,
  operatorSetCommitment: BigInt(q.operator_set_commitment_hex),
  aggregationId: 1, maxTtl: 600n, maxAge: 600n,
};
const { header, preview, args } = await prepareConsumption(
  wire, config, { now: 1767000030n },
);
console.log(header.roundId, preview, args.length);
```

Expect round **1n**, a uint preview of **123456789n** at scale **6** (123.456789 USD), and **9** SDK components (not contract arguments). Change the fixture clock to `1767000320n` and run again: the SDK should reject the expired certificate.

The fixed clock and public test keys are only for replaying this fixture. This historical fixture uses scale 6. The compiled AZTEC/USD policy requires scale 8, so do not submit the fixture to the contract. Never override the clock in a live client. This checks encoding and policy, not signatures. Continue with [a local BTC/USD read](integration.md) or [contract tests](testing.md).
