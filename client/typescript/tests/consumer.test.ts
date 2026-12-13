import { describe, expect, it, vi } from "vitest";
import { createVerifyAndConsumeInteraction, toVerifyAndConsumeArgs } from "../src/aztec/consumer.js";
import { VDIError } from "../src/errors.js";
import { vector } from "./fixtures.js";

describe("toVerifyAndConsumeArgs", () => {
  it("converts the normative payload and splits both signature scalars into 128-bit limbs", () => {
    const args = toVerifyAndConsumeArgs(vector);
    expect(args.payload).toHaveLength(107);
    expect(args.payload[0]).toBe(0x56);
    expect(args.payload[106]).toBe(1);
    expect(args.sLo).toBe(0xba6e40aa02c8d555ad70d3787b419775n);
    expect(args.sHi).toBe(0x30550c91373c12af35b1c25f9b9a3b28n);
    expect(args.eLo).toBe(0x4e83f76328242c24ef9188156571e5ean);
    expect(args.eHi).toBe(0x0b414fafb50cfea5d6f79dfc0f7edb6bn);
    for (const limb of [args.sLo, args.sHi, args.eLo, args.eHi]) {
      expect(limb).toBeGreaterThanOrEqual(0n);
      expect(limb).toBeLessThan(1n << 128n);
    }
  });

  it("rejects a payload with the wrong byte length", () => {
    expect(() => toVerifyAndConsumeArgs({ ...vector, payload_hex: "00" })).toThrow(/107 bytes/);
  });

  it("rejects malformed signature scalars as INVALID_SIGNATURE", () => {
    try {
      toVerifyAndConsumeArgs({ ...vector, s: "0x1234" });
      expect.unreachable();
    } catch (error) {
      expect(error).toBeInstanceOf(VDIError);
      expect((error as VDIError).code).toBe("INVALID_SIGNATURE");
    }
  });

  it("rejects malformed e independently of s", () => {
    expect(() => toVerifyAndConsumeArgs({ ...vector, e: "0xzz" })).toThrowError(VDIError);
  });
});

describe("createVerifyAndConsumeInteraction", () => {
  it("passes converted Noir arguments in ABI order and returns the interaction", () => {
    const interaction = { send: vi.fn() } as never;
    const verify = vi.fn(() => interaction);
    const result = createVerifyAndConsumeInteraction({ methods: { verify_and_consume: verify } }, vector);
    expect(result).toBe(interaction);
    expect(verify).toHaveBeenCalledTimes(1);
    expect(verify).toHaveBeenCalledWith(
      toVerifyAndConsumeArgs(vector).payload,
      0xba6e40aa02c8d555ad70d3787b419775n,
      0x30550c91373c12af35b1c25f9b9a3b28n,
      0x4e83f76328242c24ef9188156571e5ean,
      0x0b414fafb50cfea5d6f79dfc0f7edb6bn,
    );
  });
});
