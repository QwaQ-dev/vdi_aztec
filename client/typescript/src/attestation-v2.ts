export const VDI_V2_HEADER_LENGTH = 217;
export const VDI_V2_VERSION = 2;
export const VDI_V2_SUITE_GRUMPKIN_SCHNORR = 0x01;
export const VDI_V2_SUITE_ML_DSA_65_RESERVED = 0x02;
export const VDI_V2_DOMAIN = new Uint8Array([
  0x56, 0x44, 0x49, 0x2d, 0x41, 0x54, 0x54, 0x45,
  0x53, 0x54, 0x2d, 0x56, 0x32, 0x00, 0x00, 0x00,
]);

export interface AttestationV2Header {
  suiteId: number;
  networkId: Uint8Array;
  feedId: Uint8Array;
  schemaHash: Uint8Array;
  valueHash: Uint8Array;
  observedAt: bigint;
  issuedAt: bigint;
  validUntil: bigint;
  roundId: bigint;
  operatorSetId: number;
  sourceCount: number;
  aggregationId: number;
  sourceCommitment: Uint8Array;
}

export type CanonicalCBOR =
  | null | boolean | string | Uint8Array | bigint | number
  | readonly CanonicalCBOR[]
  | { readonly [key: string]: CanonicalCBOR };

const sha256 = async (...parts: Uint8Array[]): Promise<Uint8Array> => {
  const input = concat(...parts);
  return new Uint8Array(await globalThis.crypto.subtle.digest("SHA-256", input));
};
const utf8 = (s: string): Uint8Array => { const bytes = new TextEncoder().encode(s); if (new TextDecoder("utf-8", { fatal: true }).decode(bytes) !== s) throw new Error("invalid UTF-8 text string"); return bytes; };
const concat = (...parts: Uint8Array[]): Uint8Array<ArrayBuffer> => {
  const out = new Uint8Array(parts.reduce((n, p) => n + p.length, 0));
  let offset = 0;
  for (const part of parts) { out.set(part, offset); offset += part.length; }
  return out;
};
const assertBytes32 = (v: Uint8Array, field: string): void => {
  if (!(v instanceof Uint8Array) || v.length !== 32) throw new Error(`${field} must be exactly 32 bytes`);
};

function writeUintBE(value: bigint, width: number, field: string): Uint8Array {
  const max = 1n << BigInt(width * 8);
  if (value < 0n || value >= max) throw new Error(`${field} does not fit u${width * 8}`);
  const out = new Uint8Array(width);
  let n = value;
  for (let i = width - 1; i >= 0; i--) { out[i] = Number(n & 0xffn); n >>= 8n; }
  return out;
}
function readUintBE(bytes: Uint8Array, offset: number, width: number): bigint {
  let n = 0n;
  for (let i = offset; i < offset + width; i++) n = (n << 8n) | BigInt(bytes[i]!);
  return n;
}
function checkedNumber(value: number, max: number, field: string): Uint8Array {
  if (!Number.isInteger(value) || value < 0 || value > max) throw new Error(`${field} is out of range`);
  return new Uint8Array([value]);
}

export function encodeAttestationV2Header(h: AttestationV2Header): Uint8Array {
  if (h.suiteId !== VDI_V2_SUITE_GRUMPKIN_SCHNORR && h.suiteId !== VDI_V2_SUITE_ML_DSA_65_RESERVED) {
    throw new Error(`unsupported V2 suite id: ${h.suiteId}`);
  }
  for (const [name, value] of [["networkId", h.networkId], ["feedId", h.feedId], ["schemaHash", h.schemaHash], ["valueHash", h.valueHash], ["sourceCommitment", h.sourceCommitment]] as const) assertBytes32(value, name);
  if (h.observedAt > h.issuedAt || h.issuedAt >= h.validUntil) throw new Error("invalid V2 timestamp ordering");
  const bytes = concat(
    VDI_V2_DOMAIN,
    checkedNumber(VDI_V2_VERSION, 0xff, "version"),
    checkedNumber(h.suiteId, 0xff, "suiteId"),
    h.networkId, h.feedId, h.schemaHash, h.valueHash,
    writeUintBE(h.observedAt, 8, "observedAt"),
    writeUintBE(h.issuedAt, 8, "issuedAt"),
    writeUintBE(h.validUntil, 8, "validUntil"),
    writeUintBE(h.roundId, 8, "roundId"),
    writeUintBE(BigInt(h.operatorSetId), 4, "operatorSetId"),
    writeUintBE(BigInt(h.sourceCount), 2, "sourceCount"),
    checkedNumber(h.aggregationId, 0xff, "aggregationId"),
    h.sourceCommitment,
  );
  if (bytes.length !== VDI_V2_HEADER_LENGTH) throw new Error(`internal V2 header length ${bytes.length}`);
  return bytes;
}

export function decodeAttestationV2Header(bytes: Uint8Array): AttestationV2Header {
  if (bytes.length !== VDI_V2_HEADER_LENGTH) throw new Error(`V2 header must be ${VDI_V2_HEADER_LENGTH} bytes`);
  for (let i = 0; i < 16; i++) if (bytes[i] !== VDI_V2_DOMAIN[i]) throw new Error("invalid V2 domain");
  if (bytes[16] !== VDI_V2_VERSION) throw new Error("unsupported V2 version");
  const suiteId = bytes[17]!;
  if (suiteId !== VDI_V2_SUITE_GRUMPKIN_SCHNORR && suiteId !== VDI_V2_SUITE_ML_DSA_65_RESERVED) throw new Error("unsupported V2 suite");
  const slice32 = (start: number) => bytes.slice(start, start + 32);
  const h: AttestationV2Header = {
    suiteId, networkId: slice32(18), feedId: slice32(50), schemaHash: slice32(82), valueHash: slice32(114),
    observedAt: readUintBE(bytes, 146, 8), issuedAt: readUintBE(bytes, 154, 8), validUntil: readUintBE(bytes, 162, 8),
    roundId: readUintBE(bytes, 170, 8), operatorSetId: Number(readUintBE(bytes, 178, 4)),
    sourceCount: Number(readUintBE(bytes, 182, 2)), aggregationId: bytes[184]!, sourceCommitment: slice32(185),
  };
  if (h.observedAt > h.issuedAt || h.issuedAt >= h.validUntil) throw new Error("invalid V2 timestamp ordering");
  return h;
}

export async function vdiV2NetworkId(canonicalNetworkDescriptor: string): Promise<Uint8Array> {
  if (!canonicalNetworkDescriptor) throw new Error("network descriptor is required");
  return sha256(utf8("VDI-NETWORK-V1\0"), utf8(canonicalNetworkDescriptor));
}
export async function vdiV2FeedId(feedName: string): Promise<Uint8Array> {
  if (!feedName) throw new Error("feed name is required");
  const out = new Uint8Array(32);
  out.set((await sha256(utf8(feedName))).subarray(0, 31), 1);
  return out;
}

function cborHead(major: number, n: bigint): Uint8Array {
  const prefix = major << 5;
  if (n < 0n) throw new Error("CBOR length/integer cannot be negative");
  if (n < 24n) return new Uint8Array([prefix | Number(n)]);
  if (n <= 0xffn) return new Uint8Array([prefix | 24, Number(n)]);
  if (n <= 0xffffn) return concat(new Uint8Array([prefix | 25]), writeUintBE(n, 2, "CBOR uint16"));
  if (n <= 0xffffffffn) return concat(new Uint8Array([prefix | 26]), writeUintBE(n, 4, "CBOR uint32"));
  return concat(new Uint8Array([prefix | 27]), writeUintBE(n, 8, "CBOR uint64"));
}
function compareCanonicalKeys(a: Uint8Array, b: Uint8Array): number {
  if (a.length !== b.length) return a.length - b.length;
  for (let i = 0; i < a.length; i++) if (a[i] !== b[i]) return a[i]! - b[i]!;
  return 0;
}
export function encodeCanonicalCBOR(value: CanonicalCBOR): Uint8Array {
  if (value === null) return new Uint8Array([0xf6]);
  if (typeof value === "boolean") return new Uint8Array([value ? 0xf5 : 0xf4]);
  if (typeof value === "bigint") return value >= 0n ? cborHead(0, value) : cborHead(1, -1n - value);
  if (typeof value === "number") {
    if (!Number.isSafeInteger(value)) throw new Error("CBOR numbers must be safe integers; use bigint for large integers");
    return value >= 0 ? cborHead(0, BigInt(value)) : cborHead(1, BigInt(-1 - value));
  }
  if (typeof value === "string") { const b = utf8(value); return concat(cborHead(3, BigInt(b.length)), b); }
  if (value instanceof Uint8Array) return concat(cborHead(2, BigInt(value.length)), value);
  if (Array.isArray(value)) return concat(cborHead(4, BigInt(value.length)), ...value.map(encodeCanonicalCBOR));
  if (typeof value === "object") {
    const entries = Object.entries(value).map(([key, v]) => ({ key: encodeCanonicalCBOR(key), value: v }));
    entries.sort((a, b) => compareCanonicalKeys(a.key, b.key));
    const encoded: Uint8Array[] = [cborHead(5, BigInt(entries.length))];
    for (const entry of entries) encoded.push(entry.key, encodeCanonicalCBOR(entry.value));
    return concat(...encoded);
  }
  throw new Error("unsupported deterministic CBOR value");
}

export async function vdiV2SchemaHash(canonicalSchema: Uint8Array): Promise<Uint8Array> {
  if (canonicalSchema.length === 0) throw new Error("schema document is empty");
  return sha256(canonicalSchema);
}
export async function vdiV2ValueHash(schemaHash: Uint8Array, canonicalValue: Uint8Array): Promise<Uint8Array> {
  assertBytes32(schemaHash, "schemaHash");
  return sha256(utf8("VDI-VALUE-V2\0"), schemaHash, writeUintBE(BigInt(canonicalValue.length), 4, "value length"), canonicalValue);
}
export async function vdiV2SourceCommitment(canonicalManifest?: Uint8Array): Promise<Uint8Array> {
  if (!canonicalManifest || canonicalManifest.length === 0) return new Uint8Array(32);
  return sha256(utf8("VDI-SOURCES-V2\0"), writeUintBE(BigInt(canonicalManifest.length), 4, "manifest length"), canonicalManifest);
}
