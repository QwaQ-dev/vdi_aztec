use poseidon::poseidon2::Poseidon2;
use crate::quorum::{operator_set_commitment, N_OPERATORS, THRESHOLD};
use crate::commitments_v2::{value_hash_v2, source_commitment_v2, V2_MAX_COMMITMENT_BYTES};
use std::embedded_curve_ops::{EmbeddedCurvePoint, EmbeddedCurveScalar, multi_scalar_mul};

pub global V2_HEADER_LEN: u32 = 217;
pub global V2_SUITE_GRUMPKIN_SCHNORR: u8 = 1;
pub global V2_SCHNORR_DST: Field = 0x0278e203ce618f82aa5b9060531809282eff547e0ff7c45d6cd8725a452a2c40;
pub global V2_TWO_POW_128: Field = 0x100000000000000000000000000000000;

/// Parse a big-endian integer from a fixed-width byte range.
fn read_be(bytes: [u8; V2_HEADER_LEN], start: u32, len: u32) -> Field {
    let mut acc: Field = 0;
    for i in 0..len {
        acc = acc * 256 + (bytes[start + i] as Field);
    }
    acc
}

/// V2 header digest: split the exact 217-byte header into seven 31-byte
/// big-endian chunks and hash the seven fields with the pinned Poseidon2 API.
pub fn attestation_v2_digest(header: [u8; V2_HEADER_LEN]) -> Field {
    let mut chunks: [Field; 7] = [0; 7];
    for i in 0..7 {
        let mut acc: Field = 0;
        for j in 0..31 {
            acc = acc * 256 + (header[i * 31 + j] as Field);
        }
        chunks[i] = acc;
    }
    Poseidon2::hash(chunks, 7)
}

/// Reproduce the VDI V2 custom Schnorr challenge. This deliberately does not
/// call schnorr::verify_signature because that library pins its own DST.
pub fn verify_v2_signature(
    message: Field,
    public_key: EmbeddedCurvePoint,
    s: EmbeddedCurveScalar,
    e: EmbeddedCurveScalar,
) -> bool {
    let is_on_curve = public_key.y * public_key.y == public_key.x * public_key.x * public_key.x - 17;
    // Field ordering is explicit in Noir 1.0.0. `lt` performs a constrained
    // comparison and keeps the 128-bit limb bound inside the circuit.
    let limbs_valid = s.lo.lt(V2_TWO_POW_128)
        & s.hi.lt(V2_TWO_POW_128)
        & e.lo.lt(V2_TWO_POW_128)
        & e.hi.lt(V2_TWO_POW_128);
    // Grumpkin scalar order; reject non-canonical s rather than relying on
    // embedded-curve scalar multiplication to reduce it modulo the order.
    let scalar_order_hi: Field = 0x30644e72e131a029b85045b68181585d;
    let scalar_order_lo: Field = 0x97816a916871ca8d3c208c16d87cfd47;
    let s_in_range = s.hi.lt(scalar_order_hi)
        | ((s.hi == scalar_order_hi) & s.lo.lt(scalar_order_lo));
    // e is a Poseidon2 output: require its canonical BN254 Fr encoding
    // before combining the limbs in Field arithmetic.
    let fr_hi: Field = 0x30644e72e131a029b85045b68181585d;
    let fr_lo: Field = 0x2833e84879b9709143e1f593f0000001;
    let e_in_range = e.hi.lt(fr_hi) | ((e.hi == fr_hi) & e.lo.lt(fr_lo));
    let nonzero = (s != EmbeddedCurveScalar::new(0, 0))
        & (e != EmbeddedCurveScalar::new(0, 0));

    if !(is_on_curve & limbs_valid & s_in_range & e_in_range & nonzero) {
        false
    } else {
        let r = multi_scalar_mul(
            [EmbeddedCurvePoint::generator(), public_key],
            [s, e],
        );
        if r.is_infinite() {
            false
        } else {
            let challenge = Poseidon2::hash(
                [V2_SCHNORR_DST, r.x, public_key.x, public_key.y, message],
                5,
            );
            let supplied_e = e.lo + e.hi * V2_TWO_POW_128;
            challenge == supplied_e
        }
    }
}

