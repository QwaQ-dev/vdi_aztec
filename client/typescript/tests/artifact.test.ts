import { describe, expect, it } from "vitest";
import artifact from "../src/generated/vdi_consumer_contract-Main.json" with { type: "json" };

// Guards against a stale artifact: after changing the contract, recompile and re-run codegen.
describe("generated consumer artifact", () => {
  const names = (artifact as { functions: { name: string }[] }).functions.map((f) => f.name);

  it("exposes the capsule path and the round getter", () => {
    expect(names).toContain("verify_and_consume_from_capsule");
    expect(names).toContain("verify_and_consume");
    expect(names).toContain("get_last_round_id");
  });

  it("has no public price getters (the price must stay private)", () => {
    for (const name of ["get_price", "get_price_observed_at", "get_fresh_price", "get_quote"]) {
      expect(names).not.toContain(name);
    }
  });
});