// Deterministic TEST vectors: public test keys, worthless.
use aztec::oracle::capsules;
use aztec::protocol::address::AztecAddress;
use aztec::test::helpers::test_environment::TestEnvironment;
use vdi_consumer_quorum_contract::VdiQuorumConsumer;
use vdi_consumer_quorum_contract::capsule::{QuorumCapsule, VDI_QUORUM_SLOT};

global BASE: u64 = 4000000000;
global COMMITMENT: Field = 0x246b12e4c1b30f22e1ad8eba3adc8d39e72b2f03b7aff684876fc7a95693b34b;
global BTC: Field = 0x007b4c9651c426361ed0e6bd9a9b3e70d71ec9507686a12b899c50c1faba8db9;
global ETH: Field = 0x00d3ab6e05c4721ca257dc0c7bf211254a85ad26a586561fc9d0f1695ce8f8b0;
global SOL: Field = 0x002efdfc62e56a3c17d9ac35a4259b14917250ee3937edc13bbc68b262c37725;

fn btc99() -> QuorumCapsule {
    QuorumCapsule {
        payload: [86, 68, 73, 45, 65, 84, 84, 69, 83, 84, 45, 86, 49, 0, 0, 0, 1, 0, 123, 76, 150, 81, 196, 38, 54, 30, 208, 230, 189, 154, 155, 62, 112, 215, 30, 201, 80, 118, 134, 161, 43, 137, 156, 80, 193, 250, 186, 141, 185, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 8, 47, 121, 205, 144, 0, 8, 0, 0, 0, 0, 238, 107, 40, 0, 0, 0, 0, 0, 238, 107, 40, 3, 0, 0, 0, 0, 238, 107, 40, 60, 0, 0, 0, 0, 0, 0, 0, 99, 3, 0, 0, 0, 12, 0, 0, 0, 100],
        operators_x: [0x1701ada478881c05b73251e3e66d88efed35a6223dd9f990c7ae55c59814e1e2, 0x200561b708001381ddc09a20b5a28fea37ef13423ad98fe817aa06b8ef9ac2dd, 0x2f80cea2537e319fd94bfd328128cb73a55b40d085fdf1252aad52b9cc8cafb6, 0x0521ba689190244f1ba04821c38ebb7c396e19fa3af1078954f022a0a73196fe, 0x03b52c545ecb7c49e43da76c7eea7785500f47483855bf0a43daaac33ed03b07],
        operators_y: [0x0ab338c85682dfc334fccc8121a18c048c0ec7e56b10fe51e6443f16c69cdc81, 0x05eadd061ac5a6580d86d1ff20db561ea37f24915e044b1edf17ec864d8249ce, 0x245d41c36325740f5ff16096e3be99e4c9d483f639b1dbb4805a9efdf8f89807, 0x2ee78a4207ead8173452a7e5f6b049d361dcbcf95ae26e3d6fb02e6570097ce4, 0x0ffe134ae39669170d0f79432541c236a41455356ecb3fd7d472220d8674e9ae],
        sig_index: [0, 2, 4],
        sig_s_lo: [0x00000000000000000000000000000000729f01558441f87b50e5194df7096d1e, 0x00000000000000000000000000000000f7dc2c6086f9bb8f04749cc9d9101d29, 0x0000000000000000000000000000000065187a4952581c68d60020bd5a033ab6],
        sig_s_hi: [0x0000000000000000000000000000000010a8f10a7265aaf45926910ff525e96c, 0x0000000000000000000000000000000016b7b86cd8eadc0318253b4b6eb6c2b9, 0x000000000000000000000000000000000c94d049f852d37441d8e9081ae20678],
        sig_e_lo: [0x00000000000000000000000000000000ff56f63c69c21d4a333c416bbfd19d30, 0x00000000000000000000000000000000b851f6f42e6fe34857ccfd254a09bced, 0x00000000000000000000000000000000fdb6ad0c53ffc57ad17049f8914305c7],
        sig_e_hi: [0x000000000000000000000000000000001b352bf7fee6f920c9ed725c2fdf0408, 0x000000000000000000000000000000002f5cf21568f3ea279f5f4989b8c9d2cd, 0x00000000000000000000000000000000262e94bedc1593b7a243492a43dbd81d],
    }
}

