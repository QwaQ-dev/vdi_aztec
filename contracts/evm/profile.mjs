import { sha256, toUtf8Bytes } from "ethers";

export function networkId(chainId) {
  const descriptor = JSON.stringify({ ecosystem: "evm", network: String(chainId), deployment: "vdi-pilot" });
  return sha256(toUtf8Bytes("VDI-NETWORK-V1\0" + descriptor));
}

export function signHeader(wallet, chainId, verifyingContract, header) {
  return wallet.signTypedData(
    { name: "VDI EVM Pilot", version: "1", chainId, verifyingContract },
    { Attestation: [{ name: "header", type: "bytes" }] },
    { header },
  );
}
