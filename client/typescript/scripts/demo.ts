import { EmbeddedWallet } from "@aztec-labs/wallets/embedded";
import { getInitialTestAccountsData } from "@aztec-labs/accounts/testing";
import { VDIClient, checkAttestation, createQuorumCapsuleConsumeInteraction } from "../src/index.js";
import { buildQuorumAttestationCapsule } from "../src/aztec/capsule-builder.js";
import type { QuorumOperatorSet } from "../src/types.js";
import { VdiQuorumConsumerContract } from "../src/generated/VdiQuorumConsumer.js";
import operatorSetJson from "../../../quorum/operator_set.json" with { type:"json" };

const API_URL=process.env.VDI_API_URL??"http://localhost:18081";
const NODE_URL=process.env.AZTEC_NODE_URL??"http://localhost:8080";
const OPERATOR_SET=operatorSetJson as QuorumOperatorSet;

async function main(){
 const wallet=await EmbeddedWallet.create(NODE_URL,{ephemeral:true});
 const [accountData]=await getInitialTestAccountsData(); if(!accountData)throw new Error("No Aztec test account available");
 const account=await wallet.createSchnorrInitializerlessAccount(accountData.secret,accountData.salt,accountData.signingKey);
 const client=new VDIClient({endpoint:API_URL}); const attestation=await client.getLatest(process.env.VDI_FEED??"BTC/USD");
 const payload=checkAttestation(attestation,{maxAgeSeconds:Number(process.env.VDI_MAX_AGE??900),expect:{operatorSetId:OPERATOR_SET.id}});
 const otherFeed=(process.env.VDI_FEED??"BTC/USD")==="BTC/USD"?"ETH/USD":"BTC/USD";
 const btcEth=[payload.feedId,checkAttestation(await client.getLatest(otherFeed)).feedId];
 if(otherFeed==="BTC/USD")btcEth.reverse();
 const commitment=process.env.VDI_OPERATOR_SET_COMMITMENT; if(!commitment)throw new Error("Set VDI_OPERATOR_SET_COMMITMENT to the value printed by go run ./cmd/vdi-commitment");
 const {contract}=await VdiQuorumConsumerContract.deploy(wallet,BigInt(commitment),btcEth[0]!,btcEth[1]!,payload.decimals,payload.operatorSetId,BigInt(process.env.VDI_MAX_AGE??"900")).send({from:account.address});
 const capsule=buildQuorumAttestationCapsule(contract.address,account.address,attestation,OPERATOR_SET);
 const interaction=createQuorumCapsuleConsumeInteraction(contract,capsule);
 const {result}=await interaction.simulate({from:account.address}); console.log("Verified private price:",result);
 await interaction.send({from:account.address}); console.log("Quorum attestation consumed.");
}
main().catch(error=>{console.error("VDI quorum demo failed:",error);process.exitCode=1;});
