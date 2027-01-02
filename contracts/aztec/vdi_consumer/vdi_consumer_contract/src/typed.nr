use crate::numeric;

pub fn decode(bytes: [u8; 384], len: u16, kind: u8, scale: u8) -> (u64, [u8; 32]) {
    if kind == 0 {
        (numeric::decode(bytes, len, scale), [0; 32])
    } else if kind == 1 {
        (market(bytes, len), [0; 32])
    } else {
        assert((kind == 2) | (kind == 3));
        beacon(bytes, len, kind == 2)
    }
}

fn matches<let N: u32>(bytes: [u8; 384], start: u32, expected: [u8; N]) -> bool {
    let mut ok = true;
    for i in 0..N {
        ok &= bytes[start + i] == expected[i];
    }
    ok
}

fn market(bytes: [u8; 384], len: u16) -> u64 {
    assert(bytes[0] as u16 == 95 + len);
    if (len == 11) & matches(bytes, 1, "pre_market".as_bytes()) {
        1
    } else if (len == 5) & matches(bytes, 1, "open".as_bytes()) {
        2
    } else if (len == 12) & matches(bytes, 1, "post_market".as_bytes()) {
        3
    } else if (len == 7) & matches(bytes, 1, "closed".as_bytes()) {
        4
    } else if (len == 7) & matches(bytes, 1, "halted".as_bytes()) {
        5
    } else {
        assert((len == 8) & matches(bytes, 1, "unknown".as_bytes()));
        6
    }
}

// Check the exact deterministic-CBOR map emitted by DrandV2. The quorum
// attests to BLS verification; SHA-256 binds the returned randomness to sig.
fn beacon(bytes: [u8; 384], len: u16, mainnet: bool) -> (u64, [u8; 32]) {
    assert(bytes[0] == 166);
    assert(matches(bytes, 1, "eround".as_bytes()));
    let (round, pos) = numeric::read_uint(bytes, 7);
    assert(round > 0);
    assert(matches(bytes, pos, "hverified".as_bytes()));
    assert(bytes[pos + 9] == 245);
    assert(matches(bytes, pos + 10, "isignature".as_bytes()));
    let size: u32 = if mainnet { 96 } else { 48 };
    assert(matches(bytes, pos + 20, [88, size as u8]));
    let mut signature = [0; 96];
    for i in 0..96 {
        if i < size {
            signature[i] = bytes[pos + 22 + i];
        }
    }
    let chain = pos + 22 + size;
    assert(matches(bytes, chain, "jchain_hash".as_bytes()));
    assert(matches(bytes, chain + 11, [120, 64]));
    let hash = if mainnet {
        "8990e7a9aaed2ffed73dbd7092123d6f289930540d7651336225dc172e51b2ce".as_bytes()
    } else {
        "52db9ba70e0cc0f6eaf7803dd07447a1f5477735fd3f661792ba94600c84e971".as_bytes()
    };
    assert(matches(bytes, chain + 13, hash));
    let random = chain + 77;
    assert(matches(bytes, random, "jrandomness".as_bytes()));
    assert(matches(bytes, random + 11, [88, 32]));
    let entropy = sha256::sha256_var(signature, size);
    assert(matches(bytes, random + 13, entropy));
    let prev = random + 45;
    assert(matches(bytes, prev, "rprevious_signature".as_bytes()));
    if mainnet {
        let previous: u32 = if round == 1 { 32 } else { 96 };
        assert(matches(bytes, prev + 19, [88, previous as u8]));
        assert(len as u32 == prev + 21 + previous);
    } else {
        assert(bytes[prev + 19] == 64);
        assert(len as u32 == prev + 20);
    }
    (round, entropy)
}

#[test]
fn market_states() {
    let mut b: [u8; 384] = [0; 384];
    b[0] = 106;
    for j in 0..10 {
        b[j + 1] = "pre_market".as_bytes()[j];
    }
    assert(market(b, 11) == 1);
    b[0] = 100;
    for j in 0..4 {
        b[j + 1] = "open".as_bytes()[j];
    }
    assert(market(b, 5) == 2);
    b[0] = 107;
    for j in 0..11 {
        b[j + 1] = "post_market".as_bytes()[j];
    }
    assert(market(b, 12) == 3);
    b[0] = 102;
    for j in 0..6 {
        b[j + 1] = "closed".as_bytes()[j];
    }
    assert(market(b, 7) == 4);
    b[0] = 102;
    for j in 0..6 {
        b[j + 1] = "halted".as_bytes()[j];
    }
    assert(market(b, 7) == 5);
    b[0] = 103;
    for j in 0..7 {
        b[j + 1] = "unknown".as_bytes()[j];
    }
    assert(market(b, 8) == 6);
}
#[test(should_fail)]
fn invalid_status() {
    let mut b = [0; 384];
    b[0] = 100;
    let _ = market(b, 5);
}

// Encoded by Go DrandV2 + EncodeCanonicalCBOR with synthetic signature bytes.

