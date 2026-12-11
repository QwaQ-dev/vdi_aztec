use aztec::macros::aztec;

#[aztec]
pub contract Main {
    use aztec::macros::functions::{external, initializer, only_self};
    use aztec::macros::storage::storage;

    use aztec::state_vars::{
        PublicMutable, PublicImmutable, Map,
    };

    use std::embedded_curve_ops:: {
        EmbeddedCurvePoint,
        EmbeddedCurveScalar,
    };

    use vdi_verifier::{
        verify_attestation,
        Attestation,
    };

    #[storage]
    struct Storage<Context> {
        public_key_x: PublicImmutable<Field, Context>,
        public_key_y: PublicImmutable<Field, Context>,

        feed_id: PublicImmutable<Field, Context>,
        decimals: PublicImmutable<u8, Context>,
        operator_set_id: PublicImmutable<u32, Context>,

        max_age: PublicImmutable<u64, Context>,

        last_round_ids: Map<
            Field,
            PublicMutable<u64, Context>,
            Context,
        >
    }

    /// Private constructor.
    /// Configuration initialization is deferred to a public self-call.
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



    /// Verify attestation privately and enqueue public replay protection.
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

        self.enqueue_self._consume_attestation(
            attestation.feed_id,
            attestation.round_id,
            attestation.observed_at,
            attestation.valid_until,
        );
    }

    /// Public replay protection.
    /// Only this contract can invoke this function.
    #[external("public")]
    #[only_self]
    fn _consume_attestation(
        feed_id: Field,
        round_id: u64,
        observet_at: u64,
        valid_until: u64,
    ) { 
        // Block timestamp lags the operator clock, so there is deliberately no
        // `issued_at <= now` / `observed_at <= now` check: it would reject fresh attestations.
        let now = self.context.timestamp();

        assert(now < valid_until, "attestation expired");
        assert(now <= observet_at + self.storage.max_age.read(), "attestation too old");

        let last_round_id = self.storage.last_round_ids.at(feed_id).read();
        assert(round_id > last_round_id, "stale round");
        
        self.storage.last_round_ids.at(feed_id).write(round_id);
    }
}
