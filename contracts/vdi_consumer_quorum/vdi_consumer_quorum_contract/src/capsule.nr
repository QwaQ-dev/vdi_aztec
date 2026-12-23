use aztec::protocol::traits::{Deserialize, Serialize};
use vdi_verifier::{N_OPERATORS, THRESHOLD};

/// Slot in the PXE capsule store for the quorum attestation. Deliberately different from the
/// single-signer slot (1) so the two layouts can never be confused.
pub global VDI_QUORUM_SLOT: Field = 2;

/// Serialized 1:1 as 132 Fields, in this exact order:
///   payload[107]            one byte per Field
///   operators_x[5]          x of the operator keys, in operator-set order
///   operators_y[5]          y of the operator keys
///   sig_index[3]            strictly increasing positions of the signers in the set
///   sig_s_lo[3] sig_s_hi[3] 128-bit limbs of the Schnorr s of each signature
///   sig_e_lo[3] sig_e_hi[3] 128-bit limbs of the Schnorr e of each signature
///
/// The Go side is `quorum.CapsuleFields` (internal/quorum/noir.go); the TypeScript SDK must
/// write the same order. Untrusted: everything loaded from here is verified by
/// `verify_quorum_attestation`, and the operator keys are checked against the stored commitment.
#[derive(Deserialize, Serialize)]
pub struct QuorumCapsule {
    pub payload: [u8; 107],
    pub operators_x: [Field; N_OPERATORS],
    pub operators_y: [Field; N_OPERATORS],
    pub sig_index: [u32; THRESHOLD],
    pub sig_s_lo: [Field; THRESHOLD],
    pub sig_s_hi: [Field; THRESHOLD],
    pub sig_e_lo: [Field; THRESHOLD],
    pub sig_e_hi: [Field; THRESHOLD],
}
