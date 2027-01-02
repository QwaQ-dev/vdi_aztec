import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import {
  vdiCapsuleFields, forFeed, supportedFeeds, VdiClient, decodeFeedValue, encodeCanonicalCBOR, consumerConstructorArgs, decodeConsumerResult, prepareConsumption,
  type ConsumerConfig, type FeedProfile,
} from "../src/index.js";

const vectors = JSON.parse(readFileSync(new URL("../../../spec/v2-vectors.json", import.meta.url), "utf8"));
const v = vectors.vectors[0], q = vectors.quorum_vector;
const hex = (s: string) => Buffer.from(s.slice(2), "hex");
const b64 = (s: string) => hex(s).toString("base64");
const config: ConsumerConfig = {
  network: v.network_descriptor, feed: "AZTEC/USD", profile: { kind: "uint", scale: 6 },
  schemaHash: hex(v.schema_hash_hex), operatorSetId: 100, publicKeys: q.public_keys_hex,
  operatorSetCommitment: BigInt(q.operator_set_commitment_hex), aggregationId: 1,
  maxTtl: 600n, maxAge: 600n,
};
const wire = {
  header: b64(v.header_hex), certificate: b64(q.certificate_hex), value_cbor: b64(v.value_cbor_hex),
  manifest_cbor: b64(v.manifest_cbor_hex), schema_cbor: b64(v.schema_cbor_hex),
};
const now = 1767000030n;

describe("VdiConsumer", () => {
  it("maps the shared Go certificate to the Noir ABI", async () => {
    const { header, args } = await prepareConsumption(wire, config, { now });
    const [raw, keys, indices, limbs, value, length, manifest, size] = args;
    const {slot, fields} = vdiCapsuleFields({args});
    expect(fields).toHaveLength(884);
    expect(slot).toBe(BigInt("0x" + Buffer.from(header.feedId).toString("hex")));
    expect(fields.slice(0,217)).toEqual(raw.map(BigInt));
    expect(fields[626]).toBe(BigInt(length));
    expect(fields.at(-1)).toBe(BigInt(size));
    expect(args[8]).toEqual([...header.feedId]);
    expect(header.roundId).toBe(1n);
    expect(raw).toEqual([...hex(v.header_hex)]);
    expect(indices).toEqual([0, 2, 4]);
    expect(keys.map(([x,y]) => (x! << 256n) | y!)).toEqual(q.public_keys_hex.map(BigInt));
    expect(limbs.map(([a,b,c,d]) => b! << 384n | a! << 256n | d! << 128n | c!)).toEqual(q.signatures_hex.map(BigInt));
    expect([value.length, length, manifest.length, size]).toEqual([384,19,256,20]);
    expect(value.slice(0, length)).toEqual([...hex(v.value_cbor_hex)]);
    expect(manifest.slice(0, size)).toEqual([...hex(v.manifest_cbor_hex)]);
  });

  it("supports Explorer and operator paths, rejecting a substituted round", async () => {
    const client = new VdiClient("https://example.test/api/", async url => {
      expect(url).toBe("https://example.test/api/v2/attestations/AZTEC/USD/latest");
      return Response.json({ header: wire.header, certificate: wire.certificate,
        manifestCbor: wire.manifest_cbor, valueCbor: wire.value_cbor, value: "ignore" });
    });
    expect((await client.prepare(config, { now })).header.roundId).toBe(1n);
    const operator = new VdiClient("https://example.test", async url => {
      expect(url).toBe("https://example.test/v2/attestations/AZTEC/USD/2");
      return Response.json(wire);
    });
    await expect(operator.prepare(config, { now, round: 2n })).rejects.toThrow("Round mismatch");
  });

  it("allows reuse but rejects rollback, expiry, wrong configuration and altered commitments", async () => {
    await expect(prepareConsumption(wire, config, { now, lastRound: 1n })).resolves.toMatchObject({header: {roundId: 1n}});
    await expect(prepareConsumption(wire, config, { now, lastRound: 2n })).rejects.toThrow("Older round");
    await expect(prepareConsumption(wire, config, { now: 1767000320n })).rejects.toThrow("freshness");
    await expect(prepareConsumption(wire, {...config, feed: "BTC/USD"}, { now })).rejects.toThrow("Feed");
    for (const field of ["value_cbor", "manifest_cbor", "schema_cbor"]) {
      await expect(prepareConsumption({...wire, [field]: "AA=="}, config, { now })).rejects.toThrow("mismatch");
    }
  });

  it("rejects invalid bitmaps, scalars, trailing bytes and duplicate keys", async () => {
    for (const offset of [217, 218, 410]) {
      const cert = Buffer.alloc(offset === 410 ? 411 : 410);
      hex(q.certificate_hex).copy(cert);
      if (offset === 217) cert[217] = 0x85;
      if (offset === 218) cert.fill(0, 218, 250);
      await expect(prepareConsumption({...wire, certificate: cert.toString("base64")}, config, { now })).rejects.toThrow();
    }
    await expect(prepareConsumption(wire, {...config, publicKeys: Array(5).fill(config.publicKeys[0])}, { now })).rejects.toThrow("distinct");
  });

  it("preserves constructor order and typed results for each profile", async () => {
    const profiles: FeedProfile[] = [config.profile, {kind:"market_status"}, {kind:"drand_mainnet"}, {kind:"drand_quicknet"}];
    const deploy = await consumerConstructorArgs(config);
    expect(deploy).toEqual([[...hex(v.header_hex).subarray(18, 50)], 100, config.operatorSetCommitment, 600n, 600n]);
    expect(supportedFeeds).toHaveLength(25);
    for (const name of supportedFeeds) {
      const policy = forFeed(config, name);
      expect(policy.schemaHash).toHaveLength(32);
      expect(await consumerConstructorArgs(policy)).toEqual(deploy);
    }
    expect(forFeed(config, "BTC/USD").schemaHash).toEqual(forFeed(config, "ETH/USD").schemaHash);
    expect(() => forFeed(config, "fake" as never)).toThrow("Unsupported");
    for (const [kind, profile] of profiles.entries()) {
      const raw = new Uint8Array(32).fill(kind >= 2 ? 255 : 0);
      const n = kind === 1 ? 2n : (1n << 64n) - 1n;
      expect(decodeConsumerResult(profile, [n, raw])).toEqual(kind === 0 ? { ...profile, value: n }
        : kind === 1 ? { ...profile, status: "open" } : { ...profile, round: n, randomness: raw });
    }
  });
});

