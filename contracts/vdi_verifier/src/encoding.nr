use poseidon::poseidon2::Poseidon2;

pub struct Attestation {
    pub version: u8,
    pub feed_id: Field,
    pub value: u128,
    pub decimals: u8,
    pub observed_at: u64,
    pub issued_at: u64,
    pub valid_until: u64,
    pub round_id: u64,
    pub source_count: u8,
    pub spread_bps: u32,
    pub operator_set_id: u32,
}

/// Packs a 107-bytes payload into four BN254 Field elements
pub fn pack31(bytes: [u8; 107]) -> [Field; 4] {
    let mut out: [Field; 4] = [0; 4];

    for i in 0..4 {
        let mut acc: Field = 0;

        for j in 0..31 {
            let idx = i * 31 + j;

            if idx < 107 {
                acc = acc * 256 + (bytes[idx] as Field);
            }
        }

        out[i] = acc;
    }

    out
}

pub fn attestation_digest(payload: [u8; 107]) -> Field {
    Poseidon2::hash(pack31(payload), 4)
}

pub fn encode_attestation(attestation: Attestation) -> [u8; 107] {
    assert(attestation.version == 1);
    assert(attestation.value > 0);
    assert(attestation.source_count >= 1);

    assert(attestation.issued_at >= attestation.observed_at);
    assert(attestation.valid_until > attestation.issued_at);

    let mut payload: [u8; 107] = [0; 107];

    // DOMAIN: VDI-ATTEST-V1
    let domain: [u8; 16] = [86, 68, 73, 45, 65, 84, 84, 69, 83, 84, 45, 86, 49, 0, 0, 0];

    for i in 0..16 {
        payload[i] = domain[i]
    }

    payload[16] = attestation.version;

    let feed_id_bytes: [u8; 32] = attestation.feed_id.to_be_bytes();

    assert(feed_id_bytes[0] == 0);

    for i in 0..32 {
        payload[17 + i] = feed_id_bytes[i];
    }

    let value_bytes: [u8; 16] = (attestation.value as Field).to_be_bytes();

    for i in 0..16 {
        payload[49 + i] = value_bytes[i];
    }

    payload[65] = attestation.decimals;

    let observed_bytes: [u8; 8] = (attestation.observed_at as Field).to_be_bytes();

    for i in 0..8 {
        payload[66 + i] = observed_bytes[i];
    }

    let issued_bytes: [u8; 8] = (attestation.issued_at as Field).to_be_bytes();

    for i in 0..8 {
        payload[74 + i] = issued_bytes[i];
    }

    let valid_bytes: [u8; 8] = (attestation.valid_until as Field).to_be_bytes();

    for i in 0..8 {
        payload[82 + i] = valid_bytes[i];
    }

    let round_bytes: [u8; 8] = (attestation.round_id as Field).to_be_bytes();

    for i in 0..8 {
        payload[90 + i] = round_bytes[i];
    }

    payload[98] = attestation.source_count;

    let spread_bytes: [u8; 4] = (attestation.spread_bps as Field).to_be_bytes();

    for i in 0..4 {
        payload[99 + i] = spread_bytes[i];
    }

    let operator_bytes: [u8; 4] = (attestation.operator_set_id as Field).to_be_bytes();

    for i in 0..4 {
        payload[103 + i] = operator_bytes[i];
    }

    payload
}

pub fn decode_attestation(payload: [u8; 107]) -> Attestation {
    let mut feed_acc: Field = 0;
    for i in 0..32 {
        feed_acc = feed_acc * 256 + (payload[17 + i] as Field);
    }

    let mut value_acc: Field = 0;
    for i in 0..16 {
        value_acc = value_acc * 256 + (payload[49 + i] as Field);
    }

    let mut observed_acc: Field = 0;
    for i in 0..8 {
        observed_acc = observed_acc * 256 + (payload[66 + i] as Field);
    }

    let mut issued_acc: Field = 0;
    for i in 0..8 {
        issued_acc = issued_acc * 256 + (payload[74 + i] as Field);
    }

    let mut valid_acc: Field = 0;
    for i in 0..8 {
        valid_acc = valid_acc * 256 + (payload[82 + i] as Field);
    }

    let mut round_acc: Field = 0;
    for i in 0..8 {
        round_acc = round_acc * 256 + (payload[90 + i] as Field);
    }

    let mut spread_acc: Field = 0;
    for i in 0..4 {
        spread_acc = spread_acc * 256 + (payload[99 + i] as Field);
    }

    let mut operator_acc: Field = 0;
    for i in 0..4 {
        operator_acc = operator_acc * 256 + (payload[103 + i] as Field);
    }

    Attestation {
        version: payload[16],
        feed_id: feed_acc,
        value: value_acc as u128,
        decimals: payload[65],
        observed_at: observed_acc as u64,
        issued_at: issued_acc as u64,
        valid_until: valid_acc as u64,
        round_id: round_acc as u64,
        source_count: payload[98],
        spread_bps: spread_acc as u32,
        operator_set_id: operator_acc as u32
    }
}

pub fn validate_fields(a: Attestation) {
    assert(a.version == 1);
    assert(a.value > 0);
    assert(a.source_count >= 1);
    assert(a.issued_at >= a.observed_at);
    assert(a.valid_until > a.issued_at);
}

