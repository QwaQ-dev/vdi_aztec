import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import {
  decodeAttestationV2Header, encodeAttestationV2Header, encodeCanonicalCBOR,
  vdiV2FeedId, vdiV2NetworkId, vdiV2SchemaHash, vdiV2SourceCommitment, vdiV2ValueHash,
} from "../src/index.js";

interface Vector {
  name: string; network_descriptor: string; schema_cbor_hex: string; schema_hash_hex: string;
  value_cbor_hex: string; value_hash_hex: string; manifest_cbor_hex: string;
  source_commitment_hex: string; header_hex: string;
}
const vectors = JSON.parse(readFileSync(new URL("../../../spec/v2-vectors.json", import.meta.url), "utf8")).vectors as Vector[];
const fromHex = (hex: string) => Uint8Array.from(Buffer.from(hex.slice(2), "hex"));
const toHex = (bytes: Uint8Array) => "0x" + Buffer.from(bytes).toString("hex");

describe("VDI Attestation V2 SDK primitives", () => {
  it.each(vectors)("matches Go commitments and header: $name", async (vector) => {
    const schemaHash = await vdiV2SchemaHash(fromHex(vector.schema_cbor_hex));
    expect(toHex(schemaHash)).toBe(vector.schema_hash_hex);
    const valueHash = await vdiV2ValueHash(schemaHash, fromHex(vector.value_cbor_hex));
    expect(toHex(valueHash)).toBe(vector.value_hash_hex);
    const source = await vdiV2SourceCommitment(fromHex(vector.manifest_cbor_hex));
    expect(toHex(source)).toBe(vector.source_commitment_hex);
    const header = decodeAttestationV2Header(fromHex(vector.header_hex));
    expect(header.networkId).toEqual(await vdiV2NetworkId(vector.network_descriptor));
    expect(header.feedId).toEqual(await vdiV2FeedId("AZTEC/USD"));
    expect(header.schemaHash).toEqual(schemaHash);
    expect(header.valueHash).toEqual(valueHash);
    expect(header.sourceCommitment).toEqual(source);
    expect(toHex(encodeAttestationV2Header(header))).toBe(vector.header_hex);
  });

  it("produces deterministic CBOR for maps and signed integers", () => {
    expect(toHex(encodeCanonicalCBOR({b:true,a:1}))).toBe("0xa26161016162f5");
    expect(toHex(encodeCanonicalCBOR(-42))).toBe("0x3829");
    expect(toHex(encodeCanonicalCBOR({value:123456789n,scale:6}))).toBe(vectors[0]!.value_cbor_hex);
    expect(() => encodeCanonicalCBOR(1.25)).toThrow();
    expect(() => encodeCanonicalCBOR(Number.MAX_SAFE_INTEGER + 1)).toThrow();
  });

  it("rejects malformed V2 headers", () => {
    const bytes = fromHex(vectors[0]!.header_hex);
    expect(() => decodeAttestationV2Header(bytes.slice(0, -1))).toThrow();
    const wrongDomain = bytes.slice();
    wrongDomain[0] = bytes[0]! ^ 1;
    expect(() => decodeAttestationV2Header(wrongDomain)).toThrow();
    const wrongVersion = bytes.slice();
    wrongVersion[16] = 1;
    expect(() => decodeAttestationV2Header(wrongVersion)).toThrow();
  });
});