fn btc100() -> QuorumCapsule {
    QuorumCapsule {
        payload: [86, 68, 73, 45, 65, 84, 84, 69, 83, 84, 45, 86, 49, 0, 0, 0, 1, 0, 123, 76, 150, 81, 196, 38, 54, 30, 208, 230, 189, 154, 155, 62, 112, 215, 30, 201, 80, 118, 134, 161, 43, 137, 156, 80, 193, 250, 186, 141, 185, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 8, 47, 127, 195, 113, 0, 8, 0, 0, 0, 0, 238, 107, 40, 0, 0, 0, 0, 0, 238, 107, 40, 3, 0, 0, 0, 0, 238, 107, 40, 60, 0, 0, 0, 0, 0, 0, 0, 100, 3, 0, 0, 0, 12, 0, 0, 0, 100],
        operators_x: [0x1701ada478881c05b73251e3e66d88efed35a6223dd9f990c7ae55c59814e1e2, 0x200561b708001381ddc09a20b5a28fea37ef13423ad98fe817aa06b8ef9ac2dd, 0x2f80cea2537e319fd94bfd328128cb73a55b40d085fdf1252aad52b9cc8cafb6, 0x0521ba689190244f1ba04821c38ebb7c396e19fa3af1078954f022a0a73196fe, 0x03b52c545ecb7c49e43da76c7eea7785500f47483855bf0a43daaac33ed03b07],
        operators_y: [0x0ab338c85682dfc334fccc8121a18c048c0ec7e56b10fe51e6443f16c69cdc81, 0x05eadd061ac5a6580d86d1ff20db561ea37f24915e044b1edf17ec864d8249ce, 0x245d41c36325740f5ff16096e3be99e4c9d483f639b1dbb4805a9efdf8f89807, 0x2ee78a4207ead8173452a7e5f6b049d361dcbcf95ae26e3d6fb02e6570097ce4, 0x0ffe134ae39669170d0f79432541c236a41455356ecb3fd7d472220d8674e9ae],
        sig_index: [0, 2, 4],
        sig_s_lo: [0x0000000000000000000000000000000036e4ea4e45eaf3312f0d488d6e99d620, 0x00000000000000000000000000000000ddb63464a4b8ad2425cadc7db66253a0, 0x000000000000000000000000000000005570cacfe2367517f85483193e412149],
        sig_s_hi: [0x0000000000000000000000000000000017fee2b549591fd7ab9497cbd9ac598c, 0x000000000000000000000000000000001044efa7287cbbadbf73d0791703833e, 0x0000000000000000000000000000000014e0b825a49d935f1e7fee249d22ecd5],
        sig_e_lo: [0x000000000000000000000000000000001c03a6937caf704075fb542710186678, 0x00000000000000000000000000000000c2f253201da1dd3a2313a1a00bbc7a28, 0x00000000000000000000000000000000be640d959d7feff8c3f0ad73e9c29c01],
        sig_e_hi: [0x00000000000000000000000000000000009d7ba4f6656b0c7e266b8f4b3a37c4, 0x000000000000000000000000000000001bbe2fa46b42a2afc876ae787a71d054, 0x00000000000000000000000000000000278ba5726a848ca20435eb7f522a61d9],
    }
}

