import { AztecAddress } from "@aztec-labs/aztec.js/addresses";
import { Fr } from "@aztec-labs/aztec.js/fields";
import { Capsule } from "@aztec-labs/aztec.js/tx";
import type { QuorumAttestationResponse, QuorumOperatorSet } from "../types.js";
import { quorumCapsuleFields, VDI_QUORUM_CAPSULE_SLOT } from "./capsule.js";

/** Creates the 132-Field 3-of-5 capsule for the deployed VdiQuorumConsumer. */
export function buildQuorumAttestationCapsule(contractAddress:AztecAddress,scope:AztecAddress,attestation:QuorumAttestationResponse,operatorSet:QuorumOperatorSet):Capsule {
  return new Capsule(contractAddress,new Fr(VDI_QUORUM_CAPSULE_SLOT),quorumCapsuleFields(attestation,operatorSet).map(v=>new Fr(v)),scope);
}
