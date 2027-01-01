pub mod capsule;
mod feeds;
mod policy;
mod packing;
mod rounds;
mod numeric;
mod typed;
use aztec::macros::aztec;

#[aztec]
pub contract VdiConsumer {
    use aztec::oracle::capsules;
    use crate::capsule::VdiCapsule;
    use crate::policy::policy;
    use crate::numeric::timestamp;
    use crate::packing::{pack, unpack};
    use crate::rounds::is_update;
    use crate::typed::decode;
    use aztec::{
        macros::{functions::{external, internal, initializer, only_self, view}, storage::storage},
        state_vars::{Map, PublicImmutable, PublicMutable},
    };
    use std::embedded_curve_ops::{EmbeddedCurvePoint, EmbeddedCurveScalar};
    use vdi_verifier::{attestation_v2_digest, V2OperatorSignature, verify_v2_quorum_header};

    #[storage]
    struct Storage<C> {
        network: PublicImmutable<[u128; 2], C>,
        set_id: PublicImmutable<u32, C>,
        commitment: PublicImmutable<Field, C>,
        ttl: PublicImmutable<u64, C>,
        age: PublicImmutable<u64, C>,
        last_round: Map<Field, PublicMutable<u64, C>, C>,
        last_digest: Map<Field, PublicMutable<Field, C>, C>,
    }

    #[external("public")]
    #[initializer]
    fn constructor(
        network: [u8; 32],
        set_id: u32,
        commitment: Field,
        ttl: u64,
        age: u64,
    ) {
        assert((ttl > 0) & (age > 0));
        self.storage.network.initialize(pack(network));
        self.storage.set_id.initialize(set_id);
        self.storage.commitment.initialize(commitment);
        self.storage.ttl.initialize(ttl);
        self.storage.age.initialize(age);
    }

    #[external("private")]
    fn consume_from_capsule(expected_feed: [u8; 32]) -> (u64, [u8; 32]) {
        // V2 IDs have a zero prefix and fit in a field without reduction.
        let mut slot: Field = 0;
        for i in 0..32 {
            slot = slot * 256 + expected_feed[i] as Field;
        }
        let scope = self.msg_sender();
        // Safety: PXE is untrusted. Verify exactly as for explicit arguments.
        let maybe: Option<VdiCapsule> = unsafe { capsules::load(self.address, slot, scope) };
        assert(maybe.is_some(), "VDI missing capsule");
        let c = maybe.unwrap();
        self.internal.verify(c.header, c.keys, c.indices, c.limbs, c.value, c.value_len, c.manifest, c.manifest_len, expected_feed)
    }

    #[internal("private")]
    fn verify(
        header: [u8; 217],
        keys: [[Field; 2]; 5],
        indices: [u32; 3],
        limbs: [[Field; 4]; 3],
        value: [u8; 384],
        value_len: u16,
        manifest: [u8; 256],
        manifest_len: u16,
        expected_feed: [u8; 32],
    ) -> (u64, [u8; 32]) {
        let (slot, schema, kind, scale, aggregation) = policy(expected_feed);
        let operators = keys.map(|key| EmbeddedCurvePoint::new(key[0], key[1]));
        let signatures = [0, 1, 2].map(|i| {
            V2OperatorSignature {
                index: indices[i],
                s: EmbeddedCurveScalar::new(limbs[i][0], limbs[i][1]),
                e: EmbeddedCurveScalar::new(limbs[i][2], limbs[i][3]),
            }
        });
        let observed = timestamp(header, 146);
        let issued = timestamp(header, 154);
        let expiry = timestamp(header, 162);
        let round = timestamp(header, 170);
        // Check structural bounds at issuance. Inclusion time and the live replay
        // cursor are constrained by the enqueued call, not by prover inputs.
        assert(
            verify_v2_quorum_header(
                header,
                operators,
                signatures,
                self.storage.commitment.read(),
                unpack(self.storage.network.read()),
                expected_feed,
                schema,
                self.storage.set_id.read(),
                issued,
                self.storage.ttl.read(),
                self.storage.age.read(),
                0,
                false,
                value,
                value_len,
                manifest,
                manifest_len,
            ),
            "VDI invalid attestation",
        );
        assert(header[184] == aggregation);
        let result = decode(
            value,
            value_len,
            kind,
            scale,
        );
        self.enqueue_self.accept(slot, round, attestation_v2_digest(header), observed, issued, expiry);
        result
    }

    #[external("public")]
    #[only_self]
    fn accept(slot: Field, round: u64, digest: Field, observed: u64, issued: u64, expiry: u64) {
        let now = self.context.timestamp();
        assert((issued <= now) & (now < expiry));
        assert(now - observed <= self.storage.age.read());
        if is_update(
            round,
            digest,
            self.storage.last_round.at(slot).read(),
            self.storage.last_digest.at(slot).read(),
        ) {
            self.storage.last_round.at(slot).write(round);
            self.storage.last_digest.at(slot).write(digest);
        }
    }

    #[external("public")]
    #[view]
    fn last_round(feed: [u8; 32]) -> u64 {
        let (slot, _, _, _, _) = policy(feed);
        self.storage.last_round.at(slot).read()
    }
}
