import type { ContractFunctionInteraction } from "@aztec-labs/aztec.js/contracts";
import { decodeHex, bytesToBigInt } from "../hex.js";
import { VDI_PAYLOAD_LENGTH } from "../payload.js";
import type { AttestationResponse } from "../types.js";

export { VDI_PAYLOAD_LENGTH };

const SCALAR_BYTES = 32;
const LIMB_MASK = (1n << 128n) - 1n;

/** Arguments of `verify_and_consume`, in call order. */
export interface VerifyAndConsumeArgs {
  /** 107 payload bytes, each a JS integer in [0, 255]. */
  payload: number[];
  sLo: bigint;
  sHi: bigint;
  eLo: bigint;
  eHi: bigint;
}

/**
 * The slice of the generated contract class the SDK needs. The generated
 * `MainContract` / `VDIConsumerContract` satisfies it structurally, so the SDK
 * does not depend on the generated code (or its 1.6 MB artifact).
 */
export interface VDIConsumerLike {
  methods: {
    verify_and_consume: (
      payload: (number | bigint)[],
      sLo: bigint,
      sHi: bigint,
      eLo: bigint,
      eHi: bigint,
    ) => ContractFunctionInteraction;
  };
}

/** @deprecated Use `VDIConsumerLike["methods"]["verify_and_consume"]`. */
export type VDIConsumerMethod = VDIConsumerLike["methods"];

function splitScalar(hex: string, field: string): { lo: bigint; hi: bigint } {
  const value = bytesToBigInt(decodeHex(hex, SCALAR_BYTES, field, "INVALID_SIGNATURE"));
  return { lo: value & LIMB_MASK, hi: value >> 128n };
}

/**
 * Converts the API wire representation into the exact argument shape of
 * `verify_and_consume` (the 256-bit scalars s and e are split into 128-bit
 * limbs). Transport conversion only: nothing is decoded or verified here.
 */
export function toVerifyAndConsumeArgs(attestation: AttestationResponse): VerifyAndConsumeArgs {
  const payload = decodeHex(attestation.payload_hex, VDI_PAYLOAD_LENGTH, "payload_hex", "INVALID_PAYLOAD");
  const s = splitScalar(attestation.s, "s");
  const e = splitScalar(attestation.e, "e");
  return { payload: Array.from(payload), sLo: s.lo, sHi: s.hi, eLo: e.lo, eHi: e.hi };
}

/** Builds the (unsent) `verify_and_consume` interaction for an attestation. */
export function createVerifyAndConsumeInteraction(
  consumer: VDIConsumerLike,
  attestation: AttestationResponse,
): ContractFunctionInteraction {
  const { payload, sLo, sHi, eLo, eHi } = toVerifyAndConsumeArgs(attestation);
  return consumer.methods.verify_and_consume(payload, sLo, sHi, eLo, eHi);
}
