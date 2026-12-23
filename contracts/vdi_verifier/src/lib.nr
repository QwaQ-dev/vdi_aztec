mod encoding;
mod verify;
mod quorum;

pub use encoding::{
    Attestation, attestation_digest, decode_attestation, encode_attestation, pack31,
    validate_domain, validate_fields, verify_domain
};

pub use verify::{
    scalar_from_limbs, try_verify_attestation, verify_attestation, verify_signature_only,
};

pub use quorum::{
    N_OPERATORS, OperatorSignature, THRESHOLD, operators_from_coordinates, signatures_from_limbs,
    operator_set_commitment, verify_quorum_attestation,
};