fn btc101() -> QuorumCapsule {
    QuorumCapsule {
        payload: [86, 68, 73, 45, 65, 84, 84, 69, 83, 84, 45, 86, 49, 0, 0, 0, 1, 0, 123, 76, 150, 81, 196, 38, 54, 30, 208, 230, 189, 154, 155, 62, 112, 215, 30, 201, 80, 118, 134, 161, 43, 137, 156, 80, 193, 250, 186, 141, 185, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 8, 47, 133, 185, 82, 0, 8, 0, 0, 0, 0, 238, 107, 40, 0, 0, 0, 0, 0, 238, 107, 40, 3, 0, 0, 0, 0, 238, 107, 40, 60, 0, 0, 0, 0, 0, 0, 0, 101, 3, 0, 0, 0, 12, 0, 0, 0, 100],
        operators_x: [0x1701ada478881c05b73251e3e66d88efed35a6223dd9f990c7ae55c59814e1e2, 0x200561b708001381ddc09a20b5a28fea37ef13423ad98fe817aa06b8ef9ac2dd, 0x2f80cea2537e319fd94bfd328128cb73a55b40d085fdf1252aad52b9cc8cafb6, 0x0521ba689190244f1ba04821c38ebb7c396e19fa3af1078954f022a0a73196fe, 0x03b52c545ecb7c49e43da76c7eea7785500f47483855bf0a43daaac33ed03b07],
        operators_y: [0x0ab338c85682dfc334fccc8121a18c048c0ec7e56b10fe51e6443f16c69cdc81, 0x05eadd061ac5a6580d86d1ff20db561ea37f24915e044b1edf17ec864d8249ce, 0x245d41c36325740f5ff16096e3be99e4c9d483f639b1dbb4805a9efdf8f89807, 0x2ee78a4207ead8173452a7e5f6b049d361dcbcf95ae26e3d6fb02e6570097ce4, 0x0ffe134ae39669170d0f79432541c236a41455356ecb3fd7d472220d8674e9ae],
        sig_index: [0, 2, 4],
        sig_s_lo: [0x00000000000000000000000000000000210f6534204763ef2b07cf615ac0bf3e, 0x00000000000000000000000000000000f403493f6ef36d159b9d6a144f00bc72, 0x00000000000000000000000000000000e10aaa60323833bf2a76fa7ccb890eeb],
        sig_s_hi: [0x000000000000000000000000000000002e75d1f67a0f52aee0483094c82a0cb8, 0x0000000000000000000000000000000017598de546b88bd28620fbf13e537ff9, 0x0000000000000000000000000000000001feac0b9a2a378bbd099dbd03fa6dc5],
        sig_e_lo: [0x00000000000000000000000000000000d080b90aa419a6f7ad6228e032b31867, 0x00000000000000000000000000000000b013293aa2f2de881ee167f7d1af04f1, 0x000000000000000000000000000000003404f9077ead4a5697e32dd91f0e2efb],
        sig_e_hi: [0x000000000000000000000000000000000c24773713379f61db867eb8f1e54f4a, 0x00000000000000000000000000000000133fa167018706dff2f93ab74f37d275, 0x000000000000000000000000000000002bf3f9bb9a506903afa36c0273740135],
    }
}

fn eth100() -> QuorumCapsule {
    QuorumCapsule {
        payload: [86, 68, 73, 45, 65, 84, 84, 69, 83, 84, 45, 86, 49, 0, 0, 0, 1, 0, 211, 171, 110, 5, 196, 114, 28, 162, 87, 220, 12, 123, 242, 17, 37, 74, 133, 173, 38, 165, 134, 86, 31, 201, 208, 241, 105, 92, 232, 248, 176, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 74, 129, 124, 128, 0, 8, 0, 0, 0, 0, 238, 107, 40, 0, 0, 0, 0, 0, 238, 107, 40, 3, 0, 0, 0, 0, 238, 107, 40, 60, 0, 0, 0, 0, 0, 0, 0, 100, 3, 0, 0, 0, 12, 0, 0, 0, 100],
        operators_x: [0x1701ada478881c05b73251e3e66d88efed35a6223dd9f990c7ae55c59814e1e2, 0x200561b708001381ddc09a20b5a28fea37ef13423ad98fe817aa06b8ef9ac2dd, 0x2f80cea2537e319fd94bfd328128cb73a55b40d085fdf1252aad52b9cc8cafb6, 0x0521ba689190244f1ba04821c38ebb7c396e19fa3af1078954f022a0a73196fe, 0x03b52c545ecb7c49e43da76c7eea7785500f47483855bf0a43daaac33ed03b07],
        operators_y: [0x0ab338c85682dfc334fccc8121a18c048c0ec7e56b10fe51e6443f16c69cdc81, 0x05eadd061ac5a6580d86d1ff20db561ea37f24915e044b1edf17ec864d8249ce, 0x245d41c36325740f5ff16096e3be99e4c9d483f639b1dbb4805a9efdf8f89807, 0x2ee78a4207ead8173452a7e5f6b049d361dcbcf95ae26e3d6fb02e6570097ce4, 0x0ffe134ae39669170d0f79432541c236a41455356ecb3fd7d472220d8674e9ae],
        sig_index: [0, 2, 4],
        sig_s_lo: [0x0000000000000000000000000000000089cb7ae458196fde8c3f3365d90b181f, 0x00000000000000000000000000000000c4910d9b869be3df7a322d190b651dbf, 0x00000000000000000000000000000000e68af32e81864e7b36fd7db20ffca807],
        sig_s_hi: [0x000000000000000000000000000000002be2b0621b3cd1f4e94ca002615605dd, 0x0000000000000000000000000000000014c172d4f8f567711c4de037526b8af7, 0x00000000000000000000000000000000143e91c7cf98f0b50b5b99aabe508965],
        sig_e_lo: [0x0000000000000000000000000000000095396dd7e7911825699eb8a901110b60, 0x000000000000000000000000000000005407eb34d79f1812dde40569ad486959, 0x00000000000000000000000000000000d524014ac2824894e279439c772ee673],
        sig_e_hi: [0x000000000000000000000000000000001620da0ea258906e8576d4c6f223d628, 0x000000000000000000000000000000001f80bcf5104a083531a15a4cc795cd4b, 0x000000000000000000000000000000001a43045b11bd36d91189c41ecf8d2c9d],
    }
}

