import { VDIError, VDIErrorCode } from "./errors.js";

export function stripHexPrefix(value: string): string {
    return value.startsWith("0x") || value.startsWith("0X") ? value.slice(2) : value;
}

export function decodeHex(
    value: string, 
    expectedBytes: number, 
    field: string,
    code: VDIErrorCode = "INVALID_ATTESTATION",
): Uint8Array {
    const hex = stripHexPrefix(value);
    if (hex.length !== expectedBytes * 2 || !/^[0-9a-fA-F]*$/.test(hex)) {
        throw new VDIError(code, `${field} must contain exactly ${expectedBytes} bytes of hex`, {
            details: { field, expectedBytes, gotHexChars: hex.length },
        });
    }
    const bytes = new Uint8Array(expectedBytes);
    for (let i = 0; i < expectedBytes; i++) bytes[i] = Number.parseInt(hex.slice(i * 2, i * 2 + 2), 16);
    return bytes
}

export function bytesToBigInt(bytes: Uint8Array): bigint {
    let value = 0n;
    for (const byte of bytes) value = (value << 8n) | BigInt(byte);
    return value;
}

export function bytesToHex(bytes: Uint8Array): string {
    return Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
}
