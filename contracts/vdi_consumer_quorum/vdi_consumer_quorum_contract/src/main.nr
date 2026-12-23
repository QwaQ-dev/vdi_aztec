pub mod capsule;

use aztec::macros::aztec;

#[aztec]
pub contract VdiQuorumConsumer {
    use aztec::macros::functions::{external, initializer, only_self};
    use aztec::macros::storage::storage;
    use aztec::oracle::capsules;
    use aztec::state_vars::{Map, PublicImmutable, PublicMutable};

    use vdi_verifier::{
        Attestation, operators_from_coordinates, signatures_from_limbs, verify_quorum_attestation,
    };

    use crate::capsule::{QuorumCapsule, VDI_QUORUM_SLOT};

    #[storage]
    struct Storage<Context> {
        // Poseidon2(operator_set_id, pk0.x, pk0.y, ..., pk4.x, pk4.y). The 5 keys themselves
        // travel with the attestation and are checked against this one Field.
        operator_set_commitment: PublicImmutable<Field, Context>,

        btc_feed_id: PublicImmutable<Field, Context>,
        eth_feed_id: PublicImmutable<Field, Context>,
        // Shared by both feeds.
        decimals: PublicImmutable<u8, Context>,
        operator_set_id: PublicImmutable<u32, Context>,

        max_age: PublicImmutable<u64, Context>,

        // Only the round counter is public. The price never touches public state.
        last_round_ids: Map<Field, PublicMutable<u64, Context>, Context>,
    }

    #[initializer]
    #[external("private")]
    fn constructor(
        operator_set_commitment: Field,
        btc_feed_id: Field,
        eth_feed_id: Field,
        decimals: u8,
        operator_set_id: u32,
        max_age: u64,
    ) {
        assert(btc_feed_id != 0, "zero feed id");
        assert(eth_feed_id != 0, "zero feed id");
        assert(btc_feed_id != eth_feed_id, "feed ids must differ");
        self.enqueue_self._initialize(
            operator_set_commitment,
            btc_feed_id,
            eth_feed_id,
            decimals,
            operator_set_id,
            max_age,
        );
    }

    #[external("public")]
    #[only_self]
    fn _initialize(
        operator_set_commitment: Field,
        btc_feed_id: Field,
        eth_feed_id: Field,
        decimals: u8,
        operator_set_id: u32,
        max_age: u64,
    ) {
        self.storage.operator_set_commitment.initialize(operator_set_commitment);
        self.storage.btc_feed_id.initialize(btc_feed_id);
        self.storage.eth_feed_id.initialize(eth_feed_id);
        self.storage.decimals.initialize(decimals);
        self.storage.operator_set_id.initialize(operator_set_id);
        self.storage.max_age.initialize(max_age);
    }

    /// Capsule path: a 3-of-5 quorum attestation is delivered through the PXE.
    /// Returns the verified price to the caller only (private return value, nothing public).
    #[external("private")]
    fn verify_and_consume_from_capsule(feed_id: Field) -> u128 {
        assert(
            (feed_id == self.storage.btc_feed_id.read())
                | (feed_id == self.storage.eth_feed_id.read()),
            "unsupported feed",
        );

        // Capsules are scoped by (contract, account): only the caller's own capsule is read.
        let scope = self.msg_sender();

        // Safety: capsule loads are unconstrained. Every field is verified below: operator keys
        // against the stored commitment, signer indices for uniqueness, every signature over
        // one payload digest, and domain / field rules / feed / decimals / operator set.
        let maybe_capsule: Option<QuorumCapsule> = unsafe {
            capsules::load(self.address, VDI_QUORUM_SLOT, scope)
        };
        assert(maybe_capsule.is_some(), "no attestation capsule");
        let cap = maybe_capsule.unwrap();

        let attestation: Attestation = verify_quorum_attestation(
            cap.payload,
            operators_from_coordinates(cap.operators_x, cap.operators_y),
            signatures_from_limbs(
                cap.sig_index,
                cap.sig_s_lo,
                cap.sig_s_hi,
                cap.sig_e_lo,
                cap.sig_e_hi,
            ),
            self.storage.operator_set_commitment.read(),
            feed_id,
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

    /// Public freshness + rollback protection. Receives no price.
    #[external("public")]
    #[only_self]
    fn _consume_round(feed_id: Field, round_id: u64, observed_at: u64, valid_until: u64) {
        // Block timestamp lags the operator clock, so there is deliberately no
        // `issued_at <= now` / `observed_at <= now` check.
        let now = self.context.timestamp();

        assert(now < valid_until, "attestation expired");
        assert(now <= observed_at + self.storage.max_age.read(), "attestation too old");

        let last_round_id = self.storage.last_round_ids.at(feed_id).read();
        // The same round may be used any number of times, by any caller. Only going back to an
        // older round is rejected.
        assert(round_id >= last_round_id, "stale round");

        self.storage.last_round_ids.at(feed_id).write(round_id);
    }

    /// Last accepted round of a feed (0 before the first consume).
    #[external("public")]
    fn get_last_round_id(feed_id: Field) -> u64 {
        self.storage.last_round_ids.at(feed_id).read()
    }

    /// The operator set this consumer trusts, as a commitment (for operators / auditors).
    #[external("public")]
    fn get_operator_set_commitment() -> Field {
        self.storage.operator_set_commitment.read()
    }
}
