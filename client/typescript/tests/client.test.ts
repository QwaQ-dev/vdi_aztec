import { describe, expect, it, vi } from "vitest";
import { VDIClient } from "../src/client.js";

const response = { feeds: [{ id: "BTC/USD", group: "crypto", decimals: 8 }] };

describe("VDIClient", () => {
  it("loads feeds", async () => {
    const fetchMock = vi.fn(async () => new Response(JSON.stringify(response), { status: 200 }));
    const client = new VDIClient({ endpoint: "http://localhost:8080/", fetch: fetchMock as typeof fetch });
    await expect(client.getFeeds()).resolves.toEqual(response.feeds);
    expect(fetchMock).toHaveBeenCalledWith("http://localhost:8080/v1/feeds", expect.any(Object));
  });

  it("uses API feed aliases and loads latest attestations", async () => {
    const attestation = {
      feed: "BTC/USD", value: "4686130000000", decimals: 8, round_id: 1796991658,
      observed_at: 1796991605, issued_at: 1796991658, valid_until: 1796992558, operator_set_id: 1,
      payload_hex: "00", digest_hex: "0x00", s: "0x00", e: "0x00",
    };
    const fetchMock = vi.fn(async () => new Response(JSON.stringify(attestation), { status: 200 }));
    const client = new VDIClient({ endpoint: "http://localhost:8080", fetch: fetchMock as typeof fetch });
    await expect(client.getLatest("BTC-USD")).resolves.toMatchObject({ feed: "BTC/USD" });
    expect(fetchMock).toHaveBeenCalledWith("http://localhost:8080/v1/attestations/BTC-USD/latest", expect.any(Object));
  });

  it("rejects unsafe JSON numbers rather than silently losing uint64 precision", async () => {
    const attestation = {
      feed: "BTC/USD", value: "1", decimals: 8, round_id: Number.MAX_SAFE_INTEGER + 1,
      observed_at: 1, issued_at: 1, valid_until: 2, operator_set_id: 1,
      payload_hex: "00", digest_hex: "0x00", s: "0x00", e: "0x00",
    };
    const fetchMock = vi.fn(async () => new Response(JSON.stringify(attestation), { status: 200 }));
    const client = new VDIClient({ endpoint: "http://localhost:8080", fetch: fetchMock as typeof fetch });
    await expect(client.getLatest("BTC-USD")).rejects.toThrow(/unsafe API integer/);
  });
});
