// Aztec limits public writes per transaction. Store each 32-byte identifier
// as two limbs, never as one field (which would reduce some SHA-256 hashes).
pub fn pack(bytes: [u8; 32]) -> [u128; 2] {
    let mut limbs: [u128; 2] = [0; 2];
    for i in 0..32 {
        limbs[i / 16] = (limbs[i / 16] << 8) | bytes[i] as u128;
    }
    limbs
}

pub fn unpack(limbs: [u128; 2]) -> [u8; 32] {
    let mut bytes = [0; 32];
    for i in 0..2 {
        let chunk: [u8; 16] = (limbs[i] as Field).to_be_bytes();
        for j in 0..16 {
            bytes[16 * i + j] = chunk[j];
        }
    }
    bytes
}

#[test]
fn preserves_high_bits() {
    let mut input: [u8; 32] = [255; 32];
    input[16] = 17;
    assert(unpack(pack(input)) == input);
}
