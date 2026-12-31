// Local development network only. Never use genesis test accounts on a public network.
import { tmpdir } from "node:os";
import assert from "node:assert/strict";
import { readFileSync, realpathSync } from "node:fs";
import { execFileSync } from "node:child_process";
import { createRequire, registerHooks } from "node:module";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { VdiClient, consumerConstructorArgs, decodeConsumerResult, encodeCanonicalCBOR, vdiV2SchemaHash } from "../../dist/index.js";

const root = fileURLToPath(new URL("../../../../", import.meta.url));
const read = path => JSON.parse(readFileSync(resolve(root, path), "utf8"));
const aztec = realpathSync(execFileSync("which", ["aztec"], {encoding:"utf8"}).trim());
const cli = createRequire(resolve(dirname(aztec), "../package.json"));
// Aztec 6 lazy account imports omit the JSON attribute required by Node.
registerHooks({load(url, context, next) {
  if (url.includes("/@aztec-labs/") && url.endsWith(".json")) {
    return next(url, {...context, importAttributes:{type:"json"}});
  }
  return next(url, context);
}});
const load = name => import(cli.resolve("@aztec-labs/" + name));
const { EmbeddedWallet } = await load("wallets/embedded");
const { registerInitialLocalNetworkAccountsInWallet } = await load("wallets/testing");
const { loadContractArtifact } = await load("aztec.js/abi");
const { Contract } = await load("aztec.js/contracts");
const artifact = loadContractArtifact(read("contracts/vdi_consumer/target/vdi_consumer-VdiConsumer.json"));
const altare = process.env.VDI_ALTARE === "1";
const altareDir = resolve(root, process.env.VDI_ALTARE_DIR || "oracle/data/altare-15m");
const registryPath = altare ? resolve(altareDir, "operator_set.json") : "quorum/operator_set.json";
const set = read(registryPath);
const summary = execFileSync("go", ["run","./cmd/vdi-commitment",resolve(root, registryPath)],
  {cwd:resolve(root,"oracle"),encoding:"utf8"});
const trusted = {
  network: altare ? readFileSync(resolve(altareDir, 'network'), 'utf8') : '{"ecosystem":"aztec","network":"testnet","deployment":"vdi-test"}',
  operatorSetId: set.id,
  operatorSetCommitment: BigInt(summary.match(/operator_set_commitment:\s*(0x\w+)/)[1]),
  publicKeys: set.operators.sort((a,b) => a.id-b.id).map(o => o.pk_x + o.pk_y.slice(2)),
  maxTtl: 2400n, maxAge: 2400n,
};
const explorer = new VdiClient("http://127.0.0.1:8080/api");
const nodes = Array.from({length:5}, (_, i) => "http://127.0.0.1:" + ((altare ? 9081 : 18081)+i));
async function json(url) {
  const response = await fetch(url, {signal:AbortSignal.timeout(10000)});
  assert.equal(response.status, 200, url);
  return response.json();
}
const registries = await Promise.all(nodes.map(url => json(url+"/v2/feeds")));
const feeds = registries[0].feeds.filter(f => f.enabled);
for (const registry of registries) assert.deepEqual(registry.feeds, registries[0].feeds);
assert.ok(feeds.length);
if (altare) assert.equal(feeds.length, 25);
async function policy(f) {
  let profile, schema;
  if (f.schema === "uint") {
    profile = {kind:"uint", scale:f.decimals ?? 0};
    schema = {type:"uint",unit:f.unit,scale:profile.scale};
  } else if (f.schema === "market_status") {
    profile = {kind:"market_status"};
    schema = {feed_id:f.id,schema:f.schema,schema_version:1,type:"enum",
      values:["pre_market","open","post_market","closed","halted","unknown"]};
  } else {
    assert.equal(f.schema,"drand_beacon");
    profile = {kind:f.id === "DRAND/MAINNET" ? "drand_mainnet" : "drand_quicknet"};
    schema = {feed_id:f.id,schema:f.schema,schema_version:1,type:"object",
      fields:["randomness","chain_hash","round","signature","previous_signature","verified"]};
  }
  return {...trusted,feed:f.id,profile,schemaHash:await vdiV2SchemaHash(encodeCanonicalCBOR(schema)),
    aggregationId:f.schema === "uint" ? 1 : 0};
}

