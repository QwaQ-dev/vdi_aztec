import {describe,expect,it,vi} from "vitest";
import type {ContractFunctionInteraction} from "@aztec-labs/aztec.js/contracts";
import {createQuorumCapsuleConsumeInteraction,quorumCapsuleFields} from "../src/aztec/capsule.js";
import {operatorSet,vector,VECTOR_FEED_ID} from "./fixtures.js";
describe("quorum consume interaction",()=>{
 it("passes the feed id from the payload and attaches the capsule",()=>{
  const capsule={data:quorumCapsuleFields(vector,operatorSet).map(v=>({toBigInt:()=>v}))};
  const withMock=vi.fn(()=>({}));const method=vi.fn(()=>({with:withMock}) as unknown as ContractFunctionInteraction);
  createQuorumCapsuleConsumeInteraction({methods:{verify_and_consume_from_capsule:method}},capsule as never);
  expect(method).toHaveBeenCalledWith(VECTOR_FEED_ID);expect(withMock).toHaveBeenCalledWith({capsules:[capsule]});
 });
});