/// Check the fixed V2 domain/version/suite, trusted network/feed/schema/set,
/// timestamp bounds, monotonic round, and both SHA-256 commitments. The value
/// and optional evidence manifest are supplied as private witness bytes and
/// hashed inside the circuit; this proves byte integrity, not source truth.
pub fn validate_v2_header_policy<let N: u32>(
    header: [u8; V2_HEADER_LEN],
    expected_network_id: [u8; 32],
    expected_feed_id: [u8; 32],
    expected_schema_hash: [u8; 32],
    expected_operator_set_id: u32,
    now: u64,
    max_ttl: u64,
    max_age: u64,
    last_accepted_round: u64,
    allow_zero_sources: bool,
    value_bytes: [u8; N],
    value_len: u16,
    source_manifest: [u8; V2_MAX_COMMITMENT_BYTES],
    source_manifest_len: u16,
) -> bool {
    let domain: [u8; 16] = [86, 68, 73, 45, 65, 84, 84, 69, 83, 84, 45, 86, 50, 0, 0, 0];
    let mut domain_ok = true;
    for i in 0..16 {
        domain_ok &= header[i] == domain[i];
    }

    let mut network_ok = true;
    let mut feed_ok = true;
    let mut schema_ok = true;
    for i in 0..32 {
        network_ok &= header[18 + i] == expected_network_id[i];
        feed_ok &= header[50 + i] == expected_feed_id[i];
        schema_ok &= header[82 + i] == expected_schema_hash[i];
    }

    let version_ok = header[16] == 2;
    let suite_ok = header[17] == V2_SUITE_GRUMPKIN_SCHNORR;
    let operator_set_ok = read_be(header, 178, 4) == expected_operator_set_id as Field;

    let observed_at = read_be(header, 146, 8) as u64;
    let issued_at = read_be(header, 154, 8) as u64;
    let valid_until = read_be(header, 162, 8) as u64;
    let round_id = read_be(header, 170, 8) as u64;
    let source_count = read_be(header, 182, 2);

    let time_order_ok = (observed_at <= issued_at) & (issued_at < valid_until);
    let ttl_ok = if (issued_at < valid_until) {
        (max_ttl > 0) & ((valid_until - issued_at) <= max_ttl)
    } else {
        false
    };
    let freshness_ok = if (now >= observed_at) {
        (max_age > 0)
            & (now >= issued_at)
            & (now < valid_until)
            & ((now - observed_at) <= max_age)
    } else {
        false
    };
    let round_ok = round_id > last_accepted_round;
    let sources_ok = allow_zero_sources | (source_count != 0);

    let computed_value_hash = value_hash_v2(expected_schema_hash, value_bytes, value_len);
    let mut value_hash_ok = true;
    let mut source_commitment_ok = true;
    for i in 0..32 {
        value_hash_ok &= header[114 + i] == computed_value_hash[i];
    }
    let computed_source_commitment = source_commitment_v2(source_manifest, source_manifest_len);
    for i in 0..32 {
        source_commitment_ok &= header[185 + i] == computed_source_commitment[i];
    }

    domain_ok
        & version_ok
        & suite_ok
        & network_ok
        & feed_ok
        & schema_ok
        & operator_set_ok
        & time_order_ok
        & ttl_ok
        & freshness_ok
        & round_ok
        & sources_ok
        & value_hash_ok
        & source_commitment_ok
}

/// Verify the V2 header policy and one custom-DST Grumpkin Schnorr signature.
pub fn verify_v2_header_and_signature<let N: u32>(
    header: [u8; V2_HEADER_LEN],
    expected_network_id: [u8; 32],
    expected_feed_id: [u8; 32],
    expected_schema_hash: [u8; 32],
    expected_operator_set_id: u32,
    now: u64,
    max_ttl: u64,
    max_age: u64,
    last_accepted_round: u64,
    allow_zero_sources: bool,
    value_bytes: [u8; N],
    value_len: u16,
    source_manifest: [u8; V2_MAX_COMMITMENT_BYTES],
    source_manifest_len: u16,
    public_key: EmbeddedCurvePoint,
    s: EmbeddedCurveScalar,
    e: EmbeddedCurveScalar,
) -> bool {
    let policy_ok = validate_v2_header_policy(
        header,
        expected_network_id,
        expected_feed_id,
        expected_schema_hash,
        expected_operator_set_id,
        now,
        max_ttl,
        max_age,
        last_accepted_round,
        allow_zero_sources,
        value_bytes,
        value_len,
        source_manifest,
        source_manifest_len,
    );
    policy_ok & verify_v2_signature(attestation_v2_digest(header), public_key, s, e)
}

#[test]
fn test_v2_dst_is_pinned() {
    let src = "vdi_attest_v2_schnorr".as_bytes();
    let mut packed: Field = 0;
    let mut multiplier: Field = 1;
    for i in 0..src.len() {
        packed += (src[i] as Field) * multiplier;
        multiplier *= 256;
    }
    assert(Poseidon2::hash([packed], 1) == V2_SCHNORR_DST);
}

