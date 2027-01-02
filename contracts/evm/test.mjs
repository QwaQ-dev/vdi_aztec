import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { setTimeout as sleep } from "node:timers/promises";
import { ContractFactory, JsonRpcProvider, Wallet, getBytes } from "ethers";
import solc from "solc";
import { networkId, signHeader } from "./profile.mjs";

const read = path => readFileSync(path, "utf8");
const vector = JSON.parse(read("../../spec/v2-vectors.json")).vectors[0];
const output = JSON.parse(solc.compile(JSON.stringify({
  language: "Solidity",
  sources: { "VdiVerifier.sol": { content: read("VdiVerifier.sol") } },
  settings: { evmVersion: "cancun", outputSelection: { "*": { "*": ["abi", "evm.bytecode.object"] } } },
}), { import: path => ({ contents: read("node_modules/" + path) }) }));
assert.ok(output.contracts, JSON.stringify(output.errors));
const artifact = output.contracts["VdiVerifier.sol"].VdiVerifier;
const wallets = Array.from({ length: 5 }, () => Wallet.createRandom())
  .sort((a,b) => a.address.toLowerCase().localeCompare(b.address.toLowerCase()));

for (const chainId of [43113, 421614]) {
  test("EVM pilot " + chainId, async t => {
    const node = spawn("node_modules/.bin/anvil", ["--chain-id", String(chainId), "--port", "0"]);
    t.after(() => node.kill());
    let log = "";
    while (!log.includes("Listening on")) {
      const [chunk] = await once(node.stdout, "data", { signal: AbortSignal.timeout(5000) });
      log += chunk;
    }
    const rpc = new JsonRpcProvider("http://" + log.match(/Listening on (\S+)/)[1]);
    t.after(() => rpc.destroy());
    const factory = new ContractFactory(artifact.abi, artifact.evm.bytecode.object, await rpc.getSigner());
    const h = Buffer.from(getBytes(vector.header_hex));
    const target = networkId(chainId);
    const verifier = await factory.deploy(target, h.readUInt32BE(178), wallets.map(w => w.address));
    await verifier.waitForDeployment();
    const now = BigInt((await rpc.getBlock("latest")).timestamp);
    h[17] = 3;
    h.set(getBytes(target), 18);
    h.writeBigUInt64BE(now - 10n, 146);
    h.writeBigUInt64BE(now - 5n, 154);
    h.writeBigUInt64BE(now + 60n, 162);
    const sign = (id = chainId, addr = verifier.target) =>
      Promise.all(wallets.slice(0,3).map(w => signHeader(w, id, addr, h)));
    const sigs = await sign();
    const check = (s, value = vector.value_cbor_hex) =>
      verifier.verify(h, value, h.subarray(50,82), vector.schema_hash_hex, s);
    assert.equal(await check(sigs), 1n);
    await assert.rejects(check([sigs[0], sigs[0], sigs[2]]), /quorum/);
    await assert.rejects(check(await sign(chainId === 43113 ? 421614 : 43113)), /quorum/);
    await assert.rejects(check(await sign(chainId, wallets[0].address)), /quorum/);
    await assert.rejects(check(sigs, "0x00"), /value/);
    h[185] ^= 1;
    await assert.rejects(check(sigs), /quorum/);
    h[17] = 1;
    await assert.rejects(check(await sign()), /profile/);
    h[17] = 3;
    h.writeBigUInt64BE(now, 162);
    await assert.rejects(check(await sign()), /time/);
  });
}
