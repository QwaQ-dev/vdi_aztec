import { beforeAll, describe, expect, it } from "vitest";

import { EmbeddedWallet } from "@aztec-labs/wallets/embedded";
import { getInitialTestAccountsData } from "@aztec-labs/accounts/testing";

import { SPONSORED_FPC_SALT } from "@aztec-labs/constants";

import {
  getContractInstanceFromInstantiationParams,
} from "@aztec-labs/aztec.js/contracts";

import { SponsoredFeePaymentMethod } from "@aztec-labs/aztec.js/fee";
import { Fr } from "@aztec-labs/aztec.js/fields";

import {
  SponsoredFPCContractArtifact,
} from "@aztec-labs/noir-contracts.js/SponsoredFPC";

import {
  VDIClient,
  checkAttestation,
  createQuorumCapsuleConsumeInteraction,
} from "../../src/index.js";

import {
  buildQuorumAttestationCapsule,
} from "../../src/aztec/capsule-builder.js";

import type {
  QuorumAttestationResponse,
  QuorumOperatorSet,
} from "../../src/types.js";

import {
  VdiQuorumConsumerContract,
} from "../../src/generated/VdiQuorumConsumer.js";

import operatorSetJson from "../../../../oracle/altare.operator_set.json" with {
  type: "json",
};

const apiUrl =
  process.env.VDI_API_URL ??
  "https://vdi-aztec.go.altare.global/";

const nodeUrl =
  process.env.AZTEC_NODE_URL ??
  "https://aztec-testnet.drpc.org";

const maxAge = BigInt(process.env.VDI_MAX_AGE ?? "900");

const commitmentHex =
  process.env.VDI_OPERATOR_SET_COMMITMENT ??
  "0x1008a97159a873f146ffcbae41e64af26a4519609914198d7d42130987d20405";

const operatorSet = operatorSetJson as QuorumOperatorSet;

type Wallet = Awaited<ReturnType<typeof EmbeddedWallet.create>>;

let wallet: Wallet;

let account: Awaited<
  ReturnType<Wallet["createSchnorrInitializerlessAccount"]>
>;

let client: VDIClient;

let sponsoredPaymentMethod: SponsoredFeePaymentMethod;

beforeAll(async () => {
  // --------------------------------------------------
  // 1. Validate configuration
  // --------------------------------------------------

  if (!commitmentHex) {
    throw new Error("VDI_OPERATOR_SET_COMMITMENT is required");
  }

  const commitment = BigInt(commitmentHex);

  console.log("VDI API:", apiUrl);
  console.log("Aztec node:", nodeUrl);
  console.log("Operator set ID:", operatorSet.id);
  console.log("Operator commitment:", commitmentHex);

  // --------------------------------------------------
  // 2. Initialize VDI client
  // --------------------------------------------------

  client = new VDIClient({
    endpoint: apiUrl,
  });

  // --------------------------------------------------
  // 4. Initialize EmbeddedWallet
  // --------------------------------------------------

  wallet = await EmbeddedWallet.create(nodeUrl, {
    ephemeral: true,
  });

  // --------------------------------------------------
  // 5. Register SponsoredFPC
  // --------------------------------------------------

  const sponsoredFPCInstance =
    await getContractInstanceFromInstantiationParams(
      SponsoredFPCContractArtifact,
      {
        salt: new Fr(SPONSORED_FPC_SALT),
      },
    );

  await wallet.registerContract(
    sponsoredFPCInstance,
    SponsoredFPCContractArtifact,
  );

  sponsoredPaymentMethod = new SponsoredFeePaymentMethod(
    sponsoredFPCInstance.address,
  );

  console.log(
    "SponsoredFPC address:",
    sponsoredFPCInstance.address.toString(),
  );

  console.log("SponsoredFPC registered");

  // --------------------------------------------------
  // 6. Create test account
  // --------------------------------------------------

  const [accountData] = await getInitialTestAccountsData();

  if (!accountData) {
    throw new Error("No Aztec test account available");
  }

  account = await wallet.createSchnorrInitializerlessAccount(
    accountData.secret,
    accountData.salt,
    accountData.signingKey,
  );

  console.log(
    "E2E account:",
    account.address.toString(),
  );
}, 180_000);

describe("VDI 3-of-5 quorum Aztec integration", () => {
  it("serves BTC and ETH from one consumer and lets a round be reused", async () => {
    const check = (att: QuorumAttestationResponse) =>
      checkAttestation(att, { maxAgeSeconds: maxAge, expect: { operatorSetId: operatorSet.id } });
    const btcAtt = await client.getLatest("BTC/USD");
    const ethAtt = await client.getLatest("ETH/USD");
    const btc = check(btcAtt);
    const eth = check(ethAtt);
    const fee = { paymentMethod: sponsoredPaymentMethod };

    console.log("Deploying VDI quorum consumer...");
    const { contract } = await VdiQuorumConsumerContract
      .deploy(wallet, BigInt(commitmentHex), btc.feedId, eth.feedId, btc.decimals, operatorSet.id, maxAge)
      .send({ from: account.address, fee });
    console.log("Consumer deployed:", contract.address.toString());

    const call = (att: QuorumAttestationResponse) =>
      createQuorumCapsuleConsumeInteraction(
        contract,
        buildQuorumAttestationCapsule(contract.address, account.address, att, operatorSet),
      );
    const consume = async (att: QuorumAttestationResponse, value: bigint) => {
      const { result } = await call(att).simulate({ from: account.address, fee });
      expect(BigInt(String(result))).toBe(value);
      await call(att).send({ from: account.address, fee });
    };
    const lastRound = async (feedId: bigint) =>
      BigInt(String((await contract.methods.get_last_round_id(feedId).simulate({ from: account.address })).result));

    await consume(btcAtt, btc.value);
    await consume(btcAtt, btc.value); // same round again
    await consume(ethAtt, eth.value);

    expect(await lastRound(btc.feedId)).toBe(btc.roundId);
    expect(await lastRound(eth.feedId)).toBe(eth.roundId);
  }, 600_000);
});
