import { DOMAIN_TEXT, DOMAIN_HEX } from '../constants/protocol';

// ---------------------------------------------------------------------------
// Real 107-byte Payload Decoder
// ---------------------------------------------------------------------------
export function hexToBytes(hexStr) {
  const clean = (hexStr || '').trim().replace(/^0x/i, '');
  if (!clean.length || clean.length % 2 !== 0 || !/^[0-9a-fA-F]+$/.test(clean)) {
    return null;
  }
  const bytes = new Uint8Array(clean.length / 2);
  for (let i = 0; i < clean.length; i += 2) {
    bytes[i / 2] = parseInt(clean.slice(i, i + 2), 16);
  }
  return bytes;
}

export function bytesToHex(bytes) {
  return Array.from(bytes)
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('');
}

export function bytesToBigIntBE(bytes) {
  let result = BigInt(0);
  for (let i = 0; i < bytes.length; i++) {
    result = (result << BigInt(8)) | BigInt(bytes[i]);
  }
  return result;
}

export function decodeAttestationV1Payload(hexStr) {
  const bytes = hexToBytes(hexStr);
  const errors = [];
  if (!bytes) {
    return { ok: false, errors: ['Input is not valid hexadecimal (must be even-length hex chars, optional 0x prefix).'] };
  }
  if (bytes.length !== 107) {
    return {
      ok: false,
      errors: [`Invalid payload length: got ${bytes.length} bytes, expected exactly 107 bytes.`],
    };
  }

  const domainBytes = bytes.slice(0, 16);
  const domainHex = bytesToHex(domainBytes);
  const domainAscii = Array.from(domainBytes)
    .filter((b) => b !== 0)
    .map((b) => String.fromCharCode(b))
    .join('');

  if (domainHex !== DOMAIN_HEX) {
    errors.push(`Invalid domain separator: expected ${DOMAIN_HEX} (${DOMAIN_TEXT}), got ${domainHex}.`);
  }

  const version = bytes[16];
  if (version !== 1) {
    errors.push(`Unsupported version: expected 1, got ${version}.`);
  }

  const feedId = '0x' + bytesToHex(bytes.slice(17, 49));
  const value = bytesToBigIntBE(bytes.slice(49, 65));
  if (value === BigInt(0)) errors.push('Encoder rule violation: value must be > 0.');

  const decimals = bytes[65];
  const observedAt = Number(bytesToBigIntBE(bytes.slice(66, 74)));
  const issuedAt = Number(bytesToBigIntBE(bytes.slice(74, 82)));
  const validUntil = Number(bytesToBigIntBE(bytes.slice(82, 90)));
  const roundId = bytesToBigIntBE(bytes.slice(90, 98));
  const sourceCount = bytes[98];
  const spreadBps = Number(bytesToBigIntBE(bytes.slice(99, 103)));
  const operatorSetId = Number(bytesToBigIntBE(bytes.slice(103, 107)));

  if (sourceCount === 0) errors.push('Encoder rule violation: source_count must be >= 1.');
  if (issuedAt < observedAt) errors.push('Timestamp rule violation: issued_at < observed_at.');
  if (validUntil <= issuedAt) errors.push('Timestamp rule violation: valid_until <= issued_at.');

  return {
    ok: errors.length === 0,
    errors,
    length: bytes.length,
    fields: {
      domainAscii,
      domainHex,
      version,
      feedId,
      valueRaw: value.toString(),
      decimals,
      observedAt,
      issuedAt,
      validUntil,
      roundId: roundId.toString(),
      sourceCount,
      spreadBps,
      operatorSetId,
    },
  };
}
