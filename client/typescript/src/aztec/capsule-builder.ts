import { AztecAddress } from "@aztec-labs/aztec.js/addresses";
import { AttestationResponse } from "../types.js";
import { Capsule } from "@aztec-labs/aztec.js/tx";
import { attestationCapsuleFields, VDI_ATTESTATION_CAPSULE_SLOT } from "./capsule.js";
import { Fr } from "@aztec-labs/aztec.js/fields";

/**
 * @param contractAddress the consumer contract (capsules are per-contract)
 * @param scope the account that sends the tx; the contract reads the capsule under msg_sender
 */
export function buildAttestationCapsule(
    contractAddress: AztecAddress,
    scope: AztecAddress,
    attestation: AttestationResponse,
): Capsule {
    return new Capsule(
        contractAddress,
        new Fr(VDI_ATTESTATION_CAPSULE_SLOT),
        attestationCapsuleFields(attestation).map((value) => new Fr(value)),
        scope,
    );
}