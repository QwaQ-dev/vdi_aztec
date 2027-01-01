use aztec::macros::aztec;

#[aztec]
pub contract VdiExample {
    use aztec::{macros::functions::external, protocol::address::AztecAddress};
    use vdi_consumer_contract::VdiConsumer;
    global BTC: [u8; 32] = [0, 123, 76, 150, 81, 196, 38, 54, 30, 208, 230, 189, 154, 155, 62, 112, 215, 30, 201, 80, 118, 134, 161, 43, 137, 156, 80, 193, 250, 186, 141, 185];
    global ETH: [u8; 32] = [0, 211, 171, 110, 5, 196, 114, 28, 162, 87, 220, 12, 123, 242, 17, 37, 74, 133, 173, 38, 165, 134, 86, 31, 201, 208, 241, 105, 92, 232, 248, 176];

    // Demo only: applications making decisions must pin their trusted consumer.
    #[external("private")]
    fn prices(consumer: AztecAddress) -> (u64, u64) {
        let btc = self.call(VdiConsumer::at(consumer).consume_from_capsule(BTC));
        let eth = self.call(VdiConsumer::at(consumer).consume_from_capsule(ETH));
        (btc.0, eth.0)
    }
}
