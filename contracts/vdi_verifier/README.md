## Delivering the attestation through a capsule (Aztec)

The legacy single-signer consumer reads the attestation from a PXE capsule. If you do the same, define this struct in your contract crate (it needs `aztec`) and keep the layout exactly: the legacy layout is 111 Fields (the current SDK writes the 132-Field quorum capsule instead) (107 payload bytes, one per Field, then the four 128-bit limbs of the signature scalars).

```noir
use aztec::protocol::traits::{Deserialize, Serialize};

pub global VDI_ATTESTATION_SLOT: Field = 1;

#[derive(Deserialize, Serialize)]
pub struct AttestationCapsule {
    pub payload: [u8; 107],
    pub s_lo: Field,
    pub s_hi: Field,
    pub e_lo: Field,
    pub e_hi: Field,
}
```

Load it in a private function and verify it. Nothing loaded from a capsule is trusted:

```noir
use aztec::oracle::capsules;
use std::embedded_curve_ops::EmbeddedCurveScalar;
use vdi_verifier::verify_attestation;

let scope = self.msg_sender();
let maybe: Option<AttestationCapsule> =
    unsafe { capsules::load(self.address, VDI_ATTESTATION_SLOT, scope) };
assert(maybe.is_some(), "no attestation capsule");
let cap = maybe.unwrap();

let attestation = verify_attestation(
    cap.payload,
    public_key, // EmbeddedCurvePoint, the trusted operator key stored in your contract
    EmbeddedCurveScalar::new(cap.s_lo, cap.s_hi),
    EmbeddedCurveScalar::new(cap.e_lo, cap.e_hi),
    expected_feed_id,
    expected_decimals,
    expected_operator_set_id,
);
```

Then enqueue a public function for freshness and rollback checks, as `contracts/vdi_consumer` does.

## 3-of-5 quorum

`verify_quorum_attestation(...)` checks three distinct signatures from a committed set of five operators over one payload digest (`src/quorum.nr`). `operator_set_commitment(...)` computes the value a consumer should store. Freshness and replay checks remain the calling contract's job. The reference consumer does not call this verifier yet.
