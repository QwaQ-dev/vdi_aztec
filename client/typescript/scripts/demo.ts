
import { EmbeddedWallet } from "@aztec-labs/wallets/embedded";
import { getInitialTestAccountsData } from "@aztec-labs/accounts/testing";
import { MainContract } from "../src/generated/Main.js";
import { toVerifyAndConsumeArgs } from "../src/aztec/consumer.js";

import { createCapsuleConsumeInteraction } from "../src/aztec/capsule.js";
import { buildAttestationCapsule } from "../src/aztec/capsule-builder.js";

const API_URL = process.env.VDI_API_URL ?? "http://localhost:1234";
const NODE_URL = process.env.AZTEC_NODE_URL ?? "http://localhost:8080";

function requiredEnv(name: string): string {
  const value = process.env[name];
  if (!value) throw new Error(`Missing environment variable: ${name}`);
  return value;
}

function parseField(value: string): bigint {
  return BigInt(value);
}

async function main() {
  console.log("Connecting to Aztec 6.0.0...");

  const wallet = await EmbeddedWallet.create(NODE_URL, {
    ephemeral: true,
  });

  const [accountData] = await getInitialTestAccountsData();

  if (!accountData) throw new Error("No account data")

  const account = await wallet.createSchnorrInitializerlessAccount(
    accountData.secret,
    accountData.salt,
    accountData.signingKey,
  );

  console.log("Account:", account.address.toString());

  console.log("Fetching BTC/USD attestation...");

  const response = await fetch(
    `${API_URL}/v1/attestations/BTC-USD/latest`,
  );

  if (!response.ok) {
    throw new Error(`Oracle API returned HTTP ${response.status}`);
  }

  const attestation = await response.json();

  const now = Math.floor(Date.now() / 1000);

  if (Number(attestation.valid_until) <= now) {
    throw new Error("Attestation is expired");
  }

  console.log("Attestation:");
  console.log("  Feed:", attestation.feed);
  console.log("  Value:", attestation.value);
  console.log("  Round:", attestation.round_id);
  console.log("  Valid until:", attestation.valid_until);

  const args = toVerifyAndConsumeArgs(attestation);

  const publicKeyX = parseField("0x27c20118733174347b8082f578a7d8fb84b3ad38be293715eee8119ee5cd8a6d");
  const publicKeyY = parseField("0x0d6b7d8124b37359663e75bcd2756f544a93b821a06f8e33fba68cc8029794d9");

  // feed_id is encoded in payload after DOMAIN (16 bytes) + version (1 byte).
  const payload = Buffer.from(attestation.payload_hex.replace(/^0x/, ""), "hex");
  const feedId = BigInt("0x" + payload.subarray(17, 49).toString("hex"));

  console.log("Deploying VDI Consumer...");

  const { contract } = await MainContract.deploy(
    wallet,
    publicKeyX,
    publicKeyY,
    feedId,
    Number(attestation.decimals),
    Number(attestation.operator_set_id),
    Number(process.env.VDI_MAX_AGE ?? "900"),
  ).send({
    from: account.address,
  });

  console.log("Consumer deployed:", contract.address.toString());

  console.log("Attaching attestation capsule and calling verify_and_consume_from_capsule...");

  const capsule = buildAttestationCapsule(contract.address, account.address, attestation);
  const interaction = createCapsuleConsumeInteraction(contract, capsule);

  const { result } = await interaction.simulate({ from: account.address });
  console.log("Verified price (private, visible only to you):", result);

  const tx = await interaction.send({ from: account.address });

  console.log("Transaction submitted:");
  console.log(tx);

  console.log("VDI demo completed.");
}

main().catch((error) => {
  console.error("VDI demo failed:", error);
  process.exitCode = 1;
});
