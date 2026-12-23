export type FeedGroup = "crypto" | "stock" | "etf" | "forex" | (string & {});
export type UintLike = number | string;

export interface VDIClientConfig {
  endpoint: string;
  timeoutMs?: number;
  fetch?: typeof fetch;
}

export interface FeedInfo { id: string; group?: FeedGroup; decimals: number; }
export interface FeedListResponse { feeds: FeedInfo[]; }
export interface FeedSnapshot {
  feed: string; group?: FeedGroup; value: string; decimals: number;
  round_id: UintLike; observed_at: UintLike; issued_at: UintLike; valid_until: UintLike;
}

export interface QuorumSignature {
  signer_id: number;
  s: string;
  e: string;
}

/** REST quorum certificate returned by a VDI operator. Signatures are not trusted until Noir verifies them. */
export interface QuorumAttestationResponse {
  feed: string;
  group?: string;
  value: string;
  decimals: number;
  round_id: UintLike;
  observed_at: UintLike;
  issued_at: UintLike;
  valid_until: UintLike;
  operator_set_id: UintLike;
  payload_hex: string;
  digest_hex: string;
  source_count: number;
  spread_bps: number;
  threshold: number;
  signatures: QuorumSignature[];
  /** Legacy wire fields may be present in API responses; never used by this SDK. */
  s?: string;
  e?: string;
}

export interface QuorumOperator {
  id: number;
  pk_x: string;
  pk_y: string;
  url?: string;
}

/** Trusted out-of-band registry. Do not load this from the same untrusted API as attestations. */
export interface QuorumOperatorSet {
  id: number;
  threshold: 3;
  operators: QuorumOperator[];
}

export interface VDIErrorResponse { error: string; }
