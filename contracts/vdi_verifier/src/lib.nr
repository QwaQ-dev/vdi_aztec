mod encoding;
mod verify;

pub use encoding::{
    Attestation, attestation_digest, decode_attestation, encode_attestation, pack31,
    validate_domain, validate_fields, verify_domain
};

pub use verify::{
    scalar_from_limbs, try_verify_attestation, verify_attestation, verify_signature_only,
};