#[test]
fn test_v2_header_digest_vector() {
    let header: [u8; V2_HEADER_LEN] = [
        86, 68, 73, 45, 65, 84, 84, 69, 83, 84, 45, 86, 50, 0, 0, 0,
        2, 1, 35, 113, 253, 22, 8, 8, 165, 226, 198, 245, 91, 52, 250, 158,
        114, 118, 141, 123, 172, 12, 172, 61, 188, 162, 110, 123, 102, 195, 112, 82,
        114, 75, 0, 158, 102, 155, 82, 149, 247, 164, 152, 142, 187, 62, 49, 214,
        6, 207, 63, 13, 97, 75, 37, 35, 51, 174, 206, 21, 238, 94, 22, 164,
        69, 246, 241, 239, 3, 166, 121, 176, 120, 121, 207, 46, 73, 162, 192, 126,
        63, 70, 7, 2, 228, 77, 105, 85, 46, 154, 234, 30, 131, 10, 120, 192,
        23, 33, 58, 187, 94, 59, 101, 73, 123, 15, 66, 47, 211, 203, 133, 111,
        221, 117, 37, 112, 230, 65, 246, 113, 122, 126, 101, 32, 33, 40, 184, 14,
        219, 236, 0, 0, 0, 0, 105, 82, 71, 202, 0, 0, 0, 0, 105, 82,
        71, 212, 0, 0, 0, 0, 105, 82, 73, 0, 0, 0, 0, 0, 0, 0,
        0, 1, 0, 0, 0, 100, 0, 3, 1, 100, 139, 54, 211, 20, 7, 89,
        169, 124, 133, 97, 57, 231, 93, 53, 217, 146, 57, 21, 76, 26, 165, 139,
        192, 232, 48, 162, 107, 195, 137, 9, 218,
    ];
    assert(attestation_v2_digest(header) == 0x28732255f84821fe650aeb10155038f5e5ce9e34f651308b02354454b9a47579);
}

#[test]
fn test_v2_signature_vector() {
    let public_key = EmbeddedCurvePoint::new(
        0x2ef9f7f09867fd6ec6ba3660bb1f0c0b5d77b35d1830fa3e01071e9a23e0f7ed,
        0x1a69be0ff3344594667649380eecf5cbcabdaedd770a5c5fa0ae6d00632f4e8f,
    );
    let s = EmbeddedCurveScalar::new(
        0x00dbf632d83b7b112948c8f0c2d9f019,
        0x077d7f39d97de587a97758243fb25390,
    );
    let e = EmbeddedCurveScalar::new(
        0xd52f4c7664833061319f0c6b7fdbf1ad,
        0x2a0fec748e33037b567385479f119018,
    );
    let message: Field = 0x28732255f84821fe650aeb10155038f5e5ce9e34f651308b02354454b9a47579;
    assert(verify_v2_signature(message, public_key, s, e));
    let noncanonical = EmbeddedCurveScalar::new(
        0x2833e84879b9709143e1f593f0000001,
        0x30644e72e131a029b85045b68181585d,
    );
    assert(!verify_v2_signature(message, public_key, s, noncanonical));
    assert(!verify_v2_signature(message + 1, public_key, s, e));
    assert(!verify_v2_signature(message, public_key, EmbeddedCurveScalar::new(0, 0), e));
}

/// One member of the fixed 3-of-5 V2 certificate. Signatures must be ordered
/// by strictly increasing operator index, matching the canonical certificate.
pub struct V2OperatorSignature {
    pub index: u32,
    pub s: EmbeddedCurveScalar,
    pub e: EmbeddedCurveScalar,
}

