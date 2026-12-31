use sha256::sha256_var;

pub global V2_MAX_COMMITMENT_BYTES: u32 = 256;

/// Compute SHA-256("VDI-VALUE-V2\\0" || schema_hash || u32be(len) || value).
/// N is fixed at compile time: 256 for the original profile, 384 for typed feeds.
pub fn value_hash_v2<let N: u32>(
    schema_hash: [u8; 32],
    value: [u8; N],
    value_len: u16,
) -> [u8; 32] {
    assert(value_len as u32 <= N);
    let mut preimage: [u8; 49 + N] = [0; 49 + N];
    let domain: [u8; 13] = [86, 68, 73, 45, 86, 65, 76, 85, 69, 45, 86, 50, 0];
    for i in 0..13 { preimage[i] = domain[i]; }
    for i in 0..32 { preimage[13 + i] = schema_hash[i]; }
    let len_bytes: [u8; 4] = (value_len as Field).to_be_bytes();
    for i in 0..4 { preimage[45 + i] = len_bytes[i]; }
    for i in 0..N {
        if i < value_len as u32 { preimage[49 + i] = value[i]; }
    }
    sha256_var(preimage, 49 + value_len as u32)
}

/// Compute SHA-256("VDI-SOURCES-V2\\0" || u32be(len) || manifest).
/// An absent manifest is represented by 32 zero bytes, not SHA-256(empty).
pub fn source_commitment_v2(
    manifest: [u8; V2_MAX_COMMITMENT_BYTES],
    manifest_len: u16,
) -> [u8; 32] {
    assert(manifest_len <= V2_MAX_COMMITMENT_BYTES as u16);
    if manifest_len == 0 {
        [0; 32]
    } else {
        let mut preimage: [u8; 275] = [0; 275];
        let domain: [u8; 15] = [86, 68, 73, 45, 83, 79, 85, 82, 67, 69, 83, 45, 86, 50, 0];
        for i in 0..15 { preimage[i] = domain[i]; }
        let len_bytes: [u8; 4] = (manifest_len as Field).to_be_bytes();
        for i in 0..4 { preimage[15 + i] = len_bytes[i]; }
        for i in 0..V2_MAX_COMMITMENT_BYTES {
            if i < manifest_len as u32 { preimage[19 + i] = manifest[i]; }
        }
        sha256_var(preimage, 19 + manifest_len as u32)
    }
}

#[test]
fn test_value_hash_v2_vector() {
    let schema_hash: [u8; 32] = [
        241,239,3,166,121,176,120,121,207,46,73,162,192,126,63,70,
        7,2,228,77,105,85,46,154,234,30,131,10,120,192,23,33,
    ];
    let mut value: [u8; V2_MAX_COMMITMENT_BYTES] = [0; V2_MAX_COMMITMENT_BYTES];
    let value_prefix: [u8; 19] = [162,101,115,99,97,108,101,6,101,118,97,108,117,101,26,7,91,205,21];
    for i in 0..19 { value[i] = value_prefix[i]; }
    let expected: [u8; 32] = [
        58,187,94,59,101,73,123,15,66,47,211,203,133,111,221,117,
        37,112,230,65,246,113,122,126,101,32,33,40,184,14,219,236,
    ];
    assert(value_hash_v2(schema_hash, value, 19) == expected);
}

#[test]
fn test_source_commitment_v2_vector() {
    let mut manifest: [u8; V2_MAX_COMMITMENT_BYTES] = [0; V2_MAX_COMMITMENT_BYTES];
    let manifest_prefix: [u8; 20] = [161,100,115,111,117,114,99,101,107,101,120,97,109,112,108,101,46,99,111,109];
    for i in 0..20 { manifest[i] = manifest_prefix[i]; }
    let expected: [u8; 32] = [
        100,139,54,211,20,7,89,169,124,133,97,57,231,93,53,217,
        146,57,21,76,26,165,139,192,232,48,162,107,195,137,9,218,
    ];
    assert(source_commitment_v2(manifest, 20) == expected);
    assert(source_commitment_v2(manifest, 0) == [0; 32]);
}
