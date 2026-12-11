import { VdiError } from "./errors.js";
import { parseAttestation, parseFeedList, parseFeedSnapshot } from "./validation.js";
import type { AttestationResponse, FeedInfo, FeedSnapshot, VDIClientConfig } from "./types.js";

export class VDIClient {
    private readonly endpoint: string;
    private readonly timeoutMs: number;
    private readonly fetchImpl: typeof fetch;

    constructor(config: VDIClientConfig) {
        if (!config.endpoint?.trim()) throw new VdiError("INVALID_ARGUMENT", "VDI endpoint is required");
        let url: URL;
        try { url = new URL(config.endpoint); } catch (cause) {
            throw new VdiError("INVALID_ARGUMENT", "VDI endpoint must be an absolute URL", {cause});
        } 
        if (url.protocol !== "http:" && url.protocol !== "https:") {
            throw new VdiError("INVALID_ARGUMENT", "VDI endpoint must use HTTP or HTTPS");
        }
        this.endpoint = config.endpoint.replace(/\/+$/, "");
        this.timeoutMs = config.timeoutMs ?? 10_000;
        if (!Number.isSafeInteger(this.timeoutMs) || this.timeoutMs <= 0) {
            throw new VdiError("INVALID_ARGUMENT", "timeoutMs must be a positive safe integer");
        }
        this.fetchImpl = config.fetch ?? globalThis.fetch;
        if (typeof this.fetchImpl !== "function") throw new VdiError("INVALID_ARGUMENT", "A fetch API implementation is required");
    }

    async getFeeds(signal?: AbortSignal): Promise<FeedInfo[]> {
        const data = await this.request("/v1/feeds", signal)
        return parseFeedList(data).feeds;
    }

    async getFeed(feedId: string, signal?: AbortSignal): Promise<FeedSnapshot> {
        this.validateFeedId(feedId);
        return parseFeedSnapshot(await this.request(`/v1/attestations/${encodeURIComponent(feedId)}`, signal));
    }

    async getLatest(feedId: string, signal?: AbortSignal): Promise<AttestationResponse> {
        this.validateFeedId(feedId);
        return parseAttestation(await this.request(`/v1/attestations/${encodeURIComponent(feedId)}/latest`, signal));
    }

    async getAttestation(feedId: string, roundId: bigint | number | string, signal?: AbortSignal): Promise<AttestationResponse> {
        this.validateFeedId(feedId);
        const round = String(roundId);
        if (!/^(0|[1-9]\d*)$/.test(round) || BigInt(round) > 0xffff_ffff_ffff_ffffn) {
            throw new VdiError("INVALID_ARGUMENT", "roundId must be an unsigned 64-bit integer");
        }
        return parseAttestation(await this.request(`/v1/attestations/${encodeURIComponent(feedId)}/${round}`, signal));
    }

    private validateFeedId(feedId: string): void {
        if (typeof feedId !== "string" || !feedId.trim() || feedId.includes("/")) {
            throw new VdiError("INVALID_ARGUMENT", "feedId must be a non-empty API feed identifier asuch as BTC-USD");
        }
    }

    private async request(path: string, externalSignal?: AbortSignal): Promise<unknown> {
        const controller = new AbortController();
        const timeout = setTimeout(() => controller.abort(new Error("VDI request timed out")), this.timeoutMs);
        const onAbort = () => controller.abort(externalSignal?.reason);
        if (externalSignal?.aborted) onAbort();
        else externalSignal?.addEventListener("abort", onAbort, { once: true });
    
        try {
            const response = await this.fetchImpl(`${this.endpoint}${path}`, {
                method: "GET", headers: { Accept: "application/json" }, signal: controller.signal,
            });
            const body: unknown = await response.json().catch((cause: unknown) => {
                throw new VdiError("BAD_RESPONSE", "VDI API returned invalid JSON", { cause });
            })
            if (!response.ok) {
                const message = typeof body === "object" && body !== null && "error" in body && typeof body.error === "string"
                ? body.error : `VDI API returned HTPP ${response.status}`;
                throw new VdiError(response.status === 404 ? "NOT_FOUND" : "HTTP", message, { status: response.status });
            }
            return body;
        } catch (error) {
            if (error instanceof VdiError) throw error;
            if (externalSignal?.aborted) throw new VdiError("ABORTED", "VDI request was aborted", { cause: error });
            if (controller.signal.aborted) throw new VdiError("TIMEOUT", "VDI request timed out", { cause: error });
            throw new VdiError("NETWORK", "Failed to reach VDI API", { cause: error });
        } finally {
            clearTimeout(timeout);
            externalSignal?.removeEventListener("abort", onAbort);
        }
    }
}