/// Verify a V2 3-of-5 certificate against the trusted operator-set commitment.
/// The operator-set threshold and size are circuit constants, matching the
/// current VDI deployment profile; they are not read from the certificate.
pub fn verify_v2_quorum_header<let N: u32>(
    header: [u8; V2_HEADER_LEN],
    operators: [EmbeddedCurvePoint; N_OPERATORS],
    signatures: [V2OperatorSignature; THRESHOLD],
    expected_set_commitment: Field,
    expected_network_id: [u8; 32],
    expected_feed_id: [u8; 32],
    expected_schema_hash: [u8; 32],
    expected_operator_set_id: u32,
    now: u64,
    max_ttl: u64,
    max_age: u64,
    last_accepted_round: u64,
    allow_zero_sources: bool,
    value_bytes: [u8; N],
    value_len: u16,
    source_manifest: [u8; V2_MAX_COMMITMENT_BYTES],
    source_manifest_len: u16,
) -> bool {
    let membership_ok = operator_set_commitment(expected_operator_set_id, operators)
        == expected_set_commitment;

    let mut unique_keys = true;
    for i in 0..N_OPERATORS {
        unique_keys &= (
            operators[i].y * operators[i].y
                == operators[i].x * operators[i].x * operators[i].x - 17
        );
        for j in 0..N_OPERATORS {
            if i < j {
                unique_keys &= !(
                    (operators[i].x == operators[j].x)
                    & (operators[i].y == operators[j].y)
                );
            }
        }
    }

    let mut sorted_indices = signatures[THRESHOLD - 1].index
        < N_OPERATORS;
    for i in 1..THRESHOLD {
        sorted_indices &= signatures[i - 1].index < signatures[i].index;
    }

    // Bounds are checked before key indexing. A failed bound still makes the
    // returned predicate false; the first signer is only indexed in the safe branch.
    if !(membership_ok & unique_keys & sorted_indices) {
        false
    } else {
        let digest = attestation_v2_digest(header);
        let header_policy_ok = validate_v2_header_policy(
            header,
            expected_network_id,
            expected_feed_id,
            expected_schema_hash,
            expected_operator_set_id,
            now,
            max_ttl,
            max_age,
            last_accepted_round,
            allow_zero_sources,
            value_bytes,
            value_len,
            source_manifest,
            source_manifest_len,
        );

        let mut all_signatures_ok = true;
        for i in 0..THRESHOLD {
            let sig = signatures[i];
            all_signatures_ok &= verify_v2_signature(
                digest,
                operators[sig.index],
                sig.s,
                sig.e,
            );
        }
        header_policy_ok & all_signatures_ok
    }
}