fn sol100() -> QuorumCapsule {
    QuorumCapsule {
        payload: [86, 68, 73, 45, 65, 84, 84, 69, 83, 84, 45, 86, 49, 0, 0, 0, 1, 0, 46, 253, 252, 98, 229, 106, 60, 23, 217, 172, 53, 164, 37, 155, 20, 145, 114, 80, 238, 57, 55, 237, 193, 59, 188, 104, 178, 98, 195, 119, 37, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 3, 126, 17, 214, 0, 8, 0, 0, 0, 0, 238, 107, 40, 0, 0, 0, 0, 0, 238, 107, 40, 3, 0, 0, 0, 0, 238, 107, 40, 60, 0, 0, 0, 0, 0, 0, 0, 100, 3, 0, 0, 0, 12, 0, 0, 0, 100],
        operators_x: [0x1701ada478881c05b73251e3e66d88efed35a6223dd9f990c7ae55c59814e1e2, 0x200561b708001381ddc09a20b5a28fea37ef13423ad98fe817aa06b8ef9ac2dd, 0x2f80cea2537e319fd94bfd328128cb73a55b40d085fdf1252aad52b9cc8cafb6, 0x0521ba689190244f1ba04821c38ebb7c396e19fa3af1078954f022a0a73196fe, 0x03b52c545ecb7c49e43da76c7eea7785500f47483855bf0a43daaac33ed03b07],
        operators_y: [0x0ab338c85682dfc334fccc8121a18c048c0ec7e56b10fe51e6443f16c69cdc81, 0x05eadd061ac5a6580d86d1ff20db561ea37f24915e044b1edf17ec864d8249ce, 0x245d41c36325740f5ff16096e3be99e4c9d483f639b1dbb4805a9efdf8f89807, 0x2ee78a4207ead8173452a7e5f6b049d361dcbcf95ae26e3d6fb02e6570097ce4, 0x0ffe134ae39669170d0f79432541c236a41455356ecb3fd7d472220d8674e9ae],
        sig_index: [0, 2, 4],
        sig_s_lo: [0x000000000000000000000000000000003395da8a6adab9a54e344090b2b92b4c, 0x0000000000000000000000000000000069799ebbecece6c1dec53637e9ebbf20, 0x00000000000000000000000000000000cc2509f72d274cf716c3f0935a337379],
        sig_s_hi: [0x000000000000000000000000000000002a35c5a4cb63380593cb74189289d3ab, 0x0000000000000000000000000000000015c0a8d6efdaec2bbc50c96aa2a7ccc6, 0x000000000000000000000000000000000c9eac62e252ba4698701ed4593a0ccd],
        sig_e_lo: [0x000000000000000000000000000000008875325de17b8c5e86c469b8d9c7037d, 0x000000000000000000000000000000009022b4379e67aa24254d41c06d74bc2e, 0x00000000000000000000000000000000229d538a588f28f614b1835665ffb016],
        sig_e_hi: [0x00000000000000000000000000000000097e8da2e32522a8aefdec5ad8686167, 0x000000000000000000000000000000000388977aa85aec7d262c22bb22591975, 0x0000000000000000000000000000000000595a5eb38f516650e5cb7007ed4d77],
    }
}

