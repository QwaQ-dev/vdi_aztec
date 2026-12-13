/**
 * Gate counts of the private part of a consume call: capsule path vs args path.
 * Needs the local network + oracle API running (same as the e2e tests).
 *   npm run profile
 */
import { connect, FEED } from "../tests/e2e/harness.js";
import { createVerifyAndConsumeInteraction } from "../src/index.js";

async function main() {
  const h = await connect();
  const att = await h.client.getLatest(FEED);
  const consumer = await h.deployConsumer(att);

  const runs = {
    "capsule path (verify_and_consume_from_capsule)": h.capsuleInteraction(consumer, att),
    "args path (verify_and_consume)": createVerifyAndConsumeInteraction(consumer, att),
  };

  for (const [name, interaction] of Object.entries(runs)) {
    const result = await interaction.profile({ from: h.account.address, profileMode: "gates" });
    console.log(`\n== ${name}`);
    let total = 0;
    for (const step of result.executionSteps) {
      const gates = step.gateCount ?? 0;
      total += gates;
      console.log(`${String(gates).padStart(9)}  ${step.functionName}`);
    }
    console.log(`${String(total).padStart(9)}  TOTAL`);
  }
}

main().catch((error) => {
  console.error("profile failed:", error);
  process.exitCode = 1;
});