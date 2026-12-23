import { VDIError } from "./errors.js";
import { bytesToBigInt, bytesToHex, decodeHex } from "./hex.js";
import type { QuorumAttestationResponse, UintLike } from "./types.js";

export const VDI_PAYLOAD_LENGTH = 107;
export const VDI_DOMAIN = "VDI-ATTEST-V1";
export const VDI_PAYLOAD_VERSION = 1;
const OFFSET = { domain:0, version:16, feedId:17, value:49, decimals:65, observedAt:66, issuedAt:74, validUntil:82, roundId:90, sourceCount:98, spreadBps:99, operatorSetId:103 } as const;
export interface DecodedPayload {
  version:number; feedId:bigint; feedIdHex:string; value:bigint; decimals:number;
  observedAt:bigint; issuedAt:bigint; validUntil:bigint; roundId:bigint; sourceCount:number; spreadBps:number; operatorSetId:number;
}
const readUint=(b:Uint8Array,o:number,n:number)=>bytesToBigInt(b.subarray(o,o+n));
export function toBigInt(value:UintLike, field="value"):bigint {
  if(typeof value==="number"){if(!Number.isSafeInteger(value)||value<0)throw new VDIError("INVALID_ARGUMENT",`${field} must be a non-negative safe integer`);return BigInt(value);}
  if(typeof value!=="string"||!/^(0|[1-9]\d*)$/.test(value))throw new VDIError("INVALID_ARGUMENT",`${field} must be an unsigned decimal string`); return BigInt(value);
}
export function decodePayload(payloadHex:string):DecodedPayload {
  const bytes=decodeHex(payloadHex,VDI_PAYLOAD_LENGTH,"payload_hex","INVALID_PAYLOAD");
  const domain=new TextDecoder().decode(bytes.subarray(OFFSET.domain,OFFSET.version)).replace(/\0+$/,"");
  if(domain!==VDI_DOMAIN)throw new VDIError("INVALID_PAYLOAD",`Unexpected payload domain "${domain}"`);
  const version=bytes[OFFSET.version]!; if(version!==VDI_PAYLOAD_VERSION)throw new VDIError("INVALID_PAYLOAD",`Unsupported payload version ${version}`);
  const feedBytes=bytes.subarray(OFFSET.feedId,OFFSET.value);
  return {version,feedId:bytesToBigInt(feedBytes),feedIdHex:`0x${bytesToHex(feedBytes)}`,value:readUint(bytes,OFFSET.value,16),decimals:bytes[OFFSET.decimals]!,observedAt:readUint(bytes,OFFSET.observedAt,8),issuedAt:readUint(bytes,OFFSET.issuedAt,8),validUntil:readUint(bytes,OFFSET.validUntil,8),roundId:readUint(bytes,OFFSET.roundId,8),sourceCount:bytes[OFFSET.sourceCount]!,spreadBps:Number(readUint(bytes,OFFSET.spreadBps,4)),operatorSetId:Number(readUint(bytes,OFFSET.operatorSetId,4))};
}
export interface CheckOptions { now?:number|bigint; maxAgeSeconds?:number|bigint; expect?:{feedId?:bigint;decimals?:number;operatorSetId?:number}; }
export function checkAttestation(a:QuorumAttestationResponse, options:CheckOptions={}):DecodedPayload {
  const p=decodePayload(a.payload_hex); const mismatches:string[]=[];
  const same=(name:string,left:bigint,right:bigint)=>{if(left!==right)mismatches.push(name);};
  same("value",toBigInt(a.value),p.value); same("decimals",BigInt(a.decimals),BigInt(p.decimals)); same("round_id",toBigInt(a.round_id),p.roundId);
  same("observed_at",toBigInt(a.observed_at),p.observedAt); same("issued_at",toBigInt(a.issued_at),p.issuedAt); same("valid_until",toBigInt(a.valid_until),p.validUntil);
  same("operator_set_id",toBigInt(a.operator_set_id),BigInt(p.operatorSetId)); same("source_count",BigInt(a.source_count),BigInt(p.sourceCount)); same("spread_bps",BigInt(a.spread_bps),BigInt(p.spreadBps));
  if(mismatches.length)throw new VDIError("MISMATCH",`API JSON disagrees with signed payload: ${mismatches.join(", ")}`,{details:{fields:mismatches}});
  const ex=options.expect; if(ex?.feedId!==undefined&&ex.feedId!==p.feedId)throw new VDIError("MISMATCH","feed_id differs from expected feed");
  if(ex?.decimals!==undefined&&ex.decimals!==p.decimals)throw new VDIError("MISMATCH","decimals differs from expected value");
  if(ex?.operatorSetId!==undefined&&ex.operatorSetId!==p.operatorSetId)throw new VDIError("MISMATCH","operator_set_id differs from expected value");
  const now=BigInt(options.now??Math.floor(Date.now()/1000)); if(now>=p.validUntil)throw new VDIError("EXPIRED","Attestation has expired");
  if(options.maxAgeSeconds!==undefined&&now>p.observedAt+BigInt(options.maxAgeSeconds))throw new VDIError("TOO_OLD","Attestation is older than max age");
  return p;
}
