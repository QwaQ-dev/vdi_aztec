import {describe,it} from "vitest";
import type {VDIQuorumConsumerLike} from "../src/aztec/consumer.js";
import type {VDIQuorumCapsuleConsumerLike} from "../src/aztec/capsule.js";
const contractShape:VDIQuorumCapsuleConsumerLike={} as VDIQuorumConsumerLike;
describe("quorum contract interfaces",()=>{it("share the capsule entrypoint shape",()=>{void contractShape;});});
