import {describe,expect,it} from "vitest";
import {VDIError} from "../src/errors.js";
import {checkAttestation,decodePayload,toBigInt} from "../src/payload.js";
import {vector,VECTOR_FEED_ID} from "./fixtures.js";
const NOW=1796640010;
function codeOf(fn:()=>unknown){try{fn();}catch(e){if(e instanceof VDIError)return e.code;throw e;}return undefined;}
describe("quorum payload",()=>{
 it("decodes the canonical 107-byte payload",()=>expect(decodePayload(vector.payload_hex)).toMatchObject({feedId:VECTOR_FEED_ID,value:320000000000n,decimals:8,roundId:10042n,operatorSetId:100,sourceCount:3,spreadBps:12}));
 it("checks payload metadata and freshness",()=>expect(checkAttestation(vector,{now:NOW,maxAgeSeconds:900,expect:{feedId:VECTOR_FEED_ID,decimals:8,operatorSetId:100}}).roundId).toBe(10042n));
 it("rejects expired and too-old attestations",()=>{expect(codeOf(()=>checkAttestation(vector,{now:1796640060}))).toBe("EXPIRED");expect(codeOf(()=>checkAttestation(vector,{now:1796640059,maxAgeSeconds:30}))).toBe("TOO_OLD");});
 it("rejects metadata that differs from payload",()=>expect(codeOf(()=>checkAttestation({...vector,value:"7"},{now:NOW}))).toBe("MISMATCH"));
 it("rejects wrong payload encoding",()=>expect(codeOf(()=>decodePayload("00"))).toBe("INVALID_PAYLOAD"));
});
describe("toBigInt",()=>{it("preserves uint64 precision",()=>{expect(toBigInt("18446744073709551615")).toBe(18446744073709551615n);expect(codeOf(()=>toBigInt("01"))).toBe("INVALID_ARGUMENT");});});
