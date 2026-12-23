import { readFile } from "node:fs/promises";
import {
  VDIClient,
  checkAttestation,
  createQuorumCapsuleConsumeInteraction,
} from "@vdi_aztec/sdk";
import { buildQuorumAttestationCapsule } from "@vdi_aztec/sdk/capsule";
import { VdiQuorumConsumerContract } from "@vdi_aztec/sdk/contract";
import { AztecAddress } from "@aztec-labs/aztec.js/addresses";
import { SponsoredFeePaymentMethod } from "@aztec-labs/aztec.js/fee/testing";
import { Fr, GrumpkinScalar } from "@aztec-labs/aztec.js/fields";
import { createAztecNodeClient } from "@aztec-labs/aztec.js/node";
import { SponsoredFPCContract } from "@aztec-labs/noir-contracts.js/SponsoredFPC";
import { getContractInstanceFromInstantiationParams } from "@aztec-labs/stdlib/contract";
import { EmbeddedWallet } from "@aztec-labs/wallets/embedded";

const NODE_URL = process.env.AZTEC_NODE_URL ?? "https://aztec-testnet.drpc.org";
const API_URL = process.env.VDI_API_URL ?? "https://vdi-aztec.go.altare.global";
const FEED = process.env.VDI_FEED ?? "ETH/USD";
const { VDI_CONSUMER_ADDRESS } = "0x1ff28a1e01e24980fa5859e7bf789722303191e3aaf43ed47f695cf89f83b066";
if (!VDI_CONSUMER_ADDRESS) throw new Error("VDI_CONSUMER_ADDRESS is required");

// Pin this file from a source you trust, never from the attestation API.
const operatorSet = JSON.parse(await readFile("./operator_set.json", "utf8"));

const node = createAztecNodeClient(NODE_URL);
const wallet = await EmbeddedWallet.create(node, {
  ephemeral: true,
  pxe: { proverEnabled: true },
});

try {
  // Temporary account: its keys are lost when the script exits.
  const account = await wallet.createSchnorrInitializerlessAccount(
    Fr.random(), Fr.random(), GrumpkinScalar.random(),
  );

  // Testnet only: SponsoredFPC pays the transaction fee.
  const fpc = await getContractInstanceFromInstantiationParams(
    SponsoredFPCContract.artifact, { salt: new Fr(0) },
  );
  await wallet.registerContract(fpc, SponsoredFPCContract.artifact);
  const sendOptions = {
    from: account.address,
    fee: { paymentMethod: new SponsoredFeePaymentMethod(fpc.address) },
  };

  // Connect to the already deployed consumer.
  const address = new AztecAddress(Buffer.from(CONSUMER_ADDRESS.replace(/^0x/, ""), "hex"));
  const instance = await node.getContract(address);
  if (!instance) throw new Error(`No contract at ${VDI_CONSUMER_ADDRESS}`);
  await wallet.registerContract(instance, VdiQuorumConsumerContract.artifact);
  const consumer = VdiQuorumConsumerContract.at(address, wallet);

  // Fetch and preflight. This does NOT verify signatures; Noir does.
  const client = new VDIClient({ endpoint: API_URL });
  const attestation = await client.getLatest(FEED);
  checkAttestation(attestation, {
    maxAgeSeconds: Number(process.env.VDI_MAX_AGE_SECONDS ?? 600),
    expect: { operatorSetId: operatorSet.id },
  });

  const capsule = buildQuorumAttestationCapsule(
    consumer.address, account.address, attestation, operatorSet,
  );
  const interaction = createQuorumCapsuleConsumeInteraction(consumer, capsule);

  const { result } = await interaction.simulate(sendOptions);
  console.log("Verified value:", String(result), "decimals:", attestation.decimals);

  await interaction.send(sendOptions); // waits for inclusion, throws on failure
  console.log("Transaction included.");
} finally {
  await wallet.stop();
}
