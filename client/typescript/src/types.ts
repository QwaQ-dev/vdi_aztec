export type FeedGroup = "crypto" | "stock" | "etf" | "forex" | (string & {});

export interface VDIClientConfig {
    endpoint: string;
    timeoutMs?: number;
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

export interface AttestationResponse {
    feed: string;
    value: string;
    decimals: number;
    round_id: number | string;
    observed_at: number | string;
    issued_at: number | string;
    valid_until: number | string;
    operator_set_id: number | string;
    payload_hex: string;
    digest_hex: string;
    s: string;
    e: string;
}

export interface VDIErrorResponse {
    error: string;
}