import type { ContractFunctionInteraction } from "@aztec-labs/aztec.js/contracts";

/** Minimal structural interface implemented by the generated VdiQuorumConsumer binding. */
export interface VDIQuorumConsumerLike {
  methods: { verify_and_consume_from_capsule: (feedId: bigint) => ContractFunctionInteraction };
}