describe("typed CBOR previews", () => {
  it("avoids JS number truncation and rejects scale or encoding substitutions", async () => {
    const value = (1n << 64n) - 1n;
    const raw = encodeCanonicalCBOR({ scale: 6, value });
    await expect(decodeFeedValue(config.profile, raw)).resolves.toEqual({kind:"uint", scale:6, value});
    await expect(decodeFeedValue({kind:"uint", scale:5}, raw)).rejects.toThrow("Scale");
    await expect(decodeFeedValue(config.profile, Uint8Array.of(...raw.slice(0,-9), 24, 1))).rejects.toThrow("Canonical");
  });

  it("accepts exactly the registered market statuses", async () => {
    const profile = {kind:"market_status"} as const;
    for (const status of ["pre_market","open","post_market","closed","halted","unknown"]) {
      await expect(decodeFeedValue(profile, encodeCanonicalCBOR(status))).resolves.toEqual({...profile, status});
    }
    await expect(decodeFeedValue(profile, encodeCanonicalCBOR("OPEN"))).rejects.toThrow();
  });

  it.each([true, false])("checks drand chain, verified flag and signature hash (mainnet=%s)", async mainnet => {
    const profile: FeedProfile = {kind: mainnet ? "drand_mainnet" : "drand_quicknet"};
    const signature = new Uint8Array(mainnet ? 96 : 48).fill(120);
    const randomness = new Uint8Array(await crypto.subtle.digest("SHA-256", signature));
    const beacon = {
      round: 1234567n, verified: true, signature, randomness,
      previous_signature: new Uint8Array(mainnet ? 96 : 0).fill(171),
      chain_hash: mainnet ? "8990e7a9aaed2ffed73dbd7092123d6f289930540d7651336225dc172e51b2ce"
        : "52db9ba70e0cc0f6eaf7803dd07447a1f5477735fd3f661792ba94600c84e971",
    };
    await expect(decodeFeedValue(profile, encodeCanonicalCBOR(beacon))).resolves.toEqual({...profile, round: beacon.round, randomness});
    for (const patch of [{verified:false}, {chain_hash:"wrong"}, {randomness:new Uint8Array(32)}]) {
      await expect(decodeFeedValue(profile, encodeCanonicalCBOR({...beacon,...patch}))).rejects.toThrow();
    }
  });
});

it("pins the public testnet registry and exact network bytes", async () => {
  const { aztecTestnet } = await import("../src/index.js");
  const set = JSON.parse(readFileSync(new URL("../../../oracle/altare.operator_set.json", import.meta.url), "utf8"));
  const policy = aztecTestnet.policy;
  expect(set.id).toBe(policy.operatorSetId);
  expect(set.threshold).toBe(3);
  expect(set.operators.map((o: {pk_x:string; pk_y:string}) => o.pk_x + o.pk_y.slice(2))).toEqual(policy.publicKeys);
  const [network, id, commitment, ttl, age] = await consumerConstructorArgs(policy);
  expect(Buffer.from(network).toString("hex")).toBe("3e32e9ae434aac56a15a7d7763e060e5c7629cd0c1e01e08e1951061f8f65ea1");
  expect([id, commitment, ttl, age]).toEqual([200, policy.operatorSetCommitment, 2400n, 1800n]);
});
