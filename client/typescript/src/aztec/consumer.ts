import { VdiError } from "../errors.js";
import type { AttestationResponse } from "../types.js";

export const VDI_PAYLOAD_LENGTH = 107;
const SIGNATURE_BYTES = 32;
const LIMB_MASK = (1n << 128n) - 1n;

export interface VerifyAndConsumeArgs {
  /** 107 payload bytes, each represented as a JS integer in [0, 255] */
  payload: number[];
  sLo: bigint;
  sHi: bigint;
  eLo: bigint;
  eHi: bigint;
}

export interface VDIConsumerMethod {
  verify_and_consume: (
    payload: (number | bigint)[], sLo: bigint, sHi: bigint, eLo: bigint, eHi: bigint,
  ) => unknown;
}

export interface VDIConsumerLike {
  methods: VDIConsumerMethod;
}

function decodeHex(value: string, expectedBytes: number, field: string): Uint8Array {
  const hex = value.startsWith("0x") ? value.slice(2) : value;
  if (hex.length !== expectedBytes * 2 || !/^[0-9a-fA-F]+$/.test(hex)) {
    throw new VdiError("INVALID_ATTESTATION", `${field} must contain exactly ${expectedBytes} bytes of hex`);
  }
  const bytes = new Uint8Array(expectedBytes);
  for (let i = 0; i < expectedBytes; i++) bytes[i] = Number.parseInt(hex.slice(i * 2, i * 2 + 2), 16);
  return bytes;
}

function splitScalar(hex: string, field: string): {lo: bigint, hi: bigint} {
  const bytes = decodeHex(hex, SIGNATURE_BYTES, field);
  let value = 0n;
  for (const byte of bytes) value = (value << 8n) | BigInt(byte);
  return {lo: value & LIMB_MASK, hi: value >> 128n};
}

/**
 * Converts the API wire representation into the exact argument shape of
 * Main.methods.verify_and_consume. This is transport conversion only: it does
 * not decode or cryptographically verify the attestation.
 */
export function toVerifyAndConsumeArgs(attestation: AttestationResponse): VerifyAndConsumeArgs {
  const payloadBytes = decodeHex(attestation.payload_hex, VDI_PAYLOAD_LENGTH, "payload_hex");
  const s = splitScalar(attestation.s, "s");
  const e = splitScalar(attestation.e, "e");
  return {payload: Array.from(payloadBytes), sLo: s.lo, sHi: s.hi, eLo: e.lo, eHi: e.hi};
}

export function createVerifyAndConsumeInteraction(consumer: VDIConsumerLike, attestation: AttestationResponse): unknown {
  const args = toVerifyAndConsumeArgs(attestation);
  return consumer.methods.verify_and_consume(args.payload, args.sLo, args.sHi, args.eLo, args.eHi);
}