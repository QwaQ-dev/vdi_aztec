import {describe,expect,it,vi} from "vitest";
import {VDIClient,toApiFeedId} from "../src/client.js";
import {vector} from "./fixtures.js";
const json=(x:unknown,status=200)=>new Response(JSON.stringify(x),{status});
describe("VDIClient quorum API",()=>{
 it("normalizes feed IDs",()=>{expect(toApiFeedId(" BTC/USD ")).toBe("BTC-USD");expect(()=>toApiFeedId(" ")).toThrow();});
 it("fetches latest quorum certificate",async()=>{const fetchMock=vi.fn(async()=>json(vector));const client=new VDIClient({endpoint:"http://localhost:8081///",fetch:fetchMock as typeof fetch});await expect(client.getLatest("ETH/USD")).resolves.toMatchObject({threshold:3,signatures:[{signer_id:1},{signer_id:3},{signer_id:5}]});expect(fetchMock).toHaveBeenCalledWith("http://localhost:8081/v1/attestations/ETH-USD/latest",expect.any(Object));});
 it("fetches an exact round",async()=>{const fetchMock=vi.fn(async()=>json(vector));const client=new VDIClient({endpoint:"http://localhost:8081",fetch:fetchMock as typeof fetch});await client.getAttestation("ETH/USD",10042);expect(fetchMock).toHaveBeenCalledWith("http://localhost:8081/v1/attestations/ETH-USD/10042",expect.any(Object));});
 it("rejects a response without quorum signatures",async()=>{const client=new VDIClient({endpoint:"http://localhost:8081",fetch:(async()=>json({...vector,signatures:[]})) as typeof fetch});await expect(client.getLatest("ETH/USD")).rejects.toMatchObject({code:"BAD_RESPONSE"});});
 it("rejects malformed JSON and preserves HTTP errors",async()=>{const malformed=new VDIClient({endpoint:"http://localhost:8081",fetch:(async()=>new Response("not-json")) as typeof fetch});await expect(malformed.getFeeds()).rejects.toMatchObject({code:"BAD_RESPONSE"});const missing=new VDIClient({endpoint:"http://localhost:8081",fetch:(async()=>new Response("missing",{status:404})) as typeof fetch});await expect(missing.getLatest("ETH/USD")).rejects.toMatchObject({code:"NOT_FOUND",status:404});});
 it("reads a feed snapshot from /v1/feeds",async()=>{const fetchMock=vi.fn(async()=>json({...vector}));const client=new VDIClient({endpoint:"http://localhost:8081",fetch:fetchMock as typeof fetch});await client.getFeed("ETH/USD");expect(fetchMock).toHaveBeenCalledWith("http://localhost:8081/v1/feeds/ETH-USD",expect.any(Object));});
});
