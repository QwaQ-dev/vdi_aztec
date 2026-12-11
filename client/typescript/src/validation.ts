import { VdiError } from "./errors.js";
import { AttestationResponse, FeedInfo, FeedListResponse, FeedSnapshot } from "./types.js";

function isRecord(value: unknown): value is Record<string, unknown> {
    return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function requireString(record: Record<string, unknown>, key: string): string {
    const value = record[key];
    if (typeof value !== "string") throw new VdiError("BAD_RESPONSE", `Invalid API field: ${key}`, {
        details: { field: key, hint: "The API should return uint64 metadata as decimal strings to preserve precision" },
    });
    return value;
}

function requireInteger(record: Record<string, unknown>, key: string): number {
  const value = record[key];
  if (typeof value !== "number" || !Number.isSafeInteger(value) || value < 0) {
    throw new VdiError("BAD_RESPONSE", `Invalid or unsafe API integer field: ${key}`, {
      details: { field: key, hint: "The API should return uint64 metadata as decimal strings to preserve precision." },
    });
  }
  return value;
}

function requireUintStringOrSafeNumber(record: Record<string, unknown>, key: string): number | string {
  const value = record[key];
  if (typeof value === "string" && /^(0|[1-9]\d*)$/.test(value)) return value;
  if (typeof value === "number" && Number.isSafeInteger(value) && value >= 0) return value;
  throw new VdiError("BAD_RESPONSE", `Invalid or unsafe API integer field: ${key}`, {
    details: { field: key, hint: "Expected a safe integer or an unsigned decimal string." },
  });
}

export function parseFeedList(data: unknown): FeedListResponse {
    if (!isRecord(data) || !Array.isArray(data.feeds)) throw new VdiError("BAD_RESPONSE", "Ivalid feeds response");
    const feeds: FeedInfo[] = data.feeds.map((item, index) => {
        if (!isRecord(item)) throw new VdiError("BAD_RESPONSE", `Invalid feed at index ${index}`);
        const id = requireString(item, "id");
        const group = requireString(item, "group");
        const decimals = requireInteger(item, "decimals");
        if (!id || decimals > 255) throw new VdiError("BAD_RESPONSE", `Invalid feed at index ${index}`);
        return { id, group, decimals };
    })

    return { feeds };
}

export function parseFeedSnapshot(data: unknown): FeedSnapshot {
    if (!isRecord(data)) throw new VdiError("BAD_RESPONSE", "Invalid feed response");
    return {
        feed: requireString(data, "feed"),
        group: requireString(data, "group"),
        value: requireString(data, "value"),
        decimals: requireInteger(data, "decimals"),
        round_id: requireUintStringOrSafeNumber(data, "round_id"),
        observed_at: requireUintStringOrSafeNumber(data, "observed_at"),
        issued_at: requireUintStringOrSafeNumber(data, "issued_at"),
        valid_until: requireUintStringOrSafeNumber(data, "valid_until"),
    }
}

export function parseAttestation(data: unknown): AttestationResponse {
  if (!isRecord(data)) throw new VdiError("BAD_RESPONSE", "Invalid attestation response");
  const result: AttestationResponse = {
    feed: requireString(data, "feed"),
    value: requireString(data, "value"),
    decimals: requireInteger(data, "decimals"),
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
  if (!result.feed || !/^(0|[1-9]\d*)$/.test(result.value)) throw new VdiError("BAD_RESPONSE", "Invalid attestation feed or value");
  return result;
}
