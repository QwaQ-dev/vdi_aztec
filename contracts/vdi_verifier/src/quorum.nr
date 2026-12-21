use crate::encoding::{
    Attestation, attestation_digest, decode_attestation, validate_domain, validate_fields,
};
use poseidon::poseidon2::Poseidon2;
use schnorr::assert_valid_signature;
use std::embedded_curve_ops::{EmbeddedCurvePoint, EmbeddedCurveScalar};

/// Operator set size and signature threshold are circuit constants (3 of 5).
/// Changing them means a new verifier version (new circuit), not a new config value.
pub global N_OPERATORS: u32 = 5;
pub global THRESHOLD: u32 = 3;

/// One operator's Schnorr signature over the attestation digest.
/// `index` is the operator's position in the operator set.
pub struct OperatorSignature {
    pub index: u32,
    pub s: EmbeddedCurveScalar,
    pub e: EmbeddedCurveScalar,
}

/// Commitment to an operator set: Poseidon2(operator_set_id, pk0.x, pk0.y, ..., pk4.x, pk4.y).
/// The consumer stores only this one Field (PublicImmutable); the keys travel with the attestation
/// and are checked against it. Operator keys in a set must be pairwise distinct (checked off-chain at
/// set creation, see README).
pub fn operator_set_commitment(
    operator_set_id: u32,
    operators: [EmbeddedCurvePoint; N_OPERATORS],
) -> Field {
    let mut inputs: [Field; 11] = [0; 11];
    inputs[0] = operator_set_id as Field;
    for i in 0..N_OPERATORS {
        inputs[1 + 2 * i] = operators[i].x;
        inputs[2 + 2 * i] = operators[i].y;
    }
    Poseidon2::hash(inputs, 11)
}

/// Verifies a 3-of-5 quorum attestation.
///
/// 1. the supplied operator keys match the stored commitment (membership);
/// 2. signer indices are strictly increasing and < N_OPERATORS (uniqueness, no extra comparisons of keys);
/// 3. each of the THRESHOLD signatures is valid for the SAME payload digest (computed once);
/// 4. domain / field rules / feed_id / decimals / operator_set_id of the payload.
///
/// Freshness and replay protection stay in the calling contract, as for the single-signer verifier.
pub fn verify_quorum_attestation(
    payload: [u8; 107],
    operators: [EmbeddedCurvePoint; N_OPERATORS],
    signatures: [OperatorSignature; THRESHOLD],
    expected_set_commitment: Field,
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

    // Membership: keys must be exactly the committed set (id is bound into the commitment).
    assert(operator_set_commitment(expected_operator_set_id, operators) == expected_set_commitment);

    // Uniqueness: strictly increasing indices, all inside the set.
    assert(signatures[THRESHOLD - 1].index < N_OPERATORS);
    for i in 1..THRESHOLD {
        assert(signatures[i - 1].index < signatures[i].index, "signers not unique/sorted");
    }

    // Signatures over one digest.
    let message = attestation_digest(payload);
    for i in 0..THRESHOLD {
        let sig = signatures[i];
        assert_valid_signature(operators[sig.index], (sig.s, sig.e), message);
    }

    a
}

// ---------------------------------------------------------------------------
// Tests. Only one real Go-signed vector exists so far (eth_usd_basic, test key), so:
//  - the happy path reuses that key in all 5 slots (plumbing check only; a real set has distinct keys);
//  - negative tests cover membership, ordering and range.
// TODO: add a vector with 3 distinct Go-signed signatures (genquorum) for a real happy path.
// ---------------------------------------------------------------------------

fn test_payload() -> [u8; 107] {
    [
        86, 68, 73, 45, 65, 84, 84, 69, 83, 84, 45, 86, 49, 0, 0, 0, 1, 0, 211, 171, 110, 5, 196,
        114, 28, 162, 87, 220, 12, 123, 242, 17, 37, 74, 133, 173, 38, 165, 134, 86, 31, 201, 208,
        241, 105, 92, 232, 248, 176, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 74, 129, 124, 128, 0, 8, 0, 0,
        0, 0, 107, 22, 141, 0, 0, 0, 0, 0, 107, 22, 141, 3, 0, 0, 0, 0, 107, 22, 141, 60, 0, 0, 0,
        0, 0, 0, 39, 58, 3, 0, 0, 0, 12, 0, 0, 0, 1,
    ]
}

fn test_key() -> EmbeddedCurvePoint {
    EmbeddedCurvePoint::new(
        0x1634bc3810b6fd67be0dfdad46e401c13aa8c14aec945502b4865bd82aafa7c2,
        0x2373408df2afed7a50250efbd0eb7e31e5f2bdd945246f318390c1d8e634600f,
    )
}

fn test_sig(index: u32) -> OperatorSignature {
    OperatorSignature {
        index,
        s: EmbeddedCurveScalar::new(
            0xba6e40aa02c8d555ad70d3787b419775,
            0x30550c91373c12af35b1c25f9b9a3b28,
        ),
        e: EmbeddedCurveScalar::new(
            0x4e83f76328242c24ef9188156571e5ea,
            0x0b414fafb50cfea5d6f79dfc0f7edb6b,
        ),
    }
}

global FEED: Field = 0xd3ab6e05c4721ca257dc0c7bf211254a85ad26a586561fc9d0f1695ce8f8b0;

fn test_set() -> [EmbeddedCurvePoint; N_OPERATORS] {
    [test_key(); N_OPERATORS]
}

fn run(sigs: [OperatorSignature; THRESHOLD], commitment: Field) -> Attestation {
    verify_quorum_attestation(test_payload(), test_set(), sigs, commitment, FEED, 8, 1)
}

#[test]
fn test_quorum_plumbing_ok() {
    let c = operator_set_commitment(1, test_set());
    let a = run([test_sig(0), test_sig(2), test_sig(4)], c);
    assert(a.round_id == 10042);
}

#[test(should_fail_with = "signers not unique/sorted")]
fn test_duplicate_signer_rejected() {
    let c = operator_set_commitment(1, test_set());
    let _ = run([test_sig(1), test_sig(1), test_sig(3)], c);
}

#[test(should_fail_with = "signers not unique/sorted")]
fn test_unsorted_signers_rejected() {
    let c = operator_set_commitment(1, test_set());
    let _ = run([test_sig(2), test_sig(1), test_sig(3)], c);
}

#[test(should_fail)]
fn test_index_out_of_range_rejected() {
    let c = operator_set_commitment(1, test_set());
    let _ = run([test_sig(2), test_sig(3), test_sig(5)], c);
}

#[test(should_fail)]
fn test_wrong_set_commitment_rejected() {
    let c = operator_set_commitment(2, test_set());
    let _ = run([test_sig(0), test_sig(1), test_sig(2)], c);
}

#[test(should_fail)]
fn test_foreign_key_in_set_rejected() {
    let mut set = test_set();
    set[0] = EmbeddedCurvePoint::new(1, 2); // not the committed key
    let c = operator_set_commitment(1, test_set());
    let _ = verify_quorum_attestation(
        test_payload(), set, [test_sig(0), test_sig(1), test_sig(2)], c, FEED, 8, 1,
    );
}
