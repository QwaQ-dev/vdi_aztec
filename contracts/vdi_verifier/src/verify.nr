use crate::encoding::{Attestation, attestation_digest, decode_attestation, validate_domain, validate_fields, verify_domain};
use schnorr::{assert_valid_signature, verify_signature};
use std::embedded_curve_ops::{EmbeddedCurvePoint, EmbeddedCurveScalar};


/// Build EmbeddedCurveScalar from the two 128-bit limbs (as produced by Go / vectors.json).
pub fn scalar_from_limbs(lo: Field, hi: Field) -> EmbeddedCurveScalar {
    EmbeddedCurveScalar::new(lo, hi)
}

/// Core cryptographic check: Poseidon2 digest of the payload must verify under the given Schnorr signature.
/// Does **not** check application-level policy (feed_id, decimals, timestamps, etc.).
pub fn verify_signature_only(payload: [u8; 107], public_key: EmbeddedCurvePoint, s: EmbeddedCurveScalar, e: EmbeddedCurveScalar) {
    let message = attestation_digest(payload);
    assert_valid_signature(public_key, (s, e), message);
}

/// Full structural + cryptographic verification of an attestation payload.
///
/// Checks performed:
/// 1. Domain tag == "VDI-ATTEST-V1\0\0\0"
/// 2. Structural field rules (version, value > 0, source_count, timestamps)
/// 3. feed_id / decimals / operator_set_id match the values expected by the consuming contract
/// 4. Schnorr signature is valid under the supplied trusted public key
///
/// Freshness (valid_until / max_age) and replay protection (round_id) are left to the
/// calling contract, because they depend on on-chain state / current timestamp.

pub fn verify_attestation(
    payload: [u8; 107],
    public_key: EmbeddedCurvePoint,
    s: EmbeddedCurveScalar,
    e: EmbeddedCurveScalar,
    expected_feed_id: Field,
    expected_decimals: u8,
    expected_operator_set_id: u32,
) -> Attestation {
    validate_domain(payload);

    let a = decode_attestation(payload);
    validate_fields(a);

    assert(a.feed_id == expected_feed_id);
    assert(a.decimals == expected_decimals);
    assert(a.operator_set_id == expected_operator_set_id);

    verify_signature_only(payload, public_key, s, e);

    a
}

/// Boolean version of the full check (useful when the caller wants a result instead of an assert).
pub fn try_verify_attestation(
    payload: [u8; 107],
    public_key: EmbeddedCurvePoint,
    s: EmbeddedCurveScalar,
    e: EmbeddedCurveScalar,
    expected_feed_id: Field,
    expected_decimals: u8,
    expected_operator_set_id: u32,
) -> bool {
    let message = attestation_digest(payload);

    let signature_valid = verify_signature(public_key, (s, e), message);
    let domain_valid = verify_domain(payload);

    let a = decode_attestation(payload);

    signature_valid
        & domain_valid
        & (a.version == 1)
        & (a.value != 0)
        & (a.source_count >= 1)
        & (a.issued_at >= a.observed_at)
        & (a.valid_until > a.issued_at)
        & (a.feed_id == expected_feed_id)
        & (a.decimals == expected_decimals)
        & (a.operator_set_id == expected_operator_set_id)
}
// ---------------------------------------------------------------------------
// Tests against the shared vectors.json (eth_usd_basic)
// ---------------------------------------------------------------------------

#[test]
fn test_go_signature_accepted() {
    // test_key from vectors.json
    let pk = EmbeddedCurvePoint::new(
        0x1634bc3810b6fd67be0dfdad46e401c13aa8c14aec945502b4865bd82aafa7c2,
        0x2373408df2afed7a50250efbd0eb7e31e5f2bdd945246f318390c1d8e634600f,
    );

    // eth_usd_basic signature limbs (from bench3/schnorr_go_signed)
    let s = EmbeddedCurveScalar::new(
        0xba6e40aa02c8d555ad70d3787b419775, // lo
        0x30550c91373c12af35b1c25f9b9a3b28, // hi
    );
    let e = EmbeddedCurveScalar::new(
        0x4e83f76328242c24ef9188156571e5ea, // lo
        0x0b414fafb50cfea5d6f79dfc0f7edb6b, // hi
    );

    let message: Field = 0x05b1abd35274e8c53cbd93b3ebfccbd94a8b26e427ce9ec817dbabf60f1e4b9b;

    assert_valid_signature(pk, (s, e), message);
}

#[test]
fn test_modified_message_rejected() {
    // Same signature, but we flip one byte of the payload → digest changes → must fail
    let mut payload: [u8; 107] = [
        86, 68, 73, 45, 65, 84, 84, 69, 83, 84, 45, 86, 49, 0, 0, 0, 1, 0, 211, 171, 110, 5, 196,
        114, 28, 162, 87, 220, 12, 123, 242, 17, 37, 74, 133, 173, 38, 165, 134, 86, 31, 201, 208,
        241, 105, 92, 232, 248, 176, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 74, 129, 124, 128, 0, 8, 0, 0,
        0, 0, 107, 22, 141, 0, 0, 0, 0, 0, 107, 22, 141, 3, 0, 0, 0, 0, 107, 22, 141, 60, 0, 0, 0,
        0, 0, 0, 39, 58, 3, 0, 0, 0, 12, 0, 0, 0, 1,
    ];
    // Flip a byte inside the value field
    payload[60] = payload[60] ^ 1;

    let pk = EmbeddedCurvePoint::new(
        0x1634bc3810b6fd67be0dfdad46e401c13aa8c14aec945502b4865bd82aafa7c2,
        0x2373408df2afed7a50250efbd0eb7e31e5f2bdd945246f318390c1d8e634600f,
    );

    let s = EmbeddedCurveScalar::new(
        0xba6e40aa02c8d555ad70d3787b419775,
        0x30550c91373c12af35b1c25f9b9a3b28,
    );
    let e = EmbeddedCurveScalar::new(
        0x4e83f76328242c24ef9188156571e5ea,
        0x0b414fafb50cfea5d6f79dfc0f7edb6b,
    );

    let message = attestation_digest(payload);
    let ok = verify_signature(pk, (s, e), message);
    assert(!ok);
}