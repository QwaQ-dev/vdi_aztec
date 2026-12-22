/**
 * End-to-end scenario: Go oracle API -> SDK -> Noir consumer on a live Aztec network.
 *
 * Prerequisites (see tests/e2e/README.md):
 *   - `aztec start --local-network`
 *   - the VDI oracle API serving at least two feeds (default BTC/USD and ETH/USD)
 *
 * Env: AZTEC_NODE_URL, VDI_API_URL, VDI_FEED, VDI_OTHER_FEED, VDI_PUBKEY_X/Y,
 *      VDI_MAX_AGE, VDI_NEW_ROUND_TIMEOUT_S, VDI_OLD_ROUND (optional, enables the EXPIRED case).
 */
import { beforeAll, describe, expect, it } from "vitest";
import { EmbeddedWallet } from "@aztec-labs/wallets/embedded";
import { getInitialTestAccountsData } from "@aztec-labs/accounts/testing";
import {
  VDIClient,
  checkAttestation,
  createCapsuleConsumeInteraction,
  createVerifyAndConsumeInteraction,
  decodePayload,
  toBigInt,
  type AttestationResponse,
} from "../../src/index.js";
import { VDIConsumerContract } from "../../src/contract.js";
import { buildAttestationCapsule } from "../../src/aztec/capsule-builder.js";
const NODE_URL = process.env.AZTEC_NODE_URL ?? "http://localhost:8080";
const API_URL = process.env.VDI_API_URL ?? "http://localhost:1234";
const FEED = process.env.VDI_FEED ?? "BTC/USD";
const OTHER_FEED = process.env.VDI_OTHER_FEED ?? "ETH/USD";
const MAX_AGE = Number(process.env.VDI_MAX_AGE ?? "900");
const NEW_ROUND_TIMEOUT_MS = Number(process.env.VDI_NEW_ROUND_TIMEOUT_S ?? "120") * 1000;
const OLD_ROUND = process.env.VDI_OLD_ROUND;
const PUBKEY_X = BigInt(process.env.VDI_PUBKEY_X ?? "0x27c20118733174347b8082f578a7d8fb84b3ad38be293715eee8119ee5cd8a6d");
const PUBKEY_Y = BigInt(process.env.VDI_PUBKEY_Y ?? "0x0d6b7d8124b37359663e75bcd2756f544a93b821a06f8e33fba68cc8029794d9");

type Wallet = Awaited<ReturnType<typeof EmbeddedWallet.create>>;
type Account = Awaited<ReturnType<Wallet["createSchnorrInitializerlessAccount"]>>;
type Consumer = VDIConsumerContract;

let wallet: Wallet;
let account: Account;
const client = new VDIClient({ endpoint: API_URL });
let base: AttestationResponse; // FEED attestation used by most cases
let other: AttestationResponse; // OTHER_FEED attestation (wrong-asset case)

// ---- helpers --------------------------------------------------------------

async function deployConsumer(
  att: AttestationResponse,
  overrides: { feedId?: bigint; decimals?: number; operatorSetId?: number; maxAge?: number } = {},
): Promise<Consumer> {
  const p = decodePayload(att.payload_hex);
  const { contract } = await VDIConsumerContract.deploy(
    wallet,
    PUBKEY_X,
    PUBKEY_Y,
    overrides.feedId ?? p.feedId,
    overrides.decimals ?? p.decimals,
    overrides.operatorSetId ?? p.operatorSetId,
    overrides.maxAge ?? MAX_AGE,
  ).send({ from: account.address });
  return contract;
}

const consume = (contract: Consumer, att: AttestationResponse) =>
  createCapsuleConsumeInteraction(contract, buildAttestationCapsule(contract.address, account.address, att))
    .send({ from: account.address });

/** Asserts the transaction is rejected and logs the node's reason so it can be pinned later. */
async function expectRejected(promise: Promise<unknown>, label: string): Promise<void> {
  try {
    await promise;
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    console.info(`[e2e] ${label} -> rejected: ${message.split("\n")[0]}`);
    return;
  }
  throw new Error(`${label}: expected the transaction to be rejected, but it succeeded`);
}

function withPayloadByte(att: AttestationResponse, index: number, xor = 0x01): AttestationResponse {
  const bytes = Buffer.from(att.payload_hex.replace(/^0x/, ""), "hex");
  bytes[index] = (bytes[index] ?? 0) ^ xor;
  return { ...att, payload_hex: bytes.toString("hex") };
}

function withFlippedSignatureBit(att: AttestationResponse): AttestationResponse {
  const hex = att.s.replace(/^0x/, "");
  const last = (Number.parseInt(hex.slice(-1), 16) ^ 0x1).toString(16);
  return { ...att, s: `0x${hex.slice(0, -1)}${last}` };
}

const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

