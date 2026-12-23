import {describe,expect,it} from "vitest";
import {quorumCapsuleFields,VDI_QUORUM_CAPSULE_FIELD_COUNT} from "../src/aztec/capsule.js";
import {VDIError} from "../src/errors.js";
import {expectedCapsuleFields,operatorSet,vector} from "./fixtures.js";
describe("quorum capsule",()=>{
 it("matches the normative Go/Noir 132-Field golden vector exactly",()=>{const fields=quorumCapsuleFields(vector,operatorSet);expect(fields).toHaveLength(VDI_QUORUM_CAPSULE_FIELD_COUNT);expect(fields).toEqual(expectedCapsuleFields);});
 it("rejects fewer than three signatures",()=>expect(()=>quorumCapsuleFields({...vector,signatures:vector.signatures.slice(0,2)},operatorSet)).toThrow(VDIError));
 it("rejects a certificate from another set",()=>expect(()=>quorumCapsuleFields({...vector,operator_set_id:2},operatorSet)).toThrow(VDIError));
 it("rejects duplicate signers",()=>expect(()=>quorumCapsuleFields({...vector,signatures:[...vector.signatures,vector.signatures[0]!]},operatorSet)).toThrow(VDIError));
 it("rejects a signer outside the trusted set",()=>expect(()=>quorumCapsuleFields({...vector,signatures:[...vector.signatures,{signer_id:9,s:vector.signatures[0]!.s,e:vector.signatures[0]!.e}]},operatorSet)).toThrow(VDIError));
});
