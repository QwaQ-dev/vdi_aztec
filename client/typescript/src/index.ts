export { VDIClient, toApiFeedId } from "./client.js";
export { VDIError } from "./errors.js";
export { checkAttestation, decodePayload, toBigInt, VDI_DOMAIN, VDI_PAYLOAD_LENGTH, VDI_PAYLOAD_VERSION } from "./payload.js";
export { toVerifyAndConsumeArgs, createVerifyAndConsumeInteraction } from "./aztec/consumer.js";

export type { VDIErrorCode, VDIErrorOptions } from "./errors.js";
export type { CheckOptions, DecodedPayload } from "./payload.js";
export type {
  VDIClientConfig,
  FeedGroup,
  FeedInfo,
  FeedListResponse,
  FeedSnapshot,
  AttestationResponse,
  UintLike,
  VDIErrorResponse,
} from "./types.js";
export type { VerifyAndConsumeArgs, VDIConsumerLike, VDIConsumerMethod } from "./aztec/consumer.js";
export {
  VDI_ATTESTATION_CAPSULE_SLOT,
  VDI_CAPSULE_FIELD_COUNT,
  attestationCapsuleFields,
  createCapsuleConsumeInteraction,
} from "./aztec/capsule.js";
export type { VDICapsuleConsumerLike } from "./aztec/capsule.js";