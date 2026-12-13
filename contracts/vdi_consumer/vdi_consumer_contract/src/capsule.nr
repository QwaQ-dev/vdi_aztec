use aztec::protocol::traits::{Deserialize, Serialize};

/// Slot in the PXE capsule store (scoped by contract address + scope account).
pub global VDI_ATTESTATION_SLOT: Field = 1;

/// Serialized 1:1 as 111 Fields: payload[0..107] (one byte per Field), s_lo, s_hi, e_lo, e_hi.
/// The TypeScript side (`attestationCapsuleFields`) must keep this exact order.
/// Untrusted: everything loaded from here is verified by `verify_attestation`.
#[derive(Deserialize, Serialize)]
pub struct AttestationCapsule {
    pub payload: [u8; 107],
    pub s_lo: Field,
    pub s_hi: Field,
    pub e_lo: Field,
    pub e_hi: Field,
}