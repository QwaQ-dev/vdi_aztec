import { describe, expect, it } from "vitest";
import { toVerifyAndConsumeArgs } from "../src/aztec/consumer.js";
import type { AttestationResponse } from "../src/types.js";

const vector: AttestationResponse = {
  feed: "ETH/USD", value: "320000000000", decimals: 8, round_id: 10042,
  observed_at: 1796640000, issued_at: 1796640003, valid_until: 1796640060,
  operator_set_id: 1,
  payload_hex: "5644492d4154544553542d56310000000100d3ab6e05c4721ca257dc0c7bf211254a85ad26a586561fc9d0f1695ce8f8b000000000000000000000004a817c800008000000006b168d00000000006b168d03000000006b168d3c000000000000273a030000000c00000001",
  digest_hex: "0x05b1abd35274e8c53cbd93b3ebfccbd94a8b26e427ce9ec817dbabf60f1e4b9b",
  s: "0x30550c91373c12af35b1c25f9b9a3b28ba6e40aa02c8d555ad70d3787b419775",
  e: "0x0b414fafb50cfea5d6f79dfc0f7edb6b4e83f76328242c24ef9188156571e5ea",
};

describe("toVerifyAndConsumeArgs", () => {
  it("converts normative vector payload and signature limbs", () => {
    const args = toVerifyAndConsumeArgs(vector);
    expect(args.payload).toHaveLength(107);
    expect(args.payload[0]).toBe(0x56);
    expect(args.payload[106]).toBe(1);
    expect(args.sLo).toBe(0xba6e40aa02c8d555ad70d3787b419775n);
    expect(args.sHi).toBe(0x30550c91373c12af35b1c25f9b9a3b28n);
    expect(args.eLo).toBe(0x4e83f76328242c24ef9188156571e5ean);
    expect(args.eHi).toBe(0x0b414fafb50cfea5d6f79dfc0f7edb6bn);
  });

  it("rejects a payload with the wrong byte length", () => {
    expect(() => toVerifyAndConsumeArgs({ ...vector, payload_hex: "00" })).toThrow(/107 bytes/);
  });
});
