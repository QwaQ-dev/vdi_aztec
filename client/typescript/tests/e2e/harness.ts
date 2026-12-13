import { EmbeddedWallet } from "@aztec-labs/wallets/embedded";
import { getInitialTestAccountsData } from "@aztec-labs/accounts/testing";
import type { ContractFunctionInteraction } from "@aztec-labs/aztec.js/contracts";
import { VDIClient, createCapsuleConsumeInteraction, decodePayload, type AttestationResponse } from "../../src/index.js";
import { buildAttestationCapsule } from "../../src/aztec/capsule-builder.js";
import { VDIConsumerContract } from "../../src/contract.js";

export const NODE_URL = process.env.AZTEC_NODE_URL ?? "http://localhost:8080";
export const API_URL = process.env.VDI_API_URL ?? "http://localhost:1234";
export const FEED = process.env.VDI_FEED ?? "BTC/USD";
export const MAX_AGE = Number(process.env.VDI_MAX_AGE ?? "900");
export const PUBKEY_X = BigInt(process.env.VDI_PUBKEY_X ?? "0x27c20118733174347b8082f578a7d8fb84b3ad38be293715eee8119ee5cd8a6d");
export const PUBKEY_Y = BigInt(process.env.VDI_PUBKEY_Y ?? "0x0d6b7d8124b37359663e75bcd2756f544a93b821a06f8e33fba68cc8029794d9");

export type Wallet = Awaited<ReturnType<typeof EmbeddedWallet.create>>;
export type Account = Awaited<ReturnType<Wallet["createSchnorrInitializerlessAccount"]>>;
export type Consumer = VDIConsumerContract;

export interface Harness {
  wallet: Wallet;
  account: Account;
  client: VDIClient;
  deployConsumer(att: AttestationResponse, overrides?: { maxAge?: number }): Promise<Consumer>;
  /** Capsule-path interaction, not sent (use .simulate / .send). */
  capsuleInteraction(contract: Consumer, att: AttestationResponse): ContractFunctionInteraction;
  /** Sends the capsule-path transaction. */
  consume(contract: Consumer, att: AttestationResponse): Promise<unknown>;
}

/** Connects to the node and the oracle API, creates a test account. Throws readable errors. */
export async function connect(): Promise<Harness> {
  const client = new VDIClient({ endpoint: API_URL });
  try {
    await client.getFeeds();
  } catch (error) {
    throw new Error(`Oracle API at ${API_URL} is not reachable: ${String(error)}`, { cause: error });
  }

  let wallet: Wallet;
  try {
    wallet = await EmbeddedWallet.create(NODE_URL, { ephemeral: true });
  } catch (error) {
    throw new Error(`Cannot connect to the Aztec node at ${NODE_URL}. Is \`aztec start --local-network\` running?`, { cause: error });
  }
  const [accountData] = await getInitialTestAccountsData();
  if (!accountData) throw new Error("No initial test accounts available");
  const account = await wallet.createSchnorrInitializerlessAccount(accountData.secret, accountData.salt, accountData.signingKey);

  const capsuleInteraction = (contract: Consumer, att: AttestationResponse) =>
    createCapsuleConsumeInteraction(contract, buildAttestationCapsule(contract.address, account.address, att));

  return {
    wallet,
    account,
    client,
    async deployConsumer(att, overrides = {}) {
      const p = decodePayload(att.payload_hex);
      const { contract } = await VDIConsumerContract.deploy(
        wallet, PUBKEY_X, PUBKEY_Y, p.feedId, p.decimals, p.operatorSetId, overrides.maxAge ?? MAX_AGE,
      ).send({ from: account.address });
      return contract;
    },
    capsuleInteraction,
    consume: (contract, att) => capsuleInteraction(contract, att).send({ from: account.address }),
  };
}