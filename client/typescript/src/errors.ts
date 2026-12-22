export type VDIErrorCode = 
    | "INVALID_PAYLOAD"     // wrong length / domain / undecodable bytes
    | "INVALID_ATTESTATION" // a field violdates attestation-v1 rules
    | "INVALID_SIGNATURE"   // s / e out of range or malformed
    | "MISMATCH"            // API JSON disagrees with the signed payload, or with caller
    | "EXPIRED"             // valid_until reached
    | "TOO_OLD"             // observed_at older than max_age
    | "NOT_FOUND"           // 404 from the API
    | "HTTP"                // any other non-2xx
    | "NETWORK"             // fetch failed
    | "TIMEOUT"             // request aborted by timeout
    | "BAD_RESPONSE"        // body is not the JSON we expect
    | "ABORTED"             // aborted request
    | "INVALID_ARGUMENT";   // invalid argument from user

export interface VDIErrorOptions {
    status?: number;
    details?: Record<string, unknown>;
    cause?: unknown;
}

export class VDIError extends Error {
    readonly code: VDIErrorCode;
    readonly status: number | undefined;
    readonly details: Record<string, unknown> | undefined;

    constructor (
        code: VDIErrorCode,
        message: string,
        options: VDIErrorOptions = {},
    ) {
        super(message, options.cause === undefined ? undefined : { cause: options.cause });
        this.name = "VDIError";
        this.code = code;
        this.status = options.status;
        this.details = options.details
    }
}