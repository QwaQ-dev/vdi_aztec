export type FeedGroup = "crypto" | "stock" | "etf" | "forex" | (string & {});


/**
 *  uint64 metadata as it comes over the wire: a JS safe integer of unsigned
 *  decimal string. Use `toBigint` / `decodePayload` for exac arithmetic
 * 
 */
export type UintLike = number | string;

export interface VDIClientConfig {
    endpoint: string;
    // Per-request timeout. Default 10_000
    timeoutMs?: number;
    // Custom fetch (tests, proxies, older runtimes). Defaults to globalThis.fetch
    fetch?: typeof fetch;
}

export interface FeedInfo {
    id: string;
    group: FeedGroup;
    decimals: number;
}

export interface FeedListResponse {
    feeds: FeedInfo[];
}

export interface FeedSnapshot {
    feed: string;
    group: FeedGroup;
    value: string;
    decimals: number;
    round_id: number | string;
    observed_at: number | string;
    issued_at: number | string;
    valid_until: number | string;
}

// Signed attestation exactly as returned by the API (snake_case wire format)
export interface AttestationResponse {
    feed: string;
    value: string;
    decimals: number;
    round_id: UintLike;
    observed_at: UintLike;
    issued_at: UintLike;
    valid_until: UintLike;
    operator_set_id: UintLike;
    // 107-byte attestation-v1 payload, hex
    payload_hex: string;
    // Poseidon2 digest of the payload, hex
    digest_hex: string;
    // Schnorr signature scalar s (32 bytes, hex)
    s: string;
    // Schnorr signature scalar e (32 bytes, hex)
    e: string;
}

export interface VDIErrorResponse {
    error: string;
}