async function crosscheck(f) {
  const config = await policy(f);
  const att = await explorer.prepare(config);
  const round = att.header.roundId;
  const copies = await Promise.allSettled(nodes.map(url => new VdiClient(url).prepare(config,{round})));
  for (const copy of copies) {
    if (copy.status === "rejected") assert.match(copy.reason.message, /^VDI API HTTP 404$/);
  }
  const available = copies.filter(c => c.status === "fulfilled");
  assert.ok(available.length, f.id + ": no matching operator round: " + copies[0].reason);
  for (const copy of available) {
    assert.deepEqual(copy.value.header,att.header);
    assert.deepEqual(copy.value.preview,att.preview);
  }
  console.log("API", f.id, String(round), available.length + "/5 replicas");
  return {config,att};
}

const samples = new Map();
for (const f of feeds) {
  try {
    const sample = await crosscheck(f);
    if (!samples.has(sample.config.profile.kind) || f.id === "BTC/USD") samples.set(sample.config.profile.kind,sample);
  } catch (err) {
    console.error(f.id,err.message);
    process.exitCode = 1;
  }
}
assert.equal(samples.size,4);
// The local node normally accepts simulated proofs. In proving mode check
// every actual transaction with Barretenberg before submitting it to the node.
const proving = process.env.VDI_PROVE === "1";
const { createAztecNodeClient } = await load("stdlib/interfaces/client");
const node = createAztecNodeClient("http://127.0.0.1:18090");
let verifier, wallet;
let verified = 0;
try {
  if (proving) {
    const { BBCircuitVerifier } = await load("bb-prover/verifier");
    verifier = await BBCircuitVerifier.new({
      bbWorkingDirectory: tmpdir(), bbBinaryPath: process.env.BB_BINARY_PATH,
      numConcurrentIVCVerifiers: 1, bbIVCConcurrency: 1,
    });
  }
  const checkedNode = proving ? new Proxy(node, {
    get(target, key) {
      if (key !== "sendTx") return Reflect.get(target, key);
      return async (tx, ...args) => {
        const result = await verifier.verifyProof(tx);
        assert.equal(result.valid, true, "Invalid ClientIVC proof");
        verified++;
        console.log("VERIFIED", String(tx.getTxHash()), result.durationMs, "ms");
        return target.sendTx(tx, ...args);
      };
    },
  }) : node;
  wallet = await EmbeddedWallet.create(checkedNode, { ephemeral: true, pxe: { proverEnabled: proving } });
  const [from, second] = await registerInitialLocalNetworkAccountsInWallet(wallet);
  for (const {config,att} of samples.values()) {
    console.log("DEPLOY",config.feed);
    const args = await consumerConstructorArgs(config);
    const {contract} = await Contract.deploy(wallet,artifact,args).send({from});
    const cursor = async () => (await contract.methods.last_round().simulate({from})).result;
    assert.equal(await cursor(),0n);
    const consume = (...args) => contract.methods.consume(...args);
    const {result} = await consume(...att.args).simulate({from});
    assert.deepEqual(decodeConsumerResult(config.profile,result),att.preview);
    const changed = structuredClone(att.args);
    changed[4][0] ^= 1;
    await assert.rejects(consume(...changed).simulate({from}), /VDI invalid attestation/);
    const forged = structuredClone(att.args);
    forged[3][0][0] ^= 1n;
    await assert.rejects(consume(...forged).simulate({from}), /VDI invalid attestation/);
    assert.equal(await cursor(),0n);
    const started = Date.now();
    const {receipt} = await consume(...att.args).send({from});
    console.log("CONSUMED", config.feed, String(receipt.txHash), "ms", Date.now()-started, "fee",String(receipt.transactionFee));
    assert.equal(await cursor(),att.header.roundId);
    const repeat = await consume(...att.args).simulate({from});
    assert.deepEqual(decodeConsumerResult(config.profile, repeat.result),att.preview);
    const shared = await consume(...att.args).simulate({from:second});
    assert.deepEqual(decodeConsumerResult(config.profile, shared.result),att.preview);
    const {receipt: reuse} = await consume(...att.args).send({from:second});
    if (config.feed === "BTC/USD") {
      await consume(...att.args).send({from});
      const previous = await explorer.prepare(config,{round:att.header.roundId - 1n});
      await assert.rejects(consume(...previous.args).simulate({from:second}), /VDI older round/);
    }
    assert.equal(await cursor(),att.header.roundId);
    console.log("MINED",config.feed,String(receipt.txHash),"REUSED",String(reuse.txHash));
  }
  if (proving) assert.ok(verified >= samples.size * 3, "Missing proof checks");
} finally {
  try { await wallet?.stop(); } finally { await verifier?.stop(); }
}
