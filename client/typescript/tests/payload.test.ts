import { describe, expect, it } from "vitest";
import { VDIError } from "../src/errors.js";
import { checkAttestation, decodePayload, toBigInt } from "../src/payload.js";
import { vector, VECTOR_FEED_ID } from "./fixtures.js";

const NOW = 1796640010; // between issued_at and valid_until of the vector

function codeOf(fn: () => unknown): string | undefined {
  try {
    fn();
  } catch (error) {
    if (error instanceof VDIError) return error.code;
    throw error;
  }
  return undefined;
}

describe("decodePayload", () => {
  it("decodes every field of the normative vector", () => {
    expect(decodePayload(vector.payload_hex)).toEqual({
      version: 1,
      feedId: VECTOR_FEED_ID,
      feedIdHex: "0x00d3ab6e05c4721ca257dc0c7bf211254a85ad26a586561fc9d0f1695ce8f8b0",
      value: 320000000000n,
      decimals: 8,
      observedAt: 1796640000n,
      issuedAt: 1796640003n,
      validUntil: 1796640060n,
      roundId: 10042n,
      sourceCount: 3,
      spreadBps: 12,
      operatorSetId: 1,
    });
  });

  it("rejects a wrong domain and a wrong version", () => {
    const wrongDomain = "58" + vector.payload_hex.slice(2);
    expect(codeOf(() => decodePayload(wrongDomain))).toBe("INVALID_PAYLOAD");
    const wrongVersion = vector.payload_hex.slice(0, 32) + "02" + vector.payload_hex.slice(34);
    expect(codeOf(() => decodePayload(wrongVersion))).toBe("INVALID_PAYLOAD");
  });

  it("rejects the wrong length and non-hex input", () => {
    expect(codeOf(() => decodePayload("00"))).toBe("INVALID_PAYLOAD");
    expect(codeOf(() => decodePayload("zz".repeat(107)))).toBe("INVALID_PAYLOAD");
  });
});

describe("checkAttestation", () => {
  it("accepts a fresh, consistent attestation", () => {
    const decoded = checkAttestation(vector, { now: NOW, maxAgeSeconds: 900, expect: { feedId: VECTOR_FEED_ID, decimals: 8, operatorSetId: 1 } });
    expect(decoded.roundId).toBe(10042n);
  });

  it("accepts string-typed wire integers", () => {
    expect(() => checkAttestation({ ...vector, round_id: "10042", observed_at: "1796640000" }, { now: NOW })).not.toThrow();
  });

  it("rejects an expired attestation (valid_until is exclusive)", () => {
    expect(codeOf(() => checkAttestation(vector, { now: 1796640060 }))).toBe("EXPIRED");
    expect(codeOf(() => checkAttestation(vector, { now: 1796640059 }))).toBeUndefined();
  });

  it("rejects an attestation observed longer ago than max age", () => {
    expect(codeOf(() => checkAttestation(vector, { now: 1796640059, maxAgeSeconds: 30 }))).toBe("TOO_OLD");
    expect(codeOf(() => checkAttestation(vector, { now: 1796640030, maxAgeSeconds: 30 }))).toBeUndefined();
  });

  it("rejects API JSON that disagrees with the signed payload", () => {
    expect(codeOf(() => checkAttestation({ ...vector, value: "1" }, { now: NOW }))).toBe("MISMATCH");
    expect(codeOf(() => checkAttestation({ ...vector, round_id: 1 }, { now: NOW }))).toBe("MISMATCH");
  });

  it("rejects a different feed, decimals or operator set than expected", () => {
    expect(codeOf(() => checkAttestation(vector, { now: NOW, expect: { feedId: 1n } }))).toBe("MISMATCH");
    expect(codeOf(() => checkAttestation(vector, { now: NOW, expect: { decimals: 6 } }))).toBe("MISMATCH");
    expect(codeOf(() => checkAttestation(vector, { now: NOW, expect: { operatorSetId: 2 } }))).toBe("MISMATCH");
  });
});

describe("toBigInt", () => {
  it("handles safe integers and decimal strings, rejects the rest", () => {
    expect(toBigInt(5)).toBe(5n);
    expect(toBigInt("0")).toBe(0n);
    expect(toBigInt("1")).toBe(1n);
    expect(toBigInt("18446744073709551615")).toBe(18446744073709551615n);
    expect(codeOf(() => toBigInt(Number.MAX_SAFE_INTEGER + 1))).toBe("INVALID_ARGUMENT");
    expect(codeOf(() => toBigInt("0x10"))).toBe("INVALID_ARGUMENT");
    expect(codeOf(() => toBigInt("01"))).toBe("INVALID_ARGUMENT");
    expect(codeOf(() => toBigInt(-1))).toBe("INVALID_ARGUMENT");
  });
});