pub fn validate_domain(payload: [u8; 107]) {
    let domain: [u8; 16] = [86, 68, 73, 45, 65, 84, 84, 69, 83, 84, 45, 86, 49, 0, 0, 0];

    for i in 0..16 {
        assert(payload[i] == domain[i]);
    }
}

// Only for boolean version of the full check
pub fn verify_domain(payload: [u8; 107]) -> bool {
    let domain: [u8; 16] = [
        86, 68, 73, 45, 65, 84, 84, 69,
        83, 84, 45, 86, 49, 0, 0, 0
    ];

    let mut valid = true;

    for i in 0..16 {
        valid = valid & (payload[i] == domain[i]);
    }

    valid
}

#[test]
fn test_live_eth_digest() {
    let payload: [u8; 107] = [
        86, 68, 73, 45, 65, 84, 84, 69, 83, 84, 45, 86, 49, 0, 0, 0, 1, 0, 211, 171, 110, 5, 196,
        114, 28, 162, 87, 220, 12, 123, 242, 17, 37, 74, 133, 173, 38, 165, 134, 86, 31, 201, 208,
        241, 105, 92, 232, 248, 176, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 34, 48, 136, 40, 229, 8, 0, 0,
        0, 0, 107, 26, 215, 223, 0, 0, 0, 0, 107, 26, 216, 48, 0, 0, 0, 0, 107, 26, 219, 180, 0, 0,
        0, 0, 107, 26, 216, 48, 3, 0, 0, 0, 12, 0, 0, 0, 1,
    ];

    assert(attestation_digest(payload) == 0x200976f179289ac3f49f2d29441efd38a962f7fdafc5bbafba8365b8ebb533d0);
}

#[test]
fn test_encode_and_digest() {
    let attestation = Attestation {
        version: 1,
        feed_id: 0xd3ab6e05c4721ca257dc0c7bf211254a85ad26a586561fc9d0f1695ce8f8b0,
        value: 320000000000,
        decimals: 8,
        observed_at: 1796640000,
        issued_at: 1796640003,
        valid_until: 1796640060,
        round_id: 10042,
        source_count: 3,
        spread_bps: 12,
        operator_set_id: 1,
    };

    let payload = encode_attestation(attestation);

    let expected = [
        86, 68, 73, 45, 65, 84, 84, 69, 83, 84, 45, 86, 49, 0, 0, 0, 1, 0, 211, 171, 110, 5, 196,
        114, 28, 162, 87, 220, 12, 123, 242, 17, 37, 74, 133, 173, 38, 165, 134, 86, 31, 201, 208,
        241, 105, 92, 232, 248, 176, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 74, 129, 124, 128, 0, 8, 0, 0,
        0, 0, 107, 22, 141, 0, 0, 0, 0, 0, 107, 22, 141, 3, 0, 0, 0, 0, 107, 22, 141, 60, 0, 0, 0,
        0, 0, 0, 39, 58, 3, 0, 0, 0, 12, 0, 0, 0, 1,
    ];

    for i in 0..107 {
        assert(payload[i] == expected[i]);
    }

    let digest = attestation_digest(payload);
    assert(digest == 0x05b1abd35274e8c53cbd93b3ebfccbd94a8b26e427ce9ec817dbabf60f1e4b9b);
}

#[test]
fn test_attestation_digest() {
    let payload: [u8; 107] = [
        86, 68, 73, 45, 65, 84, 84, 69, 83, 84, 45, 86, 49, 0, 0, 0, 1, 0, 211, 171, 110, 5, 196,
        114, 28, 162, 87, 220, 12, 123, 242, 17, 37, 74, 133, 173, 38, 165, 134, 86, 31, 201, 208,
        241, 105, 92, 232, 248, 176, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 74, 129, 124, 128, 0, 8, 0, 0,
        0, 0, 107, 22, 141, 0, 0, 0, 0, 0, 107, 22, 141, 3, 0, 0, 0, 0, 107, 22, 141, 60, 0, 0, 0,
        0, 0, 0, 39, 58, 3, 0, 0, 0, 12, 0, 0, 0, 1,
    ];

    let digest = attestation_digest(payload);
    assert(digest == 0x05b1abd35274e8c53cbd93b3ebfccbd94a8b26e427ce9ec817dbabf60f1e4b9b);
}

#[test]
fn test_decode_roundtrip() {
    let original = Attestation {
        version: 1,
        feed_id: 0xd3ab6e05c4721ca257dc0c7bf211254a85ad26a586561fc9d0f1695ce8f8b0,
        value: 320000000000,
        decimals: 8,
        observed_at: 1796640000,
        issued_at: 1796640003,
        valid_until: 1796640060,
        round_id: 10042,
        source_count: 3,
        spread_bps: 12,
        operator_set_id: 1,
    };

    let payload = encode_attestation(original);
    let decoded = decode_attestation(payload);

    assert(decoded.version == original.version);
    assert(decoded.feed_id == original.feed_id);
    assert(decoded.value == original.value);
    assert(decoded.decimals == original.decimals);
    assert(decoded.observed_at == original.observed_at);
    assert(decoded.issued_at == original.issued_at);
    assert(decoded.valid_until == original.valid_until);
    assert(decoded.round_id == original.round_id);
    assert(decoded.source_count == original.source_count);
    assert(decoded.spread_bps == original.spread_bps);
    assert(decoded.operator_set_id == original.operator_set_id);
}