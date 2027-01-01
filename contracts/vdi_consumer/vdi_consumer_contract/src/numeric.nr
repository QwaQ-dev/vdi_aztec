pub fn timestamp(header: [u8; 217], offset: u32) -> u64 {
    let mut n: u64 = 0;
    for i in 0..8 {
        n = (n << 8) | header[offset + i] as u64;
    }
    n
}

// Deterministic CBOR: {"scale": uint8, "value": uint64}, no extra items.
pub fn decode(bytes: [u8; 384], len: u16, scale: u8) -> u64 {
    let prefix = [162, 101, 115, 99, 97, 108, 101];
    for i in 0..7 {
        assert(bytes[i] == prefix[i]);
    }
    let key: u32 = if scale < 24 {
        assert(bytes[7] == scale);
        8
    } else {
        assert((bytes[7] == 24) & (bytes[8] == scale));
        9
    };
    let name = [101, 118, 97, 108, 117, 101];
    for i in 0..6 {
        assert(bytes[key + i] == name[i]);
    }
    let (n, end) = read_uint(bytes, key + 6);
    assert(len as u32 == end);
    n
}

pub fn read_uint(bytes: [u8; 384], offset: u32) -> (u64, u32) {
    let tag = bytes[offset];
    assert(tag <= 27);
    let width: u32 = if tag < 24 {
        0
    } else if tag == 24 {
        1
    } else if tag == 25 {
        2
    } else if tag == 26 {
        4
    } else {
        8
    };
    let mut n = if width == 0 { tag as u64 } else { 0 };
    for i in 0..8 {
        if i < width {
            n = (n << 8) | bytes[offset + 1 + i] as u64;
        }
    }
    if width == 1 {
        assert(n >= 24);
    }
    if width == 2 {
        assert(n >= 256);
    }
    if width == 4 {
        assert(n >= 65536);
    }
    if width == 8 {
        assert(n >= 4294967296);
    }
    (n, offset + 1 + width)
}

fn fixture() -> [u8; 384] {
    let raw: [u8; 19] =
        [162, 101, 115, 99, 97, 108, 101, 6, 101, 118, 97, 108, 117, 101, 26, 7, 91, 205, 21];
    let mut result = [0; 384];
    for i in 0..19 {
        result[i] = raw[i];
    }
    result
}

#[test]
fn vector() {
    assert(decode(fixture(), 19, 6) == 123456789);
}

#[test]
fn max_uint() {
    let mut bytes = fixture();
    bytes[14] = 27;
    for i in 15..23 {
        bytes[i] = 255;
    }
    assert(decode(bytes, 23, 6) == 18446744073709551615);
}

#[test(should_fail)]
fn wrong_scale() {
    let _ = decode(fixture(), 19, 5);
}

#[test(should_fail)]
fn trailing_item() {
    let _ = decode(fixture(), 20, 6);
}

#[test(should_fail)]
fn overlong_integer() {
    let mut bytes = fixture();
    bytes[14] = 24;
    let _ = decode(bytes, 16, 6);
}
