import { VDIError } from "./errors.js";
import type { AttestationResponse, FeedInfo, FeedListResponse, FeedSnapshot } from "./types.js";

const UINT_STRING = /^(0|[1-9]\d*)$/;
const UINT_HINT = "uint64 metadata should be sent as unsigned decimal strings (or safe integers) to preserve precision";

function isRecord(value: unknown): value is Record<string, unknown> {
    return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function badField(key: string, message: string, hint?: string): VDIError {
  return new VDIError("BAD_RESPONSE", message, { details: { field: key, ...(hint ? { hint } : {}) } });
}

function requireString(record: Record<string, unknown>, key: string): string {
    const value = record[key];
    if (typeof value !== "string") throw badField(key, `Invalid API field: ${key}`);
    return value;
}

function requireInteger(record: Record<string, unknown>, key: string): number {
  const value = record[key];
  if (typeof value !== "number" || !Number.isSafeInteger(value) || value < 0) {
    throw badField(key, `Invalid or unsafe API integer field: ${key}`, UINT_HINT);
  }
  return value;
}

function requireDecimals(record: Record<string, unknown>): number {
  const decimals = requireInteger(record, "decimals");
  if (decimals > 255) throw badField("decimals", "Invalid API decimals field");
  return decimals;
}

function parseFeedInfo(item: unknown, index: number): FeedInfo {
  if (!isRecord(item)) throw new VDIError("BAD_RESPONSE", `Invalid feed at index ${index}`);
  const id = requireString(item, "id");
  const group = requireString(item, "group");
  const decimals = requireDecimals(item);
  if (!id) throw new VDIError("BAD_RESPONSE", `Invalid feed at index ${index}`);
  return { id, group, decimals };
}

function requireUintStringOrSafeNumber(record: Record<string, unknown>, key: string): number | string {
  const value = record[key];
  if (typeof value === "string" && /^(0|[1-9]\d*)$/.test(value)) return value;
  if (typeof value === "number" && Number.isSafeInteger(value) && value >= 0) return value;
  throw new VDIError("BAD_RESPONSE", `Invalid or unsafe API integer field: ${key}`, {
    details: { field: key, hint: "Expected a safe integer or an unsigned decimal string." },
  });
}

export function parseFeedList(data: unknown): FeedListResponse {
  if (!isRecord(data) || !Array.isArray(data.feeds)) throw new VDIError("BAD_RESPONSE", "Ivalid feeds response");
  return { feeds: data.feeds.map(parseFeedInfo) };
}

export function parseFeedSnapshot(data: unknown): FeedSnapshot {
    if (!isRecord(data)) throw new VDIError("BAD_RESPONSE", "Invalid feed response");
    return {
        feed: requireString(data, "feed"),
        group: requireString(data, "group"),
        value: requireString(data, "value"),
        decimals: requireDecimals(data),
        round_id: requireUintStringOrSafeNumber(data, "round_id"),
        observed_at: requireUintStringOrSafeNumber(data, "observed_at"),
        issued_at: requireUintStringOrSafeNumber(data, "issued_at"),
        valid_until: requireUintStringOrSafeNumber(data, "valid_until"),
    }
}

export function parseAttestation(data: unknown): AttestationResponse {
  if (!isRecord(data)) throw new VDIError("BAD_RESPONSE", "Invalid attestation response");
  const result: AttestationResponse = {
    feed: requireString(data, "feed"),
    value: requireString(data, "value"),
    decimals: requireDecimals(data),
    round_id: requireUintStringOrSafeNumber(data, "round_id"),
    observed_at: requireUintStringOrSafeNumber(data, "observed_at"),
    issued_at: requireUintStringOrSafeNumber(data, "issued_at"),
    valid_until: requireUintStringOrSafeNumber(data, "valid_until"),
    operator_set_id: requireUintStringOrSafeNumber(data, "operator_set_id"),
    payload_hex: requireString(data, "payload_hex"),
    digest_hex: requireString(data, "digest_hex"),
    s: requireString(data, "s"),
    e: requireString(data, "e"),
  };
  if (!result.feed || !/^(0|[1-9]\d*)$/.test(result.value)) throw new VDIError("BAD_RESPONSE", "Invalid attestation feed or value");
  return result;
}
