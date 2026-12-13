import { bytesToBigInt, decodeHex } from "../hex.js";
import { VDI_PAYLOAD_LENGTH, VDI_PAYLOAD_VERSION } from "../payload.js";
import { AttestationResponse } from "../types.js";
import type { ContractFunctionInteraction } from "@aztec-labs/aztec.js/contracts";
import type { Capsule } from "@aztec-labs/aztec.js/tx";

export const VDI_ATTESTATION_CAPSULE_SLOT = 1n;

export const VDI_CAPSULE_FIELD_COUNT = VDI_PAYLOAD_LENGTH + 4;

const SCALAR_BYTES = 32;
const LIMB_MASK = (1n << 128n) - 1n;

function splitScalar(hex:string, field: string): { lo: bigint, hi: bigint } {
  const value = bytesToBigInt(decodeHex(hex, SCALAR_BYTES, field, "INVALID_SIGNATURE"));
  return { lo: value & LIMB_MASK, hi: value >> 128n };
}

/**
 * Serializes an attestation exactly like Noir's `AttestationCapsule` derive(Serialize):
 * [payload[0..107], s_lo, s_hi, e_lo, e_hi]. Transport conversion only, nothing is verified here.
 */
export function attestationCapsuleFields(attestation: AttestationResponse): bigint[] {
  const payload = decodeHex(attestation.payload_hex, VDI_PAYLOAD_LENGTH, "payload_hex", "INVALID_PAYLOAD");
  const s = splitScalar(attestation.s, "s");
  const e = splitScalar(attestation.e, "e");
  return [...Array.from(payload, (byte) => BigInt(byte)), s.lo, s.hi, e.lo, e.hi];
}

/** The slice of the generated contract class the capsule path needs */
export interface VDICapsuleConsumerLike {
  methods: {
    verify_and_consume_from_capsule: () => ContractFunctionInteraction;
  };
}

/**
 * Builds the (unset) capsule-path interaction. The capsule travels with this transaction only
 * Build it with `buildAttestationCapsule` from "@vdi-oracle/sdk/capsule"
 */
export function createCapsuleConsumeInteraction(
  consumer: VDICapsuleConsumerLike,
  capsule: Capsule,
): ContractFunctionInteraction {
  return consumer.methods.verify_and_consume_from_capsule().with({ capsules: [capsule] });
}