unconstrained fn setup() -> (TestEnvironment, AztecAddress, AztecAddress) {
    let mut env = TestEnvironment::new();
    let deployer = env.create_light_account();
    let contract_address = env.deploy("@vdi_consumer_quorum_contract/VdiQuorumConsumer").with_private_initializer(
        deployer,
        VdiQuorumConsumer::interface().constructor(COMMITMENT, BTC, ETH, 8, 100, 30),
    );
    (env, deployer, contract_address)
}

unconstrained fn consume(
    env: TestEnvironment,
    from: AztecAddress,
    c: AztecAddress,
    now: u64,
    feed: Field,
    cap: QuorumCapsule,
) -> u128 {
    env.mine_block_at(now);
    env.utility_context_at(c, |_context| {
        capsules::store(c, VDI_QUORUM_SLOT, cap, from);
    });
    env.call_private(from, VdiQuorumConsumer::at(c).verify_and_consume_from_capsule(feed))
}

unconstrained fn last(env: TestEnvironment, from: AztecAddress, c: AztecAddress, feed: Field) -> u64 {
    env.call_public(from, VdiQuorumConsumer::at(c).get_last_round_id(feed))
}

#[test]
unconstrained fn same_round_can_be_used_many_times() {
    let (env, user, c) = setup();
    let other = user;
    assert(consume(env, user, c, BASE + 4, BTC, btc100()) == 9000100000000);
    assert(consume(env, other, c, BASE + 8, BTC, btc100()) == 9000100000000);
    assert(consume(env, user, c, BASE + 12, BTC, btc100()) == 9000100000000);
    assert(last(env, user, c, BTC) == 100);
}

#[test]
unconstrained fn second_account_can_reuse_round() {
    let (env, user, c) = setup();
    let mut env2 = env;
    let second = env2.create_light_account();
    let _ = consume(env, user, c, BASE + 4, BTC, btc100());
    let _ = consume(env2, second, c, BASE + 8, BTC, btc100());
}

#[test]
unconstrained fn btc_and_eth_are_independent() {
    let (env, user, c) = setup();
    assert(consume(env, user, c, BASE + 4, BTC, btc101()) == 9000200000000);
    assert(consume(env, user, c, BASE + 8, ETH, eth100()) == 320000000000);
    assert(last(env, user, c, BTC) == 101);
    assert(last(env, user, c, ETH) == 100);
}

#[test]
unconstrained fn newer_round_is_accepted() {
    let (env, user, c) = setup();
    let _ = consume(env, user, c, BASE + 4, BTC, btc99());
    let _ = consume(env, user, c, BASE + 8, BTC, btc100());
    assert(last(env, user, c, BTC) == 100);
}

#[test(should_fail_with = "stale round")]
unconstrained fn older_round_is_rejected() {
    let (env, user, c) = setup();
    let _ = consume(env, user, c, BASE + 4, BTC, btc100());
    let _ = consume(env, user, c, BASE + 8, BTC, btc99());
}

#[test(should_fail_with = "unsupported feed")]
unconstrained fn third_feed_is_rejected() {
    let (env, user, c) = setup();
    let _ = consume(env, user, c, BASE + 4, SOL, sol100());
}

#[test(should_fail)]
unconstrained fn payload_of_other_feed_is_rejected() {
    let (env, user, c) = setup();
    let _ = consume(env, user, c, BASE + 4, BTC, eth100());
}

#[test(should_fail)]
unconstrained fn tampered_value_is_rejected() {
    let (env, user, c) = setup();
    let mut cap = btc100();
    cap.payload[64] = cap.payload[64] ^ 1;
    let _ = consume(env, user, c, BASE + 4, BTC, cap);
}

#[test(should_fail_with = "attestation expired")]
unconstrained fn expired_is_rejected() {
    let (env, user, c) = setup();
    let _ = consume(env, user, c, BASE + 60, BTC, btc100());
}

#[test(should_fail_with = "attestation too old")]
unconstrained fn too_old_is_rejected() {
    let (env, user, c) = setup();
    let _ = consume(env, user, c, BASE + 40, BTC, btc100());
}

#[test(should_fail_with = "feed ids must differ")]
unconstrained fn equal_feed_ids_are_rejected() {
    let mut env = TestEnvironment::new();
    let deployer = env.create_light_account();
    let _ = env.deploy("@vdi_consumer_quorum_contract/VdiQuorumConsumer").with_private_initializer(
        deployer,
        VdiQuorumConsumer::interface().constructor(COMMITMENT, BTC, BTC, 8, 100, 30),
    );
}
