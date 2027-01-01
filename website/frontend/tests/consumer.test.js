import { expect, test } from 'vitest';
import { readFileSync } from 'node:fs';
import { feedFreshness, toConsumerInputs } from '../src/api/vdiApi.js';

const { quorum_vector: q, vectors } = JSON.parse(readFileSync('../../spec/v2-vectors.json', 'utf8'));
const cert = Buffer.from(q.certificate_hex.slice(2), 'hex');
const base64 = (hex) => Buffer.from(hex.slice(2), 'hex').toString('base64');
const expectedFeed = Buffer.from(vectors[0].header_hex.slice(2), "hex").subarray(50, 82);
const att = {
  header: cert.subarray(0, 217).toString('base64'),
  certificate: cert.toString('base64'),
  valueCbor: base64(vectors[0].value_cbor_hex),
  manifestCbor: base64(vectors[0].manifest_cbor_hex),
};

test('Explorer bytes map to Noir witnesses without display-value conversion', () => {
  const w = toConsumerInputs({ ...att, value: 'wrong' }, q.public_keys_hex, expectedFeed);
  expect(w.expected_feed).toEqual([...expectedFeed]);
  expect(() => toConsumerInputs(att, q.public_keys_hex, new Uint8Array(32))).toThrow('Expected feed mismatch');
  expect(w.indices).toEqual(q.signer_indices);
  expect(w.value_len).toBe(19);
  expect(w.manifest_len).toBe(20);
  expect(w.value).toHaveLength(384);
  expect(w.manifest).toHaveLength(256);
  expect(w.keys.map(([x,y]) => (x << 256n) | y)).toEqual(q.public_keys_hex.map(BigInt));
  expect(w.limbs.map(([a,b,c,d]) => (b << 384n) | (a << 256n) | (d << 128n) | c))
    .toEqual(q.signatures_hex.map(BigInt));
});

test('reject mismatched headers, unused bitmap bits and trailing bytes', () => {
  const bad = Buffer.from(cert);
  bad[217] |= 128;
  for (const patch of [{ header: '' }, { certificate: bad.toString('base64') },
    { certificate: Buffer.concat([cert, Buffer.alloc(1)]).toString('base64') }]) {
    expect(() => toConsumerInputs({ ...att, ...patch }, q.public_keys_hex, expectedFeed)).toThrow();
  }
});

test('transport preserves chained beacon bytes and enforces the extended bound', () => {
  const encode = (size) => Buffer.alloc(size, 42).toString('base64');
  const inputs = (size) => toConsumerInputs({ ...att, valueCbor: encode(size) }, q.public_keys_hex, expectedFeed);
  expect(inputs(369).value_len).toBe(369);
  expect(inputs(369).value.slice(368, 370)).toEqual([42, 0]);
  expect(() => inputs(385)).toThrow();
});

test('distinguishes certificate validity from implementation and connectivity', () => {
  const start = Date.parse('2026-01-01T00:00:00Z');
  const result = { status: 'fulfilled', value: {
    issuedAt: new Date(start).toISOString(), validUntil: new Date(start + 1000).toISOString(),
  } };
  expect(feedFreshness({}, result, start - 1)).toBe('Not yet valid');
  expect(feedFreshness({}, result, start)).toBe('Valid');
  expect(feedFreshness({}, result, start + 1000)).toBe('Expired');
  expect(feedFreshness({}, { status: 'rejected' })).toBe('Unavailable');
  expect(feedFreshness({}, { status: 'fulfilled', value: null })).toBe('No data');
  expect(feedFreshness({ status: 'disabled' }, result, start)).toBe('Disabled');
});

test('feed age can expire before the signature', () => {
  const at = Date.UTC(2026, 11, 31, 12);
  const result = { status: 'fulfilled', value: {
    observedAt: new Date(at).toISOString(), issuedAt: new Date(at + 2000).toISOString(),
    validUntil: new Date(at + 2400000).toISOString(),
  }};
  expect(feedFreshness({ max_age_seconds: 600 }, result, at + 600000)).toBe('Valid');
  expect(feedFreshness({ max_age_seconds: 600 }, result, at + 601000)).toBe('Stale');
});

test('15-minute numeric rounds use publication age without overriding expiry or observation age', () => {
  const issued = Date.UTC(2026, 11, 31, 12);
  const feed = { category: 'numeric', max_age_seconds: 600 };
  const value = {
    observedAt: new Date(issued - 60000).toISOString(),
    issuedAt: new Date(issued).toISOString(),
    validUntil: new Date(issued + 2400000).toISOString(),
  };
  const status = (ms, tick = 900) => feedFreshness(feed, { status: 'fulfilled', value }, issued + ms, tick);
  expect(status(900000)).toBe('Valid');
  expect(status(900000, 60)).toBe('Stale');
  expect(status(1200000)).toBe('Valid');
  expect(status(1200001)).toBe('Stale');
  expect(status(2400000)).toBe('Expired');
  value.observedAt = new Date(issued - 1200000).toISOString();
  expect(status(900000)).toBe('Stale');
});
