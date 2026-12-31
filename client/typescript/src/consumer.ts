import { feedPolicies } from "./feeds.js";
import {
  encodeCanonicalCBOR, decodeAttestationV2Header, vdiV2FeedId, vdiV2NetworkId, vdiV2SchemaHash,
  vdiV2SourceCommitment, vdiV2ValueHash,
} from "./attestation-v2.js";

export type FeedProfile =
  | { kind: "uint"; scale: number }
  | { kind: "market_status" }
  | { kind: "drand_mainnet" | "drand_quicknet" };

export interface ConsumerDeployment {
  network: string;
  operatorSetId: number;
  operatorSetCommitment: bigint;
  /** Five ordered, trusted 0x-prefixed affine x||y keys. */
  publicKeys: readonly string[];
  maxTtl: bigint;
  maxAge: bigint;
}

export interface ConsumerConfig extends ConsumerDeployment {
  feed: string;
  profile: FeedProfile;
  schemaHash: Uint8Array;
  aggregationId: number;
}

export type SupportedFeed = keyof typeof feedPolicies;
export const supportedFeeds = Object.freeze(Object.keys(feedPolicies) as SupportedFeed[]);

export function forFeed(deployment: ConsumerDeployment, feed: SupportedFeed): ConsumerConfig {
  check(Object.hasOwn(feedPolicies, feed), "Unsupported consumer feed");
  const { profile, aggregationId, schema } = feedPolicies[feed];
  const schemaHash = Uint8Array.from(schema.match(/../g)!, pair => parseInt(pair, 16));
  return { ...deployment, feed, profile: { ...profile }, aggregationId, schemaHash };
}

export interface AttestationWire {
  header: string;
  certificate: string;
  value_cbor?: string;
  valueCbor?: string;
  schema_cbor?: string;
  schemaCbor?: string;
  manifest_cbor?: string | null;
  manifestCbor?: string | null;
}

const FR = 0x30644e72e131a029b85045b68181585d2833e84879b9709143e1f593f0000001n;
const ORDER = 0x30644e72e131a029b85045b68181585d97816a916871ca8d3c208c16d87cfd47n;
const MAX64 = (1n << 64n) - 1n;
const kinds = { uint: 0, market_status: 1, drand_mainnet: 2, drand_quicknet: 3 };
const statuses = ["pre_market", "open", "post_market", "closed", "halted", "unknown"] as const;
export type MarketStatus = typeof statuses[number];
export type ConsumerResult =
  | { kind: "uint"; value: bigint; scale: number }
  | { kind: "market_status"; status: MarketStatus }
  | { kind: "drand_mainnet" | "drand_quicknet"; round: bigint; randomness: Uint8Array };

function check(ok: unknown, message: string): asserts ok {
  if (!ok) throw new Error(message);
}
function equal(a: Uint8Array, b: Uint8Array, name: string) {
  check(a.length === b.length && a.every((v, i) => v === b[i]), name + " mismatch");
}
function bytes(raw: string | undefined | null, max: number, name: string) {
  check(typeof raw === "string" && raw.length <= 4 * Math.ceil(max / 3), "Invalid " + name);
  const decoded = atob(raw);
  check(decoded.length <= max && btoa(decoded) === raw, "Invalid " + name);
  return Uint8Array.from(decoded, c => c.charCodeAt(0));
}
function padded(b: Uint8Array, size: number) {
  const out = new Uint8Array(size);
  out.set(b);
  return Array.from(out);
}
function uint64(n: bigint) {
  check(typeof n === "bigint" && n > 0n && n <= MAX64, "Expected positive u64");
  return n;
}
function byte(n: number) {
  check(Number.isInteger(n) && n >= 0 && n <= 255, "Expected u8");
  return n;
}
function operatorKeys(keys: readonly string[]) {
  check(keys.length === 5 && new Set(keys.map(k => k.toLowerCase())).size === 5, "Expected five distinct keys");
  return keys.map(key => {
    check(/^0x[0-9a-f]{128}$/i.test(key), "Invalid operator key encoding");
    const x = BigInt(key.slice(0, 66)), y = BigInt("0x" + key.slice(66));
    check(x < FR && y < FR && (y*y - x*x*x + 17n) % FR === 0n, "Invalid operator point");
    return [x, y];
  });
}

function validateDeployment(config: ConsumerDeployment) {
  const { operatorSetId, operatorSetCommitment } = config;
  const keys = operatorKeys(config.publicKeys);
  check(Number.isInteger(operatorSetId) && operatorSetId >= 0 && operatorSetId <= 0xffffffff, "Invalid set id");
  check(operatorSetCommitment > 0n && operatorSetCommitment < FR, "Invalid set commitment");
  uint64(config.maxTtl);
  uint64(config.maxAge);
  return keys;
}

