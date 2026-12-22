pub mod capsule;

use aztec::macros::aztec;

#[aztec]
pub contract Main {
    use aztec::macros::functions::{external, initializer, only_self};
    use aztec::macros::storage::storage;
    use aztec::oracle::capsules;
    use aztec::state_vars::{Map, PublicImmutable, PublicMutable};

    use std::embedded_curve_ops::{EmbeddedCurvePoint, EmbeddedCurveScalar};

    use vdi_verifier::{Attestation, verify_attestation};

    use crate::capsule::{AttestationCapsule, VDI_ATTESTATION_SLOT};

    #[storage]
    struct Storage<Context> {
        public_key_x: PublicImmutable<Field, Context>,
        public_key_y: PublicImmutable<Field, Context>,

        feed_id: PublicImmutable<Field, Context>,
        decimals: PublicImmutable<u8, Context>,
        operator_set_id: PublicImmutable<u32, Context>,

        max_age: PublicImmutable<u64, Context>,

        // Only the round counter is public. The price never touches public state.
        last_round_ids: Map<Field, PublicMutable<u64, Context>, Context>,
    }

    #[initializer]
    #[external("private")]
    fn constructor(
        public_key_x: Field,
        public_key_y: Field,
        feed_id: Field,
        decimals: u8,
        operator_set_id: u32,
        max_age: u64,
    ) {
        self.enqueue_self._initialize(
            public_key_x,
            public_key_y,
            feed_id,
            decimals,
            operator_set_id,
            max_age,
        );
    }

    #[external("public")]
    #[only_self]
    fn _initialize(
        public_key_x: Field,
        public_key_y: Field,
        feed_id: Field,
        decimals: u8,
        operator_set_id: u32,
        max_age: u64,
    ) {
        self.storage.public_key_x.initialize(public_key_x);
        self.storage.public_key_y.initialize(public_key_y);
        self.storage.feed_id.initialize(feed_id);
        self.storage.decimals.initialize(decimals);
        self.storage.operator_set_id.initialize(operator_set_id);
        self.storage.max_age.initialize(max_age);
    }

    /// Capsule path: the attestation is delivered through the PXE, not through arguments.
    /// Returns the verified price to the caller only (private return value, nothing public).
    #[external("private")]
    fn verify_and_consume_from_capsule() -> u128 {
        // Capsules are scoped by (contract, account): only the caller's own capsule is read.
        let scope = self.msg_sender();

        // Safety: capsule loads are unconstrained. Every field is verified below
        // (domain, field rules, feed/decimals/operator set, Schnorr signature).
        let maybe_capsule: Option<AttestationCapsule> = unsafe {
            capsules::load(self.address, VDI_ATTESTATION_SLOT, scope)
        };
        assert(maybe_capsule.is_some(), "no attestation capsule");
        let cap = maybe_capsule.unwrap();

        let public_key = EmbeddedCurvePoint::new(
            self.storage.public_key_x.read(),
            self.storage.public_key_y.read(),
        );
        let s = EmbeddedCurveScalar::new(cap.s_lo, cap.s_hi);
        let e = EmbeddedCurveScalar::new(cap.e_lo, cap.e_hi);

        let attestation: Attestation = verify_attestation(
            cap.payload,
            public_key,
            s,
            e,
            self.storage.feed_id.read(),
            self.storage.decimals.read(),
            self.storage.operator_set_id.read(),
        );

        assert(attestation.round_id > 0);

        self.enqueue_self._consume_round(
            attestation.feed_id,
            attestation.round_id,
            attestation.observed_at,
            attestation.valid_until,
        );

        // Application logic would use the price here, in private.
        attestation.value
    }

    /// Args path, kept for the transition period. Same checks, same public footprint.
    #[external("private")]
    fn verify_and_consume(
        payload: [u8; 107],
        s_lo: Field,
        s_hi: Field,
        e_lo: Field,
        e_hi: Field,
    ) {
        let public_key = EmbeddedCurvePoint::new(
            self.storage.public_key_x.read(),
            self.storage.public_key_y.read(),
        );
        let s = EmbeddedCurveScalar::new(s_lo, s_hi);
        let e = EmbeddedCurveScalar::new(e_lo, e_hi);

        let attestation: Attestation = verify_attestation(
            payload,
            public_key,
            s,
            e,
            self.storage.feed_id.read(),
            self.storage.decimals.read(),
            self.storage.operator_set_id.read(),
        );

        assert(attestation.round_id > 0);

        self.enqueue_self._consume_round(
            attestation.feed_id,
            attestation.round_id,
            attestation.observed_at,
            attestation.valid_until,
        );
    }

    /// Public freshness + replay protection. Receives no price.
    #[external("public")]
    #[only_self]
    fn _consume_round(feed_id: Field, round_id: u64, observed_at: u64, valid_until: u64) {
        // Block timestamp lags the operator clock, so there is deliberately no
        // `issued_at <= now` / `observed_at <= now` check.
        let now = self.context.timestamp();

        assert(now < valid_until, "attestation expired");
        assert(now <= observed_at + self.storage.max_age.read(), "attestation too old");

        let last_round_id = self.storage.last_round_ids.at(feed_id).read();
        assert(round_id >= last_round_id, "stale round");

        self.storage.last_round_ids.at(feed_id).write(round_id);
    }

    /// Last accepted round for this contract's feed (0 before the first consume).
    #[external("public")]
    fn get_last_round_id() -> u64 {
        self.storage.last_round_ids.at(self.storage.feed_id.read()).read()
    }
}