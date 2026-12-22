import { VDIError } from "./errors.js";
import { parseAttestation, parseFeedList, parseFeedSnapshot } from "./validation.js";
import type { AttestationResponse, FeedInfo, FeedSnapshot, VDIClientConfig } from "./types.js";

const UINT64_MAX = 0xffff_ffff_ffff_ffffn;

/**
 * The API addresses feeds with dashes in the URL ("BTC-USD") while responses
 * report them with a slash ("BTC/USD"). Accept both forms from callers
 */
export function toApiFeedId(feedId: string): string {
    if (typeof feedId !== "string" || !feedId.trim()) {
        throw new VDIError("INVALID_ARGUMENT", "feedId must be a non-empty feed identifier such as BTC/USD or BTC-USD");
    }
    return feedId.trim().replaceAll("/", "-");
}

export class VDIClient {
    private readonly endpoint: string;
    private readonly timeoutMs: number;
    private readonly fetchImpl: typeof fetch;

    constructor(config: VDIClientConfig) {
        if (!config.endpoint?.trim()) throw new VDIError("INVALID_ARGUMENT", "VDI endpoint is required");
        let url: URL;
        try { 
            url = new URL(config.endpoint); 
        } catch (cause) {
            throw new VDIError("INVALID_ARGUMENT", "VDI endpoint must be an absolute URL", {cause});
        } 
        if (url.protocol !== "http:" && url.protocol !== "https:") {
            throw new VDIError("INVALID_ARGUMENT", "VDI endpoint must use HTTP or HTTPS");
        }
        this.endpoint = config.endpoint.replace(/\/+$/, "");

        this.timeoutMs = config.timeoutMs ?? 10_000;
        if (!Number.isSafeInteger(this.timeoutMs) || this.timeoutMs <= 0) {
            throw new VDIError("INVALID_ARGUMENT", "timeoutMs must be a positive safe integer");
        }

        // Bind: a detached `fetch` throws "Illega; invocation" in browsers
        const fetchImpl = config.fetch ?? (typeof globalThis.fetch === "function" ? globalThis.fetch.bind(globalThis) : undefined);
        if (typeof fetchImpl !== "function") throw new VDIError("INVALID_ARGUMENT", "A fetch API implementation is required");
        this.fetchImpl = fetchImpl;
    }

    /** Lists all feeds served by the API */
    async getFeeds(signal?: AbortSignal): Promise<FeedInfo[]> {
        return parseFeedList(await this.request("/v1/feeds", signal)).feeds;
    }

    /** Latest unsigned snapshot of a feed */
    async getFeed(feedId: string, signal?: AbortSignal): Promise<FeedSnapshot> {
        const id = toApiFeedId(feedId);
        return parseFeedSnapshot(await this.request(`/v1/attestations/${encodeURIComponent(id)}`, signal));
    }

    /** Latest signed attestation of a feed */
    async getLatest(feedId: string, signal?: AbortSignal): Promise<AttestationResponse> {
        const id = toApiFeedId(feedId);
        return parseAttestation(await this.request(`/v1/attestations/${encodeURIComponent(id)}/latest`, signal));
    }

    /** Signed attestation of a specific round */
    async getAttestation(feedId: string, roundId: bigint | number | string, signal?: AbortSignal): Promise<AttestationResponse> {
        const id = toApiFeedId(feedId);
        const round = String(roundId);
        if (!/^(0|[1-9]\d*)$/.test(round) || BigInt(round) > UINT64_MAX) {
            throw new VDIError("INVALID_ARGUMENT", "roundId must be an unsigned 64-bit integer");
        }
        return parseAttestation(await this.request(`/v1/attestations/${encodeURIComponent(id)}/${round}`, signal));
    }

    private async request(path: string, externalSignal?: AbortSignal): Promise<unknown> {
        const controller = new AbortController();
        const timeout = setTimeout(() => controller.abort(new Error("VDI request timed out")), this.timeoutMs);
        const onAbort = () => controller.abort(externalSignal?.reason);
        if (externalSignal?.aborted) onAbort();
        else externalSignal?.addEventListener("abort", onAbort, { once: true });
    
        try {
            const response = await this.fetchImpl(`${this.endpoint}${path}`, {
                method: "GET", 
                headers: { Accept: "application/json" }, 
                signal: controller.signal,
            });

            // Parse leniently first: a proxy's HTML 502 must surface as HTTP 502, not as "invalid JSON"
            const text = await response.text();
            let body: unknown;
            try {
                body = JSON.parse(text);
            } catch {
                body = undefined;
            }
            if (!response.ok) {
                const message = 
                    typeof body === "object" && body !== null && "error" in body && typeof body.error === "string"
                        ? body.error : `VDI API returned HTTP ${response.status}`;
                throw new VDIError(response.status === 404 ? "NOT_FOUND" : "HTTP", message, { status: response.status });
            }
            return body;
        } catch (error) {
            if (error instanceof VDIError) throw error;
            if (externalSignal?.aborted) throw new VDIError("ABORTED", "VDI request was aborted", { cause: error });
            if (controller.signal.aborted) throw new VDIError("TIMEOUT", "VDI request timed out", { cause: error });
            throw new VDIError("NETWORK", "Failed to reach VDI API", { cause: error });
        } finally {
            clearTimeout(timeout);
            externalSignal?.removeEventListener("abort", onAbort);
        }
    }
}