async function validateConfig(config: ConsumerConfig) {
  const keys = validateDeployment(config);
  const { profile, schemaHash } = config;
  check(schemaHash.length === 32 && Object.hasOwn(kinds, profile.kind), "Invalid schema or profile");
  if (profile.kind === "drand_mainnet" || profile.kind === "drand_quicknet") {
    check(config.feed === (profile.kind === "drand_mainnet" ? "DRAND/MAINNET" : "DRAND/QUICKNET"), "Wrong drand chain");
  }
  byte(config.aggregationId);
  if (profile.kind === "uint") byte(profile.scale);
  const [networkId, feedId] = await Promise.all([vdiV2NetworkId(config.network), vdiV2FeedId(config.feed)]);
  return { keys, networkId, feedId };
}

/** Positional arguments for VdiConsumer.deploy(wallet, ...args). */
export async function consumerConstructorArgs(config: ConsumerDeployment) {
  validateDeployment(config);
  return [Array.from(await vdiV2NetworkId(config.network)), config.operatorSetId,
    config.operatorSetCommitment, config.maxTtl, config.maxAge] as const;
}

export function decodeConsumerResult(profile: FeedProfile, result: readonly [bigint, readonly (number | bigint)[] | Uint8Array]): ConsumerResult {
  const [n, raw] = result;
  check(typeof n === "bigint" && n >= 0n && n <= MAX64 && raw.length === 32, "Invalid consumer result");
  const randomness = Uint8Array.from(Array.from(raw as ArrayLike<number | bigint>, v => byte(Number(v))));
  if (profile.kind === "drand_mainnet" || profile.kind === "drand_quicknet") {
    return { kind: profile.kind, round: uint64(n), randomness };
  }
  check(randomness.every(v => v === 0), "Unexpected randomness");
  if (profile.kind === "uint") return { kind: "uint", value: n, scale: byte(profile.scale) };
  const status = statuses[Number(n) - 1];
  check(status, "Invalid market status");
  return { kind: "market_status", status };
}

export interface PreflightOptions {
  now?: bigint;
  /** Inclusive floor: the same signed round may be read again while fresh. */
  lastRound?: bigint;
}

/** Structural and commitment preflight only. The contract verifies signatures and live state. */
export async function prepareConsumption(wire: AttestationWire, config: ConsumerConfig, options: PreflightOptions = {}) {
  const raw = bytes(wire.header, 217, "header");
  const header = decodeAttestationV2Header(raw);
  const cert = bytes(wire.certificate, 410, "certificate");
  equal(raw, cert.subarray(0, 217), "Certificate header");
  const bitmap = cert[217]!;
  const indices = [0, 1, 2, 3, 4].filter(i => bitmap & (1 << i));
  check(cert.length === 410 && bitmap < 32 && indices.length === 3, "Expected exact 3-of-5 certificate");
  const limbs = indices.map((_, i) => {
    const part = (offset: number) => cert.subarray(218 + i*64 + offset, 234 + i*64 + offset)
      .reduce((n, b) => (n << 8n) | BigInt(b), 0n);
    const lo = part(16), hi = part(0), elo = part(48), ehi = part(32);
    const s = hi << 128n | lo, e = ehi << 128n | elo;
    check(s > 0n && s < ORDER && e > 0n && e < FR, "Invalid signature scalar");
    return [lo, hi, elo, ehi];
  });
  const value = bytes(wire.value_cbor ?? wire.valueCbor, 384, "value");
  const manifest = bytes(wire.manifest_cbor ?? wire.manifestCbor ?? "", 256, "manifest");
  const schema = wire.schema_cbor ?? wire.schemaCbor;
  const { keys, networkId, feedId } = await validateConfig(config);
  equal(header.networkId, networkId, "Network");
  equal(header.feedId, feedId, "Feed");
  equal(header.schemaHash, config.schemaHash, "Schema");
  if (schema !== undefined) equal(header.schemaHash, await vdiV2SchemaHash(bytes(schema, 65536, "schema")), "Schema document");
  check(header.suiteId === 1 && header.operatorSetId === config.operatorSetId &&
    header.aggregationId === config.aggregationId && header.sourceCount > 0 && value.length > 0, "Invalid header policy");
  const now = options.now ?? BigInt(Math.floor(Date.now() / 1000));
  check(header.issuedAt <= now && now < header.validUntil && now - header.observedAt <= config.maxAge &&
    header.validUntil - header.issuedAt <= config.maxTtl, "Invalid freshness or TTL");
  check(header.roundId > 0n && header.roundId >= (options.lastRound ?? 0n), "Older round");
  equal(header.valueHash, await vdiV2ValueHash(header.schemaHash, value), "Value commitment");
  equal(header.sourceCommitment, await vdiV2SourceCommitment(manifest), "Source commitment");
  const args = [Array.from(raw), keys, indices, limbs,
    padded(value, 384), value.length, padded(manifest, 256), manifest.length, Array.from(feedId)] as const;
  const preview = await decodeFeedValue(config.profile, value);
  return { header, args, preview, expectedFeed: args[8] };
}

