import { VDIError } from "./errors.js";
import { bytesToBigInt, bytesToHex, decodeHex } from "./hex.js";
import { AttestationResponse, UintLike } from "./types.js";

export const VDI_PAYLOAD_LENGTH = 107;
export const VDI_DOMAIN = "VDI-ATTEST-V1";
export const VDI_PAYLOAD_VERSION = 1;

// attestation-v1 byte offsets (big-endian integers)
const OFFSET = {
    domain: 0,          // 16 bytes, ASCII, zero padded
    version: 16,        // 1 byte
    feedId: 17,         // 32 bytes (BN254 field element)
    value: 49,          // 16 bytes (u128)
    decimals: 65,       // 1 byte
    observedAt: 66,     // u64
    issuedAt: 74,       // u64
    validUntil: 82,     // u64
    roundId: 90,        // u64
    sourceCount: 98,    // u8 
    spreadBps: 99,      // u32 
    operatorSetId: 103, // u32
} as const;

export interface DecodedPayload {
    version: number;
    // feed_id as the field element the contract stores
    feedId: bigint;
    // feed_id as 0x-prefixed 32-byte hex
    feedIdHex: string;
    value: bigint;
    decimals: number;
    observedAt: bigint;
    issuedAt: bigint;
    validUntil: bigint;
    roundId: bigint;
    // Number of sources accepted the aggregate
    sourceCount: number;
    // Aggregation spread in basis points
    spreadBps: number;
    operatorSetId: number;
}

const readUint = (bytes: Uint8Array, offset: number, length: number) => bytesToBigInt(bytes.subarray(offset, offset + length));

// Converts a wire uint (safe integer or decimal string) to bigint
export function toBigInt(value: UintLike, field = "value"): bigint {
    if (typeof value === "number") {
        if (!Number.isSafeInteger(value) || value < 0) {
            throw new VDIError("INVALID_ARGUMENT", `${field} must be a non-negative safe integer`);
        }
        return BigInt(value);
    }
    if (!/^(0|[1-9]\d*)$/.test(value)) {
        throw new VDIError("INVALID_ARGUMENT", `${field} must be an unsigned decimal string`);
    }
    return BigInt(value);
}

// Decodes the attestation-v1 payload. Structural decoding only; no signature check
export function decodePayload(payloadHex: string): DecodedPayload {
    const bytes = decodeHex(payloadHex, VDI_PAYLOAD_LENGTH, "payload_hex", "INVALID_PAYLOAD");

    const domain = new TextDecoder().decode(bytes.subarray(OFFSET.domain, OFFSET.version)).replace(/\0+$/, "");
    if (domain !== VDI_DOMAIN) {
        throw new VDIError("INVALID_PAYLOAD", `Unexpected payload domain "${domain}"`, { details: { domain } });
    }
    const version = bytes[OFFSET.version]!;
    if (version !== VDI_PAYLOAD_VERSION) {
        throw new VDIError("INVALID_PAYLOAD", `Unsupported payload version ${version}`, { details: { version } })
    }

    const feedIdBytes = bytes.subarray(OFFSET.feedId, OFFSET.value);
    return {
        version,
        feedId: bytesToBigInt(feedIdBytes),
        feedIdHex: `0x${bytesToHex(feedIdBytes)}`,
        value: readUint(bytes, OFFSET.value, 16),
        decimals: bytes[OFFSET.decimals]!,
        observedAt: readUint(bytes, OFFSET.observedAt, 8),
        issuedAt: readUint(bytes, OFFSET.issuedAt, 8),
        validUntil: readUint(bytes, OFFSET.validUntil, 8),
        roundId: readUint(bytes, OFFSET.roundId, 8),
        sourceCount: bytes[OFFSET.sourceCount]!,
        spreadBps: Number(readUint(bytes, OFFSET.spreadBps, 4)),
        operatorSetId: Number(readUint(bytes, OFFSET.operatorSetId, 4)),
    };
}

export interface CheckOptions {
    // Unix seconds. Defaults to the local clock
    now?: number | bigint;
    // Mirror of the contract's max_age (seconds). Omit to skip the TOO_OLD check
    maxAgeSeconds?: number | bigint;
    // Values the caller expects; any difference throws MISMATCH
    expect?: { feedId?: bigint, decimals?: number, operatorSetId?: number };
}

/**
 * Cheap client-side pre-flight: checks that the API JSON agrees with the signed
 * payload, that the attestation is not expired or too old, and optionally that
 * it matches what the consumer contract was deployed with. It does NOT verify
 * the signature or digest; the Noir contract does that. Its purpose is to fail
 * fast, before spending time proving
 */
export function checkAttestation(attestation: AttestationResponse, options: CheckOptions = {}): DecodedPayload {
    const payload = decodePayload(attestation.payload_hex);

    const mismatches: string[] = [];
    const same = (field: string, json: bigint, signed: bigint) => {
        if (json !== signed) mismatches.push(field);
    };
    same("value", toBigInt(attestation.value, "value"), payload.value);
    same("decimals", BigInt(attestation.decimals), BigInt(payload.decimals));
    same("round_id", toBigInt(attestation.round_id, "round_id"), payload.roundId);
    same("observed_at", toBigInt(attestation.observed_at, "observed_at"), payload.observedAt);
    same("issued_at", toBigInt(attestation.issued_at, "issued_at"), payload.issuedAt);
    same("valid_until", toBigInt(attestation.valid_until, "valid_until"), payload.validUntil);
    same("operator_set_id", toBigInt(attestation.operator_set_id, "operator_set_id"), BigInt(payload.operatorSetId));
    if (mismatches.length > 0) {
        throw new VDIError("MISMATCH", `API JSON disagrees with the signed payload: ${mismatches.join(", ")}`, {
            details: { fields: mismatches },
        });
    }

    const expected = options.expect;
    if (expected?.feedId !== undefined && expected.feedId !== payload.feedId) {
        throw new VDIError("MISMATCH", "feed_id differs from the expected feed", {
            details: { expected: expected.feedId.toString(), got: payload.feedId.toString() },
        });
    }
    if (expected?.decimals !== undefined && expected.decimals !== payload.decimals) {
        throw new VDIError("MISMATCH", "decimals differs from the expected value", {
            details: { expected: expected.decimals, got: payload.decimals },
        });
    }
    if (expected?.operatorSetId !== undefined && expected.operatorSetId !== payload.operatorSetId) {
        throw new VDIError("MISMATCH", "operator_set_id differs from the expected value", {
            details: { expected: expected.operatorSetId, got: payload.operatorSetId },
        });
    }

    const now = BigInt(options.now ?? Math.floor(Date.now() / 1000));
    if (now >= payload.validUntil) {
        throw new VDIError("EXPIRED", "Attestation has expired", {
            details: { now: now.toString(), validUntil: payload.validUntil.toString() },
        });
    }
    if (options.maxAgeSeconds !== undefined && now > payload.observedAt + BigInt(options.maxAgeSeconds)) {
        throw new VDIError("TOO_OLD", "Attestation observed_at is older than max age", {
            details: { now: now.toString(), observedAt: payload.observedAt.toString(), maxAgeSeconds: String(options.maxAgeSeconds) },
        });
    }

    return payload;
}