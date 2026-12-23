import { VDIError } from "./errors.js";
import type { FeedInfo, FeedListResponse, FeedSnapshot, QuorumAttestationResponse, QuorumOperatorSet } from "./types.js";

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}
function bad(message: string, field?: string): VDIError {
  return field ? new VDIError("BAD_RESPONSE", message, { details: { field } }) : new VDIError("BAD_RESPONSE", message);
}
function string(record: Record<string, unknown>, key: string): string {
  const v = record[key]; if (typeof v !== "string") throw bad(`Invalid API field: ${key}`, key); return v;
}
function uint(record: Record<string, unknown>, key: string): number | string {
  const v = record[key];
  if ((typeof v === "string" && /^(0|[1-9]\d*)$/.test(v)) || (typeof v === "number" && Number.isSafeInteger(v) && v >= 0)) return v;
  throw bad(`Invalid unsigned integer API field: ${key}`, key);
}
function smallUInt(record: Record<string, unknown>, key: string, max = Number.MAX_SAFE_INTEGER): number {
  const v = record[key]; if (typeof v !== "number" || !Number.isSafeInteger(v) || v < 0 || v > max) throw bad(`Invalid API integer field: ${key}`, key); return v;
}
function parseFeed(item: unknown): FeedInfo {
  if (!isRecord(item)) throw bad("Invalid feed entry");
  const group = item.group === undefined ? undefined : string(item, "group");
  return { id: string(item, "id"), decimals: smallUInt(item, "decimals", 255), ...(group === undefined ? {} : { group }) };
}
export function parseFeedList(data: unknown): FeedListResponse {
  if (!isRecord(data) || !Array.isArray(data.feeds)) throw bad("Invalid feeds response");
  return { feeds: data.feeds.map(parseFeed) };
}
export function parseFeedSnapshot(data: unknown): FeedSnapshot {
  if (!isRecord(data)) throw bad("Invalid feed response");
  const group = data.group === undefined ? undefined : string(data, "group");
  return { feed: string(data,"feed"), value: string(data,"value"), decimals: smallUInt(data,"decimals",255), round_id:uint(data,"round_id"), observed_at:uint(data,"observed_at"), issued_at:uint(data,"issued_at"), valid_until:uint(data,"valid_until"), ...(group === undefined ? {} : { group }) };
}
export function parseQuorumAttestation(data: unknown): QuorumAttestationResponse {
  if (!isRecord(data) || !Array.isArray(data.signatures)) throw bad("Invalid quorum attestation response");
  const signatures = data.signatures.map((item, i) => {
    if (!isRecord(item)) throw bad(`Invalid signature at index ${i}`);
    return { signer_id: smallUInt(item,"signer_id",255), s: string(item,"s"), e: string(item,"e") };
  });
  const group = data.group === undefined ? undefined : string(data,"group");
  const threshold=smallUInt(data,"threshold",255);
  if(threshold!==3 || signatures.length<3) throw bad("Quorum response must contain at least three signatures and declare threshold 3");
  return {
    feed:string(data,"feed"), value:string(data,"value"), decimals:smallUInt(data,"decimals",255),
    round_id:uint(data,"round_id"), observed_at:uint(data,"observed_at"), issued_at:uint(data,"issued_at"), valid_until:uint(data,"valid_until"),
    operator_set_id:uint(data,"operator_set_id"), payload_hex:string(data,"payload_hex"), digest_hex:string(data,"digest_hex"),
    source_count:smallUInt(data,"source_count",255), spread_bps:smallUInt(data,"spread_bps",0xffff_ffff),
    threshold, signatures, ...(group === undefined ? {} : { group }),
    ...(typeof data.s === "string" ? { s:data.s } : {}), ...(typeof data.e === "string" ? { e:data.e } : {}),
  };
}
const FIELD_MODULUS=21888242871839275222246405745257275088548364400416034343698204186575808495617n;
export function validateOperatorSet(value: QuorumOperatorSet): QuorumOperatorSet {
  if (!value || !Number.isInteger(value.id) || value.id < 0 || value.id > 0xffff_ffff) throw new VDIError("INVALID_ARGUMENT", "operator set id must be a uint32");
  if (value.threshold !== 3 || !Array.isArray(value.operators) || value.operators.length !== 5) throw new VDIError("INVALID_ARGUMENT", "Noir quorum requires exactly 3-of-5 operators");
  const ops = [...value.operators].sort((a,b)=>a.id-b.id);
  const ids = new Set<number>(), keys = new Set<string>();
  for (const op of ops) {
    if (!op || typeof op !== "object" || !Number.isInteger(op.id) || op.id < 1 || op.id > 255 || ids.has(op.id)) throw new VDIError("INVALID_ARGUMENT", "operator IDs must be unique uint8 values in [1,255]");
    ids.add(op.id);
    const x = parseFieldHex(op.pk_x, `operator ${op.id} pk_x`), y = parseFieldHex(op.pk_y, `operator ${op.id} pk_y`);
    const key = `${x}:${y}`; if (keys.has(key)) throw new VDIError("INVALID_ARGUMENT", "operator public keys must be distinct"); keys.add(key);
  }
  return { id:value.id, threshold:3, operators:ops };
}
export function parseFieldHex(value: string, field: string): bigint {
  if (typeof value !== "string" || !/^(0x)?[0-9a-fA-F]{64}$/.test(value)) throw new VDIError("INVALID_ARGUMENT", `${field} must be exactly 32 bytes of hex`);
  const parsed=BigInt(value.startsWith("0x") ? value : `0x${value}`);
  if(parsed>=FIELD_MODULUS) throw new VDIError("INVALID_ARGUMENT", `${field} is outside the BN254 field`);
  return parsed;
}