fn check_quorum_fixture(last_round: u64, now: u64, duplicate: bool, change_value: bool) -> bool {
    let header: [u8; V2_HEADER_LEN] = [
        86, 68, 73, 45, 65, 84, 84, 69, 83, 84, 45, 86, 50, 0, 0, 0,
        2, 1, 35, 113, 253, 22, 8, 8, 165, 226, 198, 245, 91, 52, 250, 158,
        114, 118, 141, 123, 172, 12, 172, 61, 188, 162, 110, 123, 102, 195, 112, 82,
        114, 75, 0, 158, 102, 155, 82, 149, 247, 164, 152, 142, 187, 62, 49, 214,
        6, 207, 63, 13, 97, 75, 37, 35, 51, 174, 206, 21, 238, 94, 22, 164,
        69, 246, 241, 239, 3, 166, 121, 176, 120, 121, 207, 46, 73, 162, 192, 126,
        63, 70, 7, 2, 228, 77, 105, 85, 46, 154, 234, 30, 131, 10, 120, 192,
        23, 33, 58, 187, 94, 59, 101, 73, 123, 15, 66, 47, 211, 203, 133, 111,
        221, 117, 37, 112, 230, 65, 246, 113, 122, 126, 101, 32, 33, 40, 184, 14,
        219, 236, 0, 0, 0, 0, 105, 82, 71, 202, 0, 0, 0, 0, 105, 82,
        71, 212, 0, 0, 0, 0, 105, 82, 73, 0, 0, 0, 0, 0, 0, 0,
        0, 1, 0, 0, 0, 100, 0, 3, 1, 100, 139, 54, 211, 20, 7, 89,
        169, 124, 133, 97, 57, 231, 93, 53, 217, 146, 57, 21, 76, 26, 165, 139,
        192, 232, 48, 162, 107, 195, 137, 9, 218,
    ];
    let operators: [EmbeddedCurvePoint; N_OPERATORS] = [
        EmbeddedCurvePoint::new(0x1ae1ff6b0609c6402da539167c35ee99b71179956650d85885650d1dcbf75f6b, 0x223cb6f023994c87ea96efa97c03d7dd95f273e1fa80e6f4135ae296d41c7937),
        EmbeddedCurvePoint::new(0x069a997ce767171cf4f337ad30beb6ed4205145282d8c1cdab7464348b2e7740, 0x2f3671f22fdad204e3ebf38f4e98edd035504c87383842b9601010db17ea2168),
        EmbeddedCurvePoint::new(0x0d9e80a6f3f3c9b7328a8760cb3f5eb7c009ddc82f2c9e5fbcfe672c4da67fc1, 0x013791c5ed26b3641abd7e66db4508299c5ca4e3efdbe8fc421cab05a8f506ab),
        EmbeddedCurvePoint::new(0x0f54bb01c1c1e705cb08ff2688bd9213d236afd648f0d7021e66ebfbdb2cbc98, 0x2e61c5f98b976035665f01d9ed2d10145710bc4451dc93fd31e6dd0f4ac7bec7),
        EmbeddedCurvePoint::new(0x167a1503b5018edce3bdf390b15f837a22d27d9667b652e4cb834a1e415c9b03, 0x0ef10c0c197f50c37d4b176496fcaa6faf8bbce846b0a820c40d100689e98d02),
    ];
    let signatures: [V2OperatorSignature; THRESHOLD] = [
        V2OperatorSignature {
            index: 0,
            s: EmbeddedCurveScalar::new(0x615f0a42ada73e0629464760777fd0df, 0x23e697d340f31ec5f655fb0ff2d757ba),
            e: EmbeddedCurveScalar::new(0x56aa54598d7a1e756e2c3fcc7773ba97, 0x1ed9f91f2da71fe3816dcb90bc4e1d5d),
        },
        V2OperatorSignature {
            index: 2,
            s: EmbeddedCurveScalar::new(0x9217fb796e45b9da62edf754461bf97e, 0x0627669b38bea418f23d2067eb6ade9c),
            e: EmbeddedCurveScalar::new(0xf19f9cd275b059698ee138bf2b6daa37, 0x2b6818cd76f89c36f248e1aceee8e29b),
        },
        V2OperatorSignature {
            index: 4,
            s: EmbeddedCurveScalar::new(0x511ee3df690bf0d4eee8140e77e5ebcc, 0x23f018f74fc8ac08650407109d1c4c8c),
            e: EmbeddedCurveScalar::new(0xd30cc6bb1c467c8757cd6dc930782d1b, 0x1efeb481ef7f2edc8b97a8e64e57a5a2),
        },
    ];
    let expected_network_id: [u8; 32] = [
        35, 113, 253, 22, 8, 8, 165, 226, 198, 245, 91, 52, 250, 158, 114, 118,
        141, 123, 172, 12, 172, 61, 188, 162, 110, 123, 102, 195, 112, 82, 114, 75,
    ];
    let expected_feed_id: [u8; 32] = [
        0, 158, 102, 155, 82, 149, 247, 164, 152, 142, 187, 62, 49, 214, 6, 207,
        63, 13, 97, 75, 37, 35, 51, 174, 206, 21, 238, 94, 22, 164, 69, 246,
    ];
    let expected_schema_hash: [u8; 32] = [
        241, 239, 3, 166, 121, 176, 120, 121, 207, 46, 73, 162, 192, 126, 63, 70,
        7, 2, 228, 77, 105, 85, 46, 154, 234, 30, 131, 10, 120, 192, 23, 33,
    ];
    let value_bytes: [u8; V2_MAX_COMMITMENT_BYTES] = [
        162, 101, 115, 99, 97, 108, 101, 6, 101, 118, 97, 108, 117, 101, 26, 7,
        91, 205, 21, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
    ];
    let source_manifest: [u8; V2_MAX_COMMITMENT_BYTES] = [
        161, 100, 115, 111, 117, 114, 99, 101, 107, 101, 120, 97, 109, 112, 108, 101,
        46, 99, 111, 109, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
        0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
    ];
    let mut supplied_signatures = signatures;
    if duplicate {
        supplied_signatures[1] = signatures[0];
    }
    let mut supplied_value = value_bytes;
    if change_value {
        supplied_value[18] = value_bytes[18] ^ 1;
    }
    verify_v2_quorum_header(
        header,
        operators,
        supplied_signatures,
        0x0b03884d861c6abe617a1803590e260e04f7ef61c7d6fd2530a552a48baef035,
        expected_network_id,
        expected_feed_id,
        expected_schema_hash,
        100,
        now,
        600,
        600,
        last_round,
        false,
        supplied_value,
        19,
        source_manifest,
        20,
    )
}

#[test]
fn test_v2_quorum_certificate_vector() {
    assert(check_quorum_fixture(0, 1767000030, false, false));
}

#[test]
fn test_v2_rejects_replayed_round() {
    assert(!check_quorum_fixture(1, 1767000030, false, false));
}

#[test]
fn test_v2_rejects_expiry_boundary() {
    assert(!check_quorum_fixture(0, 1767000320, false, false));
}

#[test]
fn test_v2_rejects_duplicate_signer() {
    assert(!check_quorum_fixture(0, 1767000030, true, false));
}

#[test]
fn test_v2_rejects_substituted_value() {
    assert(!check_quorum_fixture(0, 1767000030, false, true));
}
