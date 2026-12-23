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

/// Rebuilds the five Grumpkin operator keys from the canonical capsule coordinates.
pub fn operators_from_coordinates(
    xs: [Field; N_OPERATORS],
    ys: [Field; N_OPERATORS],
) -> [EmbeddedCurvePoint; N_OPERATORS] {
    [
        EmbeddedCurvePoint::new(xs[0], ys[0]),
        EmbeddedCurvePoint::new(xs[1], ys[1]),
        EmbeddedCurvePoint::new(xs[2], ys[2]),
        EmbeddedCurvePoint::new(xs[3], ys[3]),
        EmbeddedCurvePoint::new(xs[4], ys[4]),
    ]
}

/// Rebuilds the three Schnorr signatures from their 128-bit scalar limbs.
pub fn signatures_from_limbs(
    indices: [u32; THRESHOLD],
    s_lo: [Field; THRESHOLD],
    s_hi: [Field; THRESHOLD],
    e_lo: [Field; THRESHOLD],
    e_hi: [Field; THRESHOLD],
) -> [OperatorSignature; THRESHOLD] {
    [
        OperatorSignature { index: indices[0], s: EmbeddedCurveScalar::new(s_lo[0], s_hi[0]), e: EmbeddedCurveScalar::new(e_lo[0], e_hi[0]) },
        OperatorSignature { index: indices[1], s: EmbeddedCurveScalar::new(s_lo[1], s_hi[1]), e: EmbeddedCurveScalar::new(e_lo[1], e_hi[1]) },
        OperatorSignature { index: indices[2], s: EmbeddedCurveScalar::new(s_lo[2], s_hi[2]), e: EmbeddedCurveScalar::new(e_lo[2], e_hi[2]) },
    ]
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

    // A duplicated public key must never occupy two operator slots: otherwise one key holder
    // could satisfy two signer indices. This is enforced here as well as in the Go registry.
    for i in 0..N_OPERATORS {
        for j in 0..N_OPERATORS {
            if i < j {
            assert(
                (operators[i].x == operators[j].x) & (operators[i].y == operators[j].y) == false,
                "duplicate operator key"
            );
            }
        }
    }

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
// Tests use the independent-key, three-signature golden vector in spec/quorum_vector.json.
// ---------------------------------------------------------------------------

fn test_payload() -> [u8; 107] {
    [
        86, 68, 73, 45, 65, 84, 84, 69, 83, 84, 45, 86, 49, 0, 0, 0, 1, 0, 211, 171, 110, 5, 196,
        114, 28, 162, 87, 220, 12, 123, 242, 17, 37, 74, 133, 173, 38, 165, 134, 86, 31, 201, 208,
        241, 105, 92, 232, 248, 176, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 74, 129, 124, 128, 0, 8, 0, 0,
        0, 0, 107, 22, 141, 0, 0, 0, 0, 0, 107, 22, 141, 3, 0, 0, 0, 0, 107, 22, 141, 60, 0, 0, 0,
        0, 0, 0, 39, 58, 3, 0, 0, 0, 12, 0, 0, 0, 100,
    ]
}

fn test_set() -> [EmbeddedCurvePoint; N_OPERATORS] {
    [
        EmbeddedCurvePoint::new(0x1701ada478881c05b73251e3e66d88efed35a6223dd9f990c7ae55c59814e1e2, 0x0ab338c85682dfc334fccc8121a18c048c0ec7e56b10fe51e6443f16c69cdc81),
        EmbeddedCurvePoint::new(0x200561b708001381ddc09a20b5a28fea37ef13423ad98fe817aa06b8ef9ac2dd, 0x05eadd061ac5a6580d86d1ff20db561ea37f24915e044b1edf17ec864d8249ce),
        EmbeddedCurvePoint::new(0x2f80cea2537e319fd94bfd328128cb73a55b40d085fdf1252aad52b9cc8cafb6, 0x245d41c36325740f5ff16096e3be99e4c9d483f639b1dbb4805a9efdf8f89807),
        EmbeddedCurvePoint::new(0x0521ba689190244f1ba04821c38ebb7c396e19fa3af1078954f022a0a73196fe, 0x2ee78a4207ead8173452a7e5f6b049d361dcbcf95ae26e3d6fb02e6570097ce4),
        EmbeddedCurvePoint::new(0x03b52c545ecb7c49e43da76c7eea7785500f47483855bf0a43daaac33ed03b07, 0x0ffe134ae39669170d0f79432541c236a41455356ecb3fd7d472220d8674e9ae),
    ]
}

fn test_sigs() -> [OperatorSignature; THRESHOLD] {
    [
        OperatorSignature { index: 0, s: EmbeddedCurveScalar::new(0x00000000000000000000000000000000a08391d11e45b406dcd69b5f47c89fe1, 0x000000000000000000000000000000001a95a6c5cb8181f8a6cd6db9229c3385), e: EmbeddedCurveScalar::new(0x0000000000000000000000000000000071d9156b8b35c3650b28f8a4f6ffaf37, 0x000000000000000000000000000000002da794a2328e318be25561cbf0e77af1) },
        OperatorSignature { index: 2, s: EmbeddedCurveScalar::new(0x000000000000000000000000000000000419311fa0fd034228b1fbed06d496a1, 0x000000000000000000000000000000000af86d23dcfa2666d10af601b17ceb1d), e: EmbeddedCurveScalar::new(0x0000000000000000000000000000000073c1ed31d37bfa6bf44ebe5cfee5f6e3, 0x0000000000000000000000000000000017a84d56560e22c1f2ca0260ba432a00) },
        OperatorSignature { index: 4, s: EmbeddedCurveScalar::new(0x00000000000000000000000000000000aee5fa72967c8d522dd39f75309f150e, 0x000000000000000000000000000000000a5f1cd74c7aacd1dd6a797020802f79), e: EmbeddedCurveScalar::new(0x0000000000000000000000000000000065ec29c94d5330adbd2e353565bf1da0, 0x000000000000000000000000000000002cc3c4f2e4a0ab661f0d252f5cb63dc1) },
    ]
}

global FEED: Field = 0x00d3ab6e05c4721ca257dc0c7bf211254a85ad26a586561fc9d0f1695ce8f8b0;
global SET_COMMITMENT: Field = 0x246b12e4c1b30f22e1ad8eba3adc8d39e72b2f03b7aff684876fc7a95693b34b;

fn run(sigs: [OperatorSignature; THRESHOLD], commitment: Field) -> Attestation {
    verify_quorum_attestation(test_payload(), test_set(), sigs, commitment, FEED, 8, 100)
}

#[test]
fn test_quorum_three_independent_signatures_ok() {
    let c = operator_set_commitment(100, test_set());
    assert(c == SET_COMMITMENT);
    let a = run(test_sigs(), c);
    assert(a.round_id == 10042);
    assert(a.value == 320000000000);
}

#[test(should_fail_with = "signers not unique/sorted")]
fn test_duplicate_signer_rejected() {
    let mut sigs = test_sigs();
    sigs[1].index = 0;
    let _ = run(sigs, SET_COMMITMENT);
}

#[test(should_fail_with = "signers not unique/sorted")]
fn test_unsorted_signers_rejected() {
    let mut sigs = test_sigs();
    sigs[0].index = 4;
    let _ = run(sigs, SET_COMMITMENT);
}

#[test(should_fail)]
fn test_index_out_of_range_rejected() {
    let mut sigs = test_sigs();
    sigs[2].index = 5;
    let _ = run(sigs, SET_COMMITMENT);
}

#[test(should_fail)]
fn test_wrong_set_commitment_rejected() {
    let _ = run(test_sigs(), SET_COMMITMENT + 1);
}

#[test(should_fail)]
fn test_foreign_key_in_set_rejected() {
    let mut set = test_set();
    set[0] = EmbeddedCurvePoint::new(1, 2);
    let _ = verify_quorum_attestation(test_payload(), set, test_sigs(), SET_COMMITMENT, FEED, 8, 100);
}

#[test(should_fail_with = "duplicate operator key")]
fn test_duplicate_operator_key_rejected() {
    let mut set = test_set();
    set[1] = set[0];
    let commitment = operator_set_commitment(100, set);
    let _ = verify_quorum_attestation(test_payload(), set, test_sigs(), commitment, FEED, 8, 100);
}

#[test(should_fail)]
fn test_signature_tampering_rejected() {
    let mut sigs = test_sigs();
    sigs[0].s = EmbeddedCurveScalar::new(1, 1);
    let _ = run(sigs, SET_COMMITMENT);
}
