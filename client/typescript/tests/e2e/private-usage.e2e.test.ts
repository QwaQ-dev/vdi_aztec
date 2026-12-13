/**
 * Private-usage scenario: the verified price is visible only to the caller (private return value);
 * public state holds nothing but the round counter.
 * Needs a recompiled contract and fresh bindings: `aztec compile && npm run codegen`.
 */
import { beforeAll, describe, expect, it } from "vitest";
import { decodePayload, type AttestationResponse } from "../../src/index.js";
import { FEED, connect, type Consumer, type Harness } from "./harness.js";

let h: Harness;
let base: AttestationResponse;
let consumer: Consumer;

const lastRound = async (): Promise<bigint> =>
  BigInt(String((await consumer.methods.get_last_round_id().simulate({ from: h.account.address })).result));

async function expectRejected(promise: Promise<unknown>, label: string): Promise<void> {
  try {
    await promise;
  } catch (error) {
    console.info(`[e2e] ${label} -> rejected: ${(error instanceof Error ? error.message : String(error)).split("\n")[0]}`);
    return;
  }
  throw new Error(`${label}: expected a rejection, but it succeeded`);
}

beforeAll(async () => {
  h = await connect();
  base = await h.client.getLatest(FEED);
  consumer = await h.deployConsumer(base);
});

describe("capsule path, private usage", () => {
  it("exposes no public price getters (the price cannot be read from public state)", () => {
    const methods = consumer.methods as unknown as Record<string, unknown>;
    for (const name of ["get_price", "get_price_observed_at", "get_fresh_price", "get_quote"]) {
      expect(methods[name], name).toBeUndefined();
    }
  });

  it("has no accepted round before the first consume", async () => {
    expect(await lastRound()).toBe(0n);
  });

  it("returns exactly the value the oracle signed, to the caller only", async () => {
    const { result } = await h.capsuleInteraction(consumer, base).simulate({ from: h.account.address });
    expect(BigInt(String(result))).toBe(decodePayload(base.payload_hex).value);
  });

  it("after consume, public state holds only the round id", async () => {
    await h.consume(consumer, base);
    expect(await lastRound()).toBe(decodePayload(base.payload_hex).roundId);
  });
  
  it("accepts the same round again and keeps the round counter", async () => {
    await expect(h.consume(consumer, base)).resolves.toBeDefined();
    expect(await lastRound()).toBe(decodePayload(base.payload_hex).roundId);
  });

  it("rejects a call with no capsule attached", async () => {
    const fresh = await h.deployConsumer(base);
    await expectRejected(
      fresh.methods.verify_and_consume_from_capsule().send({ from: h.account.address }),
      "no capsule",
    );
  });

  it("rejects a poisoned capsule (price byte flipped, signature kept)", async () => {
    const fresh = await h.deployConsumer(base);
    const bytes = Buffer.from(base.payload_hex.replace(/^0x/, ""), "hex");
    bytes[64] = (bytes[64] ?? 0) ^ 0x01;
    await expectRejected(
      h.consume(fresh, { ...base, payload_hex: bytes.toString("hex") }),
      "poisoned capsule",
    );
  });
});