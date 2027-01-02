use crate::{feeds::FEEDS, packing::{pack, unpack}};

// The caller chooses an expected feed, never a decoder or a cursor slot.
// Match both halves of its ID: different assets may share the same schema.
pub fn policy(feed: [u8; 32]) -> (Field, [u8; 32], u8, u8, u8) {
    let id = pack(feed);
    let mut index = FEEDS.len();
    for i in 0..FEEDS.len() {
        if FEEDS[i].0 == id {
            index = i;
        }
    }
    assert(index < FEEDS.len(), "VDI unknown feed");
    let (_, schema, kind, scale, aggregation) = FEEDS[index];
    (index as Field, unpack(schema), kind, scale, aggregation)
}

#[test]
fn registry_round_trip() {
    for i in 0..FEEDS.len() {
        let (id, schema, kind, scale, aggregation) = FEEDS[i];
        let (slot, hash, k, s, a) = policy(unpack(id));
        assert(slot == i as Field);
        assert(pack(hash) == schema);
        assert((kind == k) & (scale == s) & (aggregation == a));
    }
}

#[test(should_fail)]
fn reject_unregistered() {
    let _ = policy([0; 32]);
}
