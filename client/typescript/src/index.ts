export { VDIClient } from "./client.js";
export { VdiError } from "./errors.js";
export { toVerifyAndConsumeArgs, createVerifyAndConsumeInteraction, VDI_PAYLOAD_LENGTH } from "./aztec/consumer.js";
export type { VDIClientConfig, FeedInfo, FeedListResponse, FeedSnapshot, AttestationResponse, VDIErrorResponse } from "./types.js";
export type { VerifyAndConsumeArgs, VDIConsumerLike, VDIConsumerMethod } from "./aztec/consumer.js";
