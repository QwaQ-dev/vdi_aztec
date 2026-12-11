export type VdiErrorCode = 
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
    | "BAD_RESPONSE"       // body is not the JSON we expect
    | "ABORTED"
    | "INVALID_ARGUMENT";


export class VdiError extends Error {
    readonly code: VdiErrorCode;
    readonly status?: number;
    readonly details: Record<string, unknown> | undefined;

    constructor (
        code: VdiErrorCode,
        message: string,
        options: {status?: number; details?: Record<string, unknown>; cause?: unknown} = {},
    ) {
        super(message, options)
        this.name = "VdiError";
        this.code = code;
        if (options.status !== undefined) this.status = options.status;
        if (options.details !== undefined) this.details = options.details
    }
}