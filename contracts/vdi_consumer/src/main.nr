mod packing;
mod rounds;
mod numeric;
mod typed;
use aztec::macros::aztec;

#[aztec]
pub contract VdiConsumer {
    use crate::numeric::timestamp;
    use crate::packing::{pack, unpack};
    use crate::rounds::is_update;
    use crate::typed::decode;
    use aztec::{
        macros::{functions::{external, initializer, only_self, view}, storage::storage},
        state_vars::{PublicImmutable, PublicMutable},
    };
    use std::embedded_curve_ops::{EmbeddedCurvePoint, EmbeddedCurveScalar};
    use vdi_verifier::{attestation_v2_digest, V2OperatorSignature, verify_v2_quorum_header};

    #[storage]
    struct Storage<C> {
        network: PublicImmutable<[u128; 2], C>,
        feed: PublicImmutable<[u128; 2], C>,
        schema: PublicImmutable<[u128; 2], C>,
        set_id: PublicImmutable<u32, C>,
        commitment: PublicImmutable<Field, C>,
        kind: PublicImmutable<u8, C>,
        scale: PublicImmutable<u8, C>,
        aggregation: PublicImmutable<u8, C>,
        ttl: PublicImmutable<u64, C>,
        age: PublicImmutable<u64, C>,
        last_round: PublicMutable<u64, C>,
        last_digest: PublicMutable<Field, C>,
    }

    #[external("public")]
    #[initializer]
    fn constructor(
        network: [u8; 32],
        feed: [u8; 32],
        schema: [u8; 32],
        set_id: u32,
        commitment: Field,
        kind: u8,
        scale: u8,
        aggregation: u8,
        ttl: u64,
        age: u64,
    ) {
        assert((ttl > 0) & (age > 0));
        self.storage.network.initialize(pack(network));
        self.storage.feed.initialize(pack(feed));
        self.storage.schema.initialize(pack(schema));
        self.storage.set_id.initialize(set_id);
        self.storage.commitment.initialize(commitment);
        assert(kind <= 3);
        self.storage.kind.initialize(kind);
        self.storage.scale.initialize(scale);
        self.storage.aggregation.initialize(aggregation);
        self.storage.ttl.initialize(ttl);
        self.storage.age.initialize(age);
    }

    #[external("private")]
    fn consume(
        header: [u8; 217],
        keys: [[Field; 2]; 5],
        indices: [u32; 3],
        limbs: [[Field; 4]; 3],
        value: [u8; 384],
        value_len: u16,
        manifest: [u8; 256],
        manifest_len: u16,
    ) -> (u64, [u8; 32]) {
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
                unpack(self.storage.feed.read()),
                unpack(self.storage.schema.read()),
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
        assert(header[184] == self.storage.aggregation.read());
        let result = decode(
            value,
            value_len,
            self.storage.kind.read(),
            self.storage.scale.read(),
        );
        self.enqueue_self.accept(round, attestation_v2_digest(header), observed, issued, expiry);
        result
    }

    #[external("public")]
    #[only_self]
    fn accept(round: u64, digest: Field, observed: u64, issued: u64, expiry: u64) {
        let now = self.context.timestamp();
        assert((issued <= now) & (now < expiry));
        assert(now - observed <= self.storage.age.read());
        if is_update(
            round,
            digest,
            self.storage.last_round.read(),
            self.storage.last_digest.read(),
        ) {
            self.storage.last_round.write(round);
            self.storage.last_digest.write(digest);
        }
    }

    #[external("public")]
    #[view]
    fn last_round() -> u64 {
        self.storage.last_round.read()
    }
}
