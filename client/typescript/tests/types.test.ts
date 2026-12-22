import { describe, expectTypeOf, it } from "vitest";
import type { VDIConsumerLike } from "../src/aztec/consumer.js";
import type { VDIConsumerContract } from "../src/contract.js";

// Compile-time contract: the generated bindings must stay assignable to the
// slice the SDK depends on. If the Noir contract's verify_and_consume
// signature changes and codegen is re-run, `npm run typecheck` fails here.
describe("generated bindings", () => {
  it("VDIConsumerContract satisfies VDIConsumerLike", () => {
    expectTypeOf<VDIConsumerContract>().toMatchTypeOf<VDIConsumerLike>();
  });
});
