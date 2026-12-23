/** Profiles the private 3-of-5 quorum verification path. Requires a running Aztec network and API. */
import { EmbeddedWallet } from "@aztec-labs/wallets/embedded";
import { getInitialTestAccountsData } from "@aztec-labs/accounts/testing";
import { VDIClient, createQuorumCapsuleConsumeInteraction, checkAttestation } from "../src/index.js";
import { buildQuorumAttestationCapsule } from "../src/aztec/capsule-builder.js";
import type { QuorumOperatorSet } from "../src/types.js";
import { VdiQuorumConsumerContract } from "../src/generated/VdiQuorumConsumer.js";
import operatorSetJson from "../../../quorum/operator_set.json" with {type:"json"};
async function main(){
 const wallet=await EmbeddedWallet.create(process.env.AZTEC_NODE_URL??"http://localhost:8080",{ephemeral:true});
 const [d]=await getInitialTestAccountsData();if(!d)throw new Error("No test account");const account=await wallet.createSchnorrInitializerlessAccount(d.secret,d.salt,d.signingKey);
 const set=operatorSetJson as QuorumOperatorSet;const client=new VDIClient({endpoint:process.env.VDI_API_URL??"http://localhost:18081"});const att=await client.getLatest(process.env.VDI_FEED??"BTC/USD");
 const p=checkAttestation(att,{maxAgeSeconds:600,expect:{operatorSetId:set.id}});const commitmentValue=process.env.VDI_OPERATOR_SET_COMMITMENT;if(!commitmentValue)throw new Error("Set VDI_OPERATOR_SET_COMMITMENT to the trusted registry commitment");const commitment=BigInt(commitmentValue);
 const btc=checkAttestation(await client.getLatest("BTC/USD")).feedId;const eth=checkAttestation(await client.getLatest("ETH/USD")).feedId;
 const {contract}=await VdiQuorumConsumerContract.deploy(wallet,commitment,btc,eth,p.decimals,p.operatorSetId,600).send({from:account.address});
 const cap=buildQuorumAttestationCapsule(contract.address,account.address,att,set);const interaction=createQuorumCapsuleConsumeInteraction(contract,cap);
 const profile=await interaction.profile({from:account.address,profileMode:"gates"});let total=0;for(const step of profile.executionSteps){const gates=step.gateCount??0;total+=gates;console.log(`${String(gates).padStart(9)}  ${step.functionName}`);}console.log(`${String(total).padStart(9)}  TOTAL`);
}
main().catch(e=>{console.error("profile failed:",e);process.exitCode=1;});
