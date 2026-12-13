import { describe, expect, it, vi } from "vitest";
import { VDIClient, toApiFeedId } from "../src/client.js";
import { VDIError } from "../src/errors.js";

const feedList = { feeds: [{ id: "BTC/USD", group: "crypto", decimals: 8 }] };
const snapshot = {
  feed: "BTC/USD", group: "crypto", value: "4686130000000", decimals: 8,
  round_id: "1796991658", observed_at: "1796991605", issued_at: "1796991658", valid_until: "1796992558",
};
const attestation = {
  ...snapshot,
  operator_set_id: 1,
  payload_hex: "00", digest_hex: "0x00", s: "0x00", e: "0x00",
};
const jsonResponse = (value: unknown, status = 200) =>
  new Response(JSON.stringify(value), { status, headers: { "content-type": "application/json" } });


describe("toApiFeedId", () => {
  it.each([
    ["BTC/USD", "BTC-USD"],
    ["BTC-USD", "BTC-USD"],
    [" ETH/USD ", "ETH-USD"],
  ])("normalizes %s", (input, expected) => {
    expect(toApiFeedId(input)).toBe(expected);
  });

  it.each(["", "   "]) ("rejects empty feed id %j", (input) => {
    expect(() => toApiFeedId(input)).toThrowError(VDIError);
  });
});

describe("VDIClient", () => {
  it("validates endpoint and timeout configuration", () => {
    expect(() => new VDIClient({ endpoint: "" })).toThrowError(VDIError);
    expect(() => new VDIClient({ endpoint: "/relative" })).toThrowError(VDIError);
    expect(() => new VDIClient({ endpoint: "ftp://localhost" })).toThrowError(VDIError);
    expect(() => new VDIClient({ endpoint: "http://localhost", timeoutMs: 0 })).toThrowError(VDIError);
  });

  it("loads feeds and strips trailing slashes from endpoint", async () => {
    const fetchMock = vi.fn(async () => jsonResponse(feedList));
    const client = new VDIClient({ endpoint: "http://localhost:1234///", fetch: fetchMock as typeof fetch });
    await expect(client.getFeeds()).resolves.toEqual(feedList.feeds);
    expect(fetchMock).toHaveBeenCalledWith("http://localhost:1234/v1/feeds", expect.objectContaining({ method: "GET" }));
  });

  it("loads a snapshot using the normalized feed path", async () => {
    const fetchMock = vi.fn(async () => jsonResponse(snapshot));
    const client = new VDIClient({ endpoint: "http://localhost:1234", fetch: fetchMock as typeof fetch });
    await expect(client.getFeed("BTC/USD")).resolves.toMatchObject({ feed: "BTC/USD", value: snapshot.value });
    expect(fetchMock).toHaveBeenCalledWith("http://localhost:1234/v1/attestations/BTC-USD", expect.any(Object));
  });

  it("loads latest attestation using either feed alias", async () => {
    const fetchMock = vi.fn(async () => jsonResponse(attestation));
    const client = new VDIClient({ endpoint: "http://localhost:1234", fetch: fetchMock as typeof fetch });
    await expect(client.getLatest("BTC/USD")).resolves.toMatchObject({ feed: "BTC/USD" });
    expect(fetchMock).toHaveBeenCalledWith("http://localhost:1234/v1/attestations/BTC-USD/latest", expect.any(Object));
  });

  it("loads a specific round and rejects invalid uint64 round ids before fetching", async () => {
    const fetchMock = vi.fn(async () => jsonResponse(attestation));
    const client = new VDIClient({ endpoint: "http://localhost:1234", fetch: fetchMock as typeof fetch });
    await expect(client.getAttestation("BTC-USD", "18446744073709551615")).resolves.toMatchObject({ feed: "BTC/USD" });
    expect(fetchMock).toHaveBeenCalledWith("http://localhost:1234/v1/attestations/BTC-USD/18446744073709551615", expect.any(Object));

    for (const invalid of [-1, "-1", "01", "1.5", "18446744073709551616"]) {
      await expect(client.getAttestation("BTC/USD", invalid)).rejects.toMatchObject({ code: "INVALID_ARGUMENT" });
    }
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it("rejects unsafe JSON integers", async () => {
    const unsafe = { ...attestation, round_id: Number.MAX_SAFE_INTEGER + 1 };
    const client = new VDIClient({ endpoint: "http://localhost:1234", fetch: (async () => jsonResponse(unsafe)) as typeof fetch });
    await expect(client.getLatest("BTC-USD")).rejects.toMatchObject({ code: "BAD_RESPONSE" });
  });

  it("rejects malformed successful JSON payloads", async () => {
    const client = new VDIClient({ endpoint: "http://localhost:1234", fetch: (async () => new Response("not-json")) as typeof fetch });
    await expect(client.getFeeds()).rejects.toMatchObject({ code: "BAD_RESPONSE" });
  });

  it("preserves HTTP status and maps 404 to NOT_FOUND", async () => {
    const notFound = new VDIClient({ endpoint: "http://localhost:1234", fetch: (async () => new Response("missing", { status: 404 })) as typeof fetch });
    await expect(notFound.getLatest("BTC/USD")).rejects.toMatchObject({ code: "NOT_FOUND", status: 404 });

    const unavailable = new VDIClient({ endpoint: "http://localhost:1234", fetch: (async () => new Response("upstream", { status: 502 })) as typeof fetch });
    await expect(unavailable.getLatest("BTC/USD")).rejects.toMatchObject({ code: "HTTP", status: 502 });
  });

  it("maps fetch failures to NETWORK", async () => {
    const client = new VDIClient({ endpoint: "http://localhost:1234", fetch: (async () => { throw new Error("offline"); }) as typeof fetch });
    await expect(client.getFeeds()).rejects.toMatchObject({ code: "NETWORK" });
  });

  it("maps caller cancellation to ABORTED", async () => {
    const controller = new AbortController();
    controller.abort();
    const client = new VDIClient({ endpoint: "http://localhost:1234", fetch: (async (_url, init) => {
      return await new Promise<Response>((_resolve, reject) => {
        const signal = init?.signal;
        if (signal?.aborted) return reject(new Error("aborted"));
        signal?.addEventListener("abort", () => reject(new Error("aborted")), { once: true });
      });
    }) as typeof fetch });
    await expect(client.getFeeds(controller.signal)).rejects.toMatchObject({ code: "ABORTED" });
  });

  it("maps request timeout to TIMEOUT", async () => {
    const client = new VDIClient({ endpoint: "http://localhost:1234", timeoutMs: 5, fetch: (async (_url, init) => {
      return await new Promise<Response>((_resolve, reject) => {
        const signal = init?.signal;
        if (signal?.aborted) return reject(new Error("aborted"));
        signal?.addEventListener("abort", () => reject(new Error("aborted")), { once: true });
      });
    }) as typeof fetch });
    await expect(client.getFeeds()).rejects.toMatchObject({ code: "TIMEOUT" });
  });
});
