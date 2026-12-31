use aztec::protocol::traits::{Deserialize, Serialize};

// 884 fields in SDK order. The trusted feed ID is a separate call argument.
#[derive(Deserialize, Serialize)]
pub struct VdiCapsule {
    pub header: [u8; 217],
    pub keys: [[Field; 2]; 5],
    pub indices: [u32; 3],
    pub limbs: [[Field; 4]; 3],
    pub value: [u8; 384],
    pub value_len: u16,
    pub manifest: [u8; 256],
    pub manifest_len: u16,
}