export class VdiClient {
  constructor(private readonly baseUrl: string, private readonly transport: typeof fetch = globalThis.fetch) {}

  /** Use the operator origin or Explorer origin + /api as baseUrl. */
  async prepare(config: ConsumerConfig, options: PreflightOptions & { round?: bigint; signal?: AbortSignal } = {}) {
    const segments = config.feed.split("/");
    check(segments.every(s => s && s !== "." && s !== ".."), "Invalid feed path");
    const path = segments.map(encodeURIComponent).join("/");
    const round = options.round === undefined ? "latest" : uint64(options.round).toString();
    const url = this.baseUrl.replace(/\/+$/, "") + "/v2/attestations/" + path + "/" + round;
    const response = await this.transport(url, { signal: options.signal ?? AbortSignal.timeout(10000) });
    check(response.ok, "VDI API HTTP " + response.status);
    const prepared = await prepareConsumption(await response.json(), config, options);
    check(options.round === undefined || prepared.header.roundId === options.round, "Round mismatch");
    return prepared;
  }
}

/** Decode only the three registry schemas. This does not authenticate the input. */
export async function decodeFeedValue(profile: FeedProfile, input: Uint8Array): Promise<ConsumerResult> {
  check(input.length > 0 && input.length <= 384, "Invalid value size");
  let pos = 0;
  function take(length: number) {
    check(pos + length <= input.length, "Truncated CBOR");
    const start = pos;
    pos += length;
    return Uint8Array.from(input.subarray(start, pos));
  }
  function expectBytes(expected: Uint8Array) {
    equal(take(expected.length), expected, "Canonical CBOR");
  }
  function expectText(text: string) {
    expectBytes(encodeCanonicalCBOR(text));
  }
  function unsigned() {
    const start = pos;
    const tag = take(1)[0]!;
    check(tag <= 27, "Expected unsigned integer");
    const n = tag < 24 ? BigInt(tag) : take(1 << (tag - 24)).reduce((v, b) => v * 256n + BigInt(b), 0n);
    equal(input.subarray(start, pos), encodeCanonicalCBOR(n), "Canonical integer");
    return n;
  }
  function byteString(length: number) {
    expectBytes(length === 0 ? Uint8Array.of(64) : Uint8Array.of(88, length));
    return take(length);
  }
  if (profile.kind === "market_status") {
    const status = statuses.find(s => {
      const encoded = encodeCanonicalCBOR(s);
      return encoded.length === input.length && encoded.every((b, i) => b === input[i]);
    });
    check(status, "Invalid market status");
    return { kind: profile.kind, status };
  }
  if (profile.kind === "uint") {
    expectBytes(Uint8Array.of(0xa2));
    expectText("scale");
    check(unsigned() === BigInt(byte(profile.scale)), "Scale mismatch");
    expectText("value");
    const value = unsigned();
    check(pos === input.length, "Trailing CBOR data");
    return { kind: profile.kind, value, scale: profile.scale };
  }
  const mainnet = profile.kind === "drand_mainnet";
  expectBytes(Uint8Array.of(0xa6));
  expectText("round");
  const round = uint64(unsigned());
  expectText("verified");
  expectBytes(Uint8Array.of(0xf5));
  expectText("signature");
  const signature = byteString(mainnet ? 96 : 48);
  expectText("chain_hash");
  expectText(mainnet ? "8990e7a9aaed2ffed73dbd7092123d6f289930540d7651336225dc172e51b2ce"
    : "52db9ba70e0cc0f6eaf7803dd07447a1f5477735fd3f661792ba94600c84e971");
  expectText("randomness");
  const randomness = byteString(32);
  expectText("previous_signature");
  byteString(mainnet ? (round === 1n ? 32 : 96) : 0);
  check(pos === input.length, "Trailing CBOR data");
  equal(randomness, new Uint8Array(await crypto.subtle.digest("SHA-256", signature)), "Beacon randomness");
  return { kind: profile.kind, round, randomness };
}