fn fixture_2() -> [u8; 384] {
    let raw: [u8; 369] = [
        166, 101, 114, 111, 117, 110, 100, 26, 0, 18, 214, 135, 104, 118, 101, 114, 105, 102, 105,
        101, 100, 245, 105, 115, 105, 103, 110, 97, 116, 117, 114, 101, 88, 96, 120, 120, 120, 120,
        120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120,
        120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120,
        120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120,
        120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120,
        120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120,
        120, 120, 106, 99, 104, 97, 105, 110, 95, 104, 97, 115, 104, 120, 64, 56, 57, 57, 48, 101,
        55, 97, 57, 97, 97, 101, 100, 50, 102, 102, 101, 100, 55, 51, 100, 98, 100, 55, 48, 57, 50,
        49, 50, 51, 100, 54, 102, 50, 56, 57, 57, 51, 48, 53, 52, 48, 100, 55, 54, 53, 49, 51, 51,
        54, 50, 50, 53, 100, 99, 49, 55, 50, 101, 53, 49, 98, 50, 99, 101, 106, 114, 97, 110, 100,
        111, 109, 110, 101, 115, 115, 88, 32, 212, 127, 8, 118, 221, 105, 23, 112, 46, 64, 210, 21,
        144, 124, 151, 90, 156, 143, 107, 129, 64, 81, 8, 65, 193, 235, 238, 67, 73, 122, 172, 149,
        114, 112, 114, 101, 118, 105, 111, 117, 115, 95, 115, 105, 103, 110, 97, 116, 117, 114, 101,
        88, 96, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171,
        171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171,
        171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171,
        171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171,
        171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171, 171,
        171, 171, 171, 171, 171, 171, 171,
    ];
    let mut b = [0; 384];
    for i in 0..369 {
        b[i] = raw[i];
    }
    b
}
#[test]
fn beacon_2() {
    let (round, _) = decode(fixture_2(), 369, 2, 0);
    assert(round == 1234567);
}
#[test(should_fail)]
fn unverified_2() {
    let mut b = fixture_2();
    b[21] = b[21] ^ 1;
    let _ = decode(b, 369, 2, 0);
}
#[test(should_fail)]
fn bad_entropy_2() {
    let mut b = fixture_2();
    b[220] = b[220] ^ 1;
    let _ = decode(b, 369, 2, 0);
}
fn fixture_3() -> [u8; 384] {
    let raw: [u8; 224] = [
        166, 101, 114, 111, 117, 110, 100, 26, 0, 18, 214, 135, 104, 118, 101, 114, 105, 102, 105,
        101, 100, 245, 105, 115, 105, 103, 110, 97, 116, 117, 114, 101, 88, 48, 120, 120, 120, 120,
        120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120,
        120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120,
        120, 120, 120, 120, 120, 120, 120, 120, 106, 99, 104, 97, 105, 110, 95, 104, 97, 115, 104,
        120, 64, 53, 50, 100, 98, 57, 98, 97, 55, 48, 101, 48, 99, 99, 48, 102, 54, 101, 97, 102,
        55, 56, 48, 51, 100, 100, 48, 55, 52, 52, 55, 97, 49, 102, 53, 52, 55, 55, 55, 51, 53, 102,
        100, 51, 102, 54, 54, 49, 55, 57, 50, 98, 97, 57, 52, 54, 48, 48, 99, 56, 52, 101, 57, 55,
        49, 106, 114, 97, 110, 100, 111, 109, 110, 101, 115, 115, 88, 32, 35, 179, 99, 78, 39, 81,
        168, 146, 205, 221, 128, 228, 44, 0, 39, 148, 146, 38, 207, 253, 178, 49, 196, 44, 186, 147,
        97, 252, 226, 163, 2, 30, 114, 112, 114, 101, 118, 105, 111, 117, 115, 95, 115, 105, 103,
        110, 97, 116, 117, 114, 101, 64,
    ];
    let mut b = [0; 384];
    for i in 0..224 {
        b[i] = raw[i];
    }
    b
}
#[test]
fn beacon_3() {
    let (round, _) = decode(fixture_3(), 224, 3, 0);
    assert(round == 1234567);
}
#[test(should_fail)]
fn unverified_3() {
    let mut b = fixture_3();
    b[21] = b[21] ^ 1;
    let _ = decode(b, 224, 3, 0);
}
#[test(should_fail)]
fn bad_entropy_3() {
    let mut b = fixture_3();
    b[172] = b[172] ^ 1;
    let _ = decode(b, 224, 3, 0);
}

#[test]
fn extended_value_commitment() {
    let expected: [u8; 32] = [
        168, 4, 78, 190, 89, 231, 121, 80, 125, 135, 188, 24, 167, 201, 1, 56, 127, 112, 70, 109,
        123, 167, 23, 60, 8, 250, 147, 78, 127, 219, 214, 24,
    ];
    assert(vdi_verifier::value_hash_v2([0; 32], fixture_2(), 369) == expected);
}