async function waitForNewerRound(feed: string, than: bigint, timeoutMs: number): Promise<AttestationResponse> {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    const att = await client.getLatest(feed);
    if (toBigInt(att.round_id) > than) return att;
    await sleep(3000);
  }
  throw new Error(`The oracle did not publish a round newer than ${than} within ${timeoutMs / 1000}s`);
}

// payload byte offsets used for targeted tampering
const VALUE_LAST_BYTE = 64; // value u128 = bytes 49..64
const VALID_UNTIL_LAST_BYTE = 89; // valid_until u64 = bytes 82..89

// ---- setup ----------------------------------------------------------------

beforeAll(async () => {
  try {
    base = await client.getLatest(FEED);
    other = await client.getLatest(OTHER_FEED);
  } catch (error) {
    throw new Error(`Oracle API at ${API_URL} is not serving ${FEED} and ${OTHER_FEED}: ${String(error)}`, { cause: error });
  }
  if (decodePayload(base.payload_hex).feedId === decodePayload(other.payload_hex).feedId) {
    throw new Error("VDI_FEED and VDI_OTHER_FEED must be different feeds");
  }

  try {
    wallet = await EmbeddedWallet.create(NODE_URL, { ephemeral: true });
  } catch (error) {
    throw new Error(`Cannot connect to the Aztec node at ${NODE_URL}. Is \`aztec start --local-network\` running?`, { cause: error });
  }
  const [accountData] = await getInitialTestAccountsData();
  if (!accountData) throw new Error("No initial test accounts available");
  account = await wallet.createSchnorrInitializerlessAccount(accountData.secret, accountData.salt, accountData.signingKey);
});

// ---- scenario -------------------------------------------------------------

describe("happy path and replay protection", () => {
  let main: Consumer;

  it("deploys the consumer and accepts a fresh, valid attestation", async () => {
    checkAttestation(base, { maxAgeSeconds: MAX_AGE }); // client-side pre-flight passes
    main = await deployConsumer(base);
    await expect(consume(main, base)).resolves.toBeDefined();
  });

  it("accepts the same round again (it is a shared price, not a one-shot action)", async () => {
    await expect(consume(main, base)).resolves.toBeDefined();
  });

  it("accepts a newer round, then rejects the older one", async () => {
    const baseRound = toBigInt(base.round_id);
    const newer = await waitForNewerRound(FEED, baseRound, NEW_ROUND_TIMEOUT_MS);
    await expect(consume(main, newer)).resolves.toBeDefined();
    await expectRejected(consume(main, base), "older round after a newer one");
  });
});

describe("forged and mismatched attestations are rejected on-chain", () => {
  // Failed transactions leave no state behind, so one pristine consumer serves every
  // case below. The last test is the control: the genuine attestation is still accepted,
  // which proves the rejections above were caused by the tampering, not by the setup.
  let pristine: Consumer;

  beforeAll(async () => {
    pristine = await deployConsumer(base);
  });

  it("rejects a modified price (payload changed, signature kept)", async () => {
    await expectRejected(consume(pristine, withPayloadByte(base, VALUE_LAST_BYTE)), "tampered value");
  });

  

  it("rejects an extended valid_until (payload changed, signature kept)", async () => {
    await expectRejected(consume(pristine, withPayloadByte(base, VALID_UNTIL_LAST_BYTE, 0xff)), "extended valid_until");
  });

  it("rejects a forged signature", async () => {
    await expectRejected(consume(pristine, withFlippedSignatureBit(base)), "flipped signature bit");
  });

  it("rejects a valid attestation for a different feed (wrong asset)", async () => {
    await expectRejected(consume(pristine, other), `${OTHER_FEED} attestation on a ${FEED} consumer`);
  });

  it("control: the untouched attestation is accepted by the same consumer", async () => {
    await expect(consume(pristine, base)).resolves.toBeDefined();
  });
});

describe("consumer configuration checks", () => {
  it("rejects when decimals differ from the consumer's configuration", async () => {
    const p = decodePayload(base.payload_hex);
    const consumer = await deployConsumer(base, { decimals: p.decimals + 1 });
    await expectRejected(consume(consumer, base), "decimals mismatch");
  });

  it("rejects when operator_set_id differs from the consumer's configuration", async () => {
    const p = decodePayload(base.payload_hex);
    const consumer = await deployConsumer(base, { operatorSetId: p.operatorSetId + 1 });
    await expectRejected(consume(consumer, base), "operator set mismatch");
  });
});

describe("freshness", () => {
  it("rejects an attestation older than the consumer's max_age", async () => {
    const consumer = await deployConsumer(base, { maxAge: 1 });
    await sleep(3000); 
    await expectRejected(consume(consumer, base), "observed_at older than max_age");
  });

  it.skipIf(!OLD_ROUND)("rejects an expired attestation (set VDI_OLD_ROUND to a round older than its TTL)", async () => {
    const old = await client.getAttestation(FEED, OLD_ROUND!);
    const consumer = await deployConsumer(old);
    await expectRejected(consume(consumer, old), `expired round ${OLD_ROUND}`);
  });
});
