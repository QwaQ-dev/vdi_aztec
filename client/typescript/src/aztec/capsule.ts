import { bytesToBigInt, decodeHex } from "../hex.js";
import { VDI_PAYLOAD_LENGTH } from "../payload.js";
import { VDIError } from "../errors.js";
import type { QuorumAttestationResponse, QuorumOperatorSet } from "../types.js";
import { validateOperatorSet } from "../validation.js";
import { toBigInt } from "../payload.js";
import type { ContractFunctionInteraction } from "@aztec-labs/aztec.js/contracts";
import type { Capsule } from "@aztec-labs/aztec.js/tx";

export const VDI_QUORUM_CAPSULE_SLOT=2n;
export const VDI_QUORUM_CAPSULE_FIELD_COUNT=132;
const LIMB_MASK=(1n<<128n)-1n;
function splitScalar(hex:string,field:string){const n=bytesToBigInt(decodeHex(hex,32,field,"INVALID_SIGNATURE"));return {lo:n&LIMB_MASK,hi:n>>128n};}

/** Returns the exact QuorumCapsule struct order consumed by Noir (132 Fields). */
export function quorumCapsuleFields(attestation:QuorumAttestationResponse, inputSet:QuorumOperatorSet):bigint[] {
  const set=validateOperatorSet(inputSet);
  if(toBigInt(attestation.operator_set_id,"operator_set_id")!==BigInt(set.id))throw new VDIError("MISMATCH","Attestation belongs to a different operator set");
  if(attestation.threshold!==3)throw new VDIError("INVALID_ATTESTATION","Certificate threshold is not the Noir 3-of-5 threshold");
  if(attestation.signatures.length<3)throw new VDIError("INVALID_ATTESTATION","Quorum certificate has fewer than three signatures");
  const payload=decodeHex(attestation.payload_hex,VDI_PAYLOAD_LENGTH,"payload_hex","INVALID_PAYLOAD");
  const byId=new Map(set.operators.map((op,index)=>[op.id,{op,index}]));
  const seen=new Set<number>();
  const signatures=attestation.signatures.map(sig=>{
    const found=byId.get(sig.signer_id); if(!found)throw new VDIError("INVALID_SIGNATURE",`Unknown signer id ${sig.signer_id}`);
    if(seen.has(sig.signer_id))throw new VDIError("INVALID_SIGNATURE",`Duplicate signer id ${sig.signer_id}`); seen.add(sig.signer_id);
    return {index:found.index,s:splitScalar(sig.s,`signature ${sig.signer_id} s`),e:splitScalar(sig.e,`signature ${sig.signer_id} e`)};
  }).sort((a,b)=>a.index-b.index).slice(0,3);
  if(signatures.length!==3)throw new VDIError("INVALID_ATTESTATION","Quorum certificate must contain at least three valid signers");
  const xs=set.operators.map(op=>BigInt(op.pk_x)); const ys=set.operators.map(op=>BigInt(op.pk_y));
  const out=[...Array.from(payload,b=>BigInt(b)),...xs,...ys,...signatures.map(s=>BigInt(s.index)),...signatures.map(s=>s.s.lo),...signatures.map(s=>s.s.hi),...signatures.map(s=>s.e.lo),...signatures.map(s=>s.e.hi)];
  if(out.length!==VDI_QUORUM_CAPSULE_FIELD_COUNT)throw new VDIError("INVALID_ATTESTATION",`Internal capsule layout error: ${out.length} fields`);
  return out;
}

export interface VDIQuorumCapsuleConsumerLike { methods:{ verify_and_consume_from_capsule:(feedId:bigint)=>ContractFunctionInteraction }; }
export function createQuorumCapsuleConsumeInteraction(consumer:VDIQuorumCapsuleConsumerLike,capsule:Capsule):ContractFunctionInteraction {
  // The feed is taken from the signed payload inside the capsule (bytes 17..48).
  if(capsule.data.length!==VDI_QUORUM_CAPSULE_FIELD_COUNT)throw new VDIError("INVALID_ARGUMENT","Not a VDI quorum capsule");
  const feedId=capsule.data.slice(17,49).reduce((acc,byte)=>(acc<<8n)|byte.toBigInt(),0n);
  return consumer.methods.verify_and_consume_from_capsule(feedId).with({capsules:[capsule]});
}
