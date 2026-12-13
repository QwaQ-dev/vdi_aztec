use aztec::protocol::address::AztecAddress;
use aztec::test::helpers::test_environment::TestEnvironment;
use vdi_consumer_contract::Main;
use vdi_consumer_contract::capsule::{AttestationCapsule, VDI_ATTESTATION_SLOT};
use aztec::oracle::capsules;
// ---------------------------------------------------------------------------
// Constants (vectors from oracle/cmd/genconsumer, test key, ETH/USD)
// ---------------------------------------------------------------------------

global PK_X: Field = 0x1634bc3810b6fd67be0dfdad46e401c13aa8c14aec945502b4865bd82aafa7c2;
global PK_Y: Field = 0x2373408df2afed7a50250efbd0eb7e31e5f2bdd945246f318390c1d8e634600f;

// Generator of Grumpkin: a valid point that is not the operator key
global OTHER_PK_X: Field = 1;
global OTHER_PK_Y: Field = 0x0000000000000002cf135e7506a45d632d270d45f1181294833fc48d823f272c;

global FEED_ID: Field = 0xd3ab6e05c4721ca257dc0c7bf211254a85ad26a586561fc9d0f1695ce8f8b0;
global DECIMALS: u8 = 8;
global OPERATOR_SET_ID: u32 = 1;
global MAX_AGE: u64 = 30;

// observed_at = BASE, issued_at = BASE + 3, valid_until = BASE + 60 (SHORT: BASE + 20).
// BASE is far in the future so the env's default clock is always below it.
global BASE: u64 = 4_000_000_000;

// R100: round=100 valid_until=BASE+60
global R100_S_LO: Field = 0x9f04a97ad364d06943d87bfe54d4f0fd;
global R100_S_HI: Field = 0x12997cfc91be77b81b93baa34b4ac2a1;
global R100_E_LO: Field = 0xa6d6fda61faec9992e1947ef2f6ff6e2;
global R100_E_HI: Field = 0x213cb0598a514989df71955910fe1d70;

// R101: round=101 valid_until=BASE+60
global R101_S_LO: Field = 0xcd2d27ba9feac60da582c0e35b8801de;
global R101_S_HI: Field = 0x1c158c52274cb688eaa2bfc6ac2a59ff;
global R101_E_LO: Field = 0xd30f54e2fe4c7ef7694ecf2bf70f7cb1;
global R101_E_HI: Field = 0x0398c23338ae160f7a95ae3bc7400545;

// R99: round=99 valid_until=BASE+60
global R99_S_LO: Field = 0xbce47da396bf43ab2392ba3d067b45b9;
global R99_S_HI: Field = 0x03ab2c0b46d81df3292b72051c980e6d;
global R99_E_LO: Field = 0x1b2987b8c16f08e563fe2cc20859342d;
global R99_E_HI: Field = 0x117343b9219a93803ef78db4f271c87f;

// R0: round=0 valid_until=BASE+60
global R0_S_LO: Field = 0xca1a763c18cdb24d1dc2b9a84435a71e;
global R0_S_HI: Field = 0x25fd4773c195c1570613b6712875257c;
global R0_E_LO: Field = 0xa4acb36e427abbcef1dfa69ef05edb69;
global R0_E_HI: Field = 0x2a767933708eb3f9e06df14e4d776b12;

// SHORT: round=200 valid_until=BASE+20
global SHORT_S_LO: Field = 0xf997b480d16310e82b013b462fffbf51;
global SHORT_S_HI: Field = 0x2a6099763d614b824700ada6a34c1648;
global SHORT_E_LO: Field = 0x8a97f0c97ae5f5a65d5698d58a83af40;
global SHORT_E_HI: Field = 0x20ca5c9e20f2629d0bef84380534a6af;

// base payload (R100)
fn base_payload() -> [u8; 107] {
    [
        86, 68, 73, 45, 65, 84, 84, 69, 83, 84, 45, 86, 49, 0, 0, 0, 1, 0, 211, 171, 110, 5, 196,
        114, 28, 162, 87, 220, 12, 123, 242, 17, 37, 74, 133, 173, 38, 165, 134, 86, 31, 201, 208,
        241, 105, 92, 232, 248, 176, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 74, 129, 124, 128, 0, 8, 0, 0,
        0, 0, 238, 107, 40, 0, 0, 0, 0, 0, 238, 107, 40, 3, 0, 0, 0, 0, 238, 107, 40, 60, 0, 0, 0,
        0, 0, 0, 0, 100, 3, 0, 0, 0, 12, 0, 0, 0, 1,
    ]
}

/// Same payload with valid_until (bytes 82..90) and round_id (bytes 90..98) replaced.
fn payload_with(round_id: u64, valid_until: u64) -> [u8; 107] {
    let mut p = base_payload();
    let valid_bytes: [u8; 8] = (valid_until as Field).to_be_bytes();
    let round_bytes: [u8; 8] = (round_id as Field).to_be_bytes();
    for i in 0..8 {
        p[82 + i] = valid_bytes[i];
        p[90 + i] = round_bytes[i];
    }
    p
}

struct Signed {
    payload: [u8; 107],
    s_lo: Field,
    s_hi: Field,
    e_lo: Field,
    e_hi: Field,
}

fn r100() -> Signed {
    Signed {
        payload: payload_with(100, BASE + 60),
        s_lo: R100_S_LO,
        s_hi: R100_S_HI,
        e_lo: R100_E_LO,
        e_hi: R100_E_HI,
    }
}

fn r101() -> Signed {
    Signed {
        payload: payload_with(101, BASE + 60),
        s_lo: R101_S_LO,
        s_hi: R101_S_HI,
        e_lo: R101_E_LO,
        e_hi: R101_E_HI,
    }
}

fn r99() -> Signed {
    Signed {
        payload: payload_with(99, BASE + 60),
        s_lo: R99_S_LO,
        s_hi: R99_S_HI,
        e_lo: R99_E_LO,
        e_hi: R99_E_HI,
    }
}

fn r0() -> Signed {
    Signed {
        payload: payload_with(0, BASE + 60),
        s_lo: R0_S_LO,
        s_hi: R0_S_HI,
        e_lo: R0_E_LO,
        e_hi: R0_E_HI,
    }
}

fn short() -> Signed {
    Signed {
        payload: payload_with(200, BASE + 20),
        s_lo: SHORT_S_LO,
        s_hi: SHORT_S_HI,
        e_lo: SHORT_E_LO,
        e_hi: SHORT_E_HI,
    }
}

// ---------------------------------------------------------------------------
// Setup / helpers
// ---------------------------------------------------------------------------


unconstrained fn store_capsule(contract_address: AztecAddress, scope: AztecAddress, a: Signed) {
    capsules::store(
        contract_address,
        VDI_ATTESTATION_SLOT,
        AttestationCapsule {
            payload: a.payload,
            s_lo: a.s_lo,
            s_hi: a.s_hi,
            e_lo: a.e_lo,
            e_hi: a.e_hi,
        },
        scope,
    );
}

/// Mines a block at `now`, stores the attestation as a capsule for `from`, then consumes it.
/// Time only moves forward, so calls inside one test must use increasing `now`.
unconstrained fn consume_at(
    env: TestEnvironment,
    from: AztecAddress,
    contract_address: AztecAddress,
    now: u64,
    a: Signed,
) {
    env.mine_block_at(now);
    store_capsule(contract_address, from, a);
    let _price = env.call_private(
        from,
        Main::at(contract_address).verify_and_consume_from_capsule(),
    );
}

/// Legacy args path.
unconstrained fn consume_args_at(
    env: TestEnvironment,
    from: AztecAddress,
    contract_address: AztecAddress,
    now: u64,
    a: Signed,
) {
    env.mine_block_at(now);
    env.call_private(
        from,
        Main::at(contract_address).verify_and_consume(a.payload, a.s_lo, a.s_hi, a.e_lo, a.e_hi),
    );
}

unconstrained fn setup_with(
    public_key_x: Field,
    public_key_y: Field,
    feed_id: Field,
    decimals: u8,
    operator_set_id: u32,
    max_age: u64,
) -> (TestEnvironment, AztecAddress, AztecAddress) {
    let mut env = TestEnvironment::new();
    let deployer = env.create_light_account();

    let contract_address = env.deploy("@vdi_consumer_contract/Main")
        .with_private_initializer(
            deployer,
            Main::interface().constructor(
                public_key_x,
                public_key_y,
                feed_id,
                decimals,
                operator_set_id,
                max_age,
            ),
        );

    (env, contract_address, deployer)
}

unconstrained fn setup() -> (TestEnvironment, AztecAddress, AztecAddress) {
    setup_with(
        PK_X,
        PK_Y,
        FEED_ID,
        DECIMALS,
        OPERATOR_SET_ID,
        MAX_AGE,
    )
}

// ---------------------------------------------------------------------------
// Constructor
// ---------------------------------------------------------------------------

#[test]
unconstrained fn test_constructor() {
    let mut env = TestEnvironment::new();
    let deployer = env.create_light_account();

    let _contract_address = env.deploy("@vdi_consumer_contract/Main").with_private_initializer(
        deployer,
        Main::interface().constructor(1, 2, 3, 8, 1, 60),
    );
}

#[test]
unconstrained fn test_constructor_with_real_config() {
    let (_env, _contract_address, _deployer) = setup();
}

// ---------------------------------------------------------------------------
// Happy path
// ---------------------------------------------------------------------------

#[test]
unconstrained fn test_valid_attestation() {
    let (env, contract_address, deployer) = setup();
    consume_at(env, deployer, contract_address, BASE + 10, r100());
}

// ---------------------------------------------------------------------------
// Freshness: now < valid_until and now <= observed_at + max_age
// Each rejection test has an accepting neighbour one second earlier.
// ---------------------------------------------------------------------------

#[test]
unconstrained fn test_accepts_at_max_age_boundary() {
    // age == MAX_AGE (30) is still fine
    let (env, contract_address, deployer) = setup();
    consume_at(env, deployer, contract_address, BASE + MAX_AGE, r100());
}

#[test(should_fail)]
unconstrained fn test_rejects_older_than_max_age() {
    // age == MAX_AGE + 1; valid_until (BASE + 60) is still in the future → only max_age can fail
    let (env, contract_address, deployer) = setup();
    consume_at(env, deployer, contract_address, BASE + MAX_AGE + 1, r100());
}

#[test]
unconstrained fn test_accepts_one_second_before_expiry() {
    // SHORT: valid_until = BASE + 20, age 19 <= MAX_AGE
    let (env, contract_address, deployer) = setup();
    consume_at(env, deployer, contract_address, BASE + 19, short());
}

#[test(should_fail)]
unconstrained fn test_rejects_at_valid_until() {
    // now == valid_until → expired; age 20 <= MAX_AGE → only expiry can fail
    let (env, contract_address, deployer) = setup();
    consume_at(env, deployer, contract_address, BASE + 20, short());
}

#[test(should_fail)]
unconstrained fn test_rejects_long_after_expiry() {
    let (env, contract_address, deployer) = setup();
    consume_at(env, deployer, contract_address, BASE + 1000, short());
}

#[test]
unconstrained fn test_accepts_attestation_observed_in_the_future() {
    // Chain time may lag the operator clock: now < observed_at must not be rejected
    let (env, contract_address, deployer) = setup();
    consume_at(env, deployer, contract_address, BASE - 5, r100());
}

// ---------------------------------------------------------------------------
// Rounds / replay
// ---------------------------------------------------------------------------

#[test]
unconstrained fn test_round_may_increase() {
    let (env, contract_address, deployer) = setup();
    consume_at(env, deployer, contract_address, BASE + 10, r100());
    consume_at(env, deployer, contract_address, BASE + 11, r101());
}

#[test(should_fail)]
unconstrained fn test_lower_round_rejected() {
    let (env, contract_address, deployer) = setup();
    consume_at(env, deployer, contract_address, BASE + 10, r101());
    consume_at(env, deployer, contract_address, BASE + 11, r99());
}

#[test(should_fail)]
unconstrained fn test_round_zero_rejected() {
    let (env, contract_address, deployer) = setup();
    consume_at(env, deployer, contract_address, BASE + 10, r0());
}

// ---------------------------------------------------------------------------
// Config mismatch
// ---------------------------------------------------------------------------

#[test(should_fail)]
unconstrained fn test_wrong_feed_id_rejected() {
    let (env, contract_address, deployer) =
        setup_with(PK_X, PK_Y, FEED_ID + 1, DECIMALS, OPERATOR_SET_ID, MAX_AGE);
    consume_at(env, deployer, contract_address, BASE + 10, r100());
}

#[test(should_fail)]
unconstrained fn test_wrong_decimals_rejected() {
    let (env, contract_address, deployer) =
        setup_with(PK_X, PK_Y, FEED_ID, DECIMALS + 1, OPERATOR_SET_ID, MAX_AGE);
    consume_at(env, deployer, contract_address, BASE + 10, r100());
}

#[test(should_fail)]
unconstrained fn test_wrong_operator_set_rejected() {
    let (env, contract_address, deployer) =
        setup_with(PK_X, PK_Y, FEED_ID, DECIMALS, OPERATOR_SET_ID + 1, MAX_AGE);
    consume_at(env, deployer, contract_address, BASE + 10, r100());
}

#[test(should_fail)]
unconstrained fn test_wrong_public_key_rejected() {
    let (env, contract_address, deployer) = setup_with(
        OTHER_PK_X,
        OTHER_PK_Y,
        FEED_ID,
        DECIMALS,
        OPERATOR_SET_ID,
        MAX_AGE,
    );
    consume_at(env, deployer, contract_address, BASE + 10, r100());
}

// ---------------------------------------------------------------------------
// Tampering
// ---------------------------------------------------------------------------

#[test(should_fail)]
unconstrained fn test_tampered_value_rejected() {
    let (env, contract_address, deployer) = setup();
    let mut a = r100();
    a.payload[60] = a.payload[60] ^ 1;
    consume_at(env, deployer, contract_address, BASE + 10, a);
}

#[test(should_fail)]
unconstrained fn test_tampered_round_id_rejected() {
    // round 100 signature on a payload that claims round 101
    let (env, contract_address, deployer) = setup();
    let mut a = r100();
    a.payload = payload_with(101, BASE + 60);
    consume_at(env, deployer, contract_address, BASE + 10, a);
}

#[test(should_fail)]
unconstrained fn test_tampered_valid_until_rejected() {
    // SHORT signature, payload stretched to BASE + 60 to dodge expiry
    let (env, contract_address, deployer) = setup();
    let mut a = short();
    a.payload = payload_with(200, BASE + 60);
    consume_at(env, deployer, contract_address, BASE + 25, a);
}

#[test(should_fail)]
unconstrained fn test_wrong_domain_rejected() {
    let (env, contract_address, deployer) = setup();
    let mut a = r100();
    a.payload[0] = 87;
    consume_at(env, deployer, contract_address, BASE + 10, a);
}

#[test(should_fail)]
unconstrained fn test_wrong_version_rejected() {
    let (env, contract_address, deployer) = setup();
    let mut a = r100();
    a.payload[16] = 2;
    consume_at(env, deployer, contract_address, BASE + 10, a);
}

#[test(should_fail)]
unconstrained fn test_zero_value_rejected() {
    let (env, contract_address, deployer) = setup();
    let mut a = r100();
    for i in 49..65 {
        a.payload[i] = 0;
    }
    consume_at(env, deployer, contract_address, BASE + 10, a);
}

#[test(should_fail)]
unconstrained fn test_swapped_s_and_e_rejected() {
    let (env, contract_address, deployer) = setup();
    let mut a = r100();
    a.s_lo = R100_E_LO;
    a.s_hi = R100_E_HI;
    a.e_lo = R100_S_LO;
    a.e_hi = R100_S_HI;
    consume_at(env, deployer, contract_address, BASE + 10, a);
}

#[test(should_fail)]
unconstrained fn test_corrupted_signature_rejected() {
    let (env, contract_address, deployer) = setup();
    let mut a = r100();
    a.s_lo = a.s_lo + 1;
    consume_at(env, deployer, contract_address, BASE + 10, a);
}

// ---------------------------------------------------------------------------
// Access control
// ---------------------------------------------------------------------------

#[test(should_fail)]
unconstrained fn test_initialize_cannot_be_called_externally() {
    let (env, contract_address, deployer) = setup();
    env.call_public(
        deployer,
        Main::at(contract_address)._initialize(
            PK_X,
            PK_Y,
            FEED_ID,
            DECIMALS,
            OPERATOR_SET_ID,
            MAX_AGE,
        ),
    );
}

#[test(should_fail)]
unconstrained fn test_consume_round_cannot_be_called_externally() {
    // Time and arguments are valid, so only only_self can reject this
    let (env, contract_address, deployer) = setup();
    env.mine_block_at(BASE + 10);
    env.call_public(
        deployer,
        Main::at(contract_address)._consume_round(FEED_ID, 999_999, BASE, BASE + 60),
    );
}

#[test]
unconstrained fn test_same_round_accepted_again() {
    // Several users may consume the same round; only a rollback to an older round is rejected.
    let (env, contract_address, deployer) = setup();
    consume_at(env, deployer, contract_address, BASE + 10, r100());
    consume_at(env, deployer, contract_address, BASE + 11, r100());
}

// ---------------------------------------------------------------------------
// Capsule delivery
// ---------------------------------------------------------------------------

#[test]
unconstrained fn test_args_path_still_works() {
    let (env, contract_address, deployer) = setup();
    consume_args_at(env, deployer, contract_address, BASE + 10, r100());
}

#[test]
unconstrained fn test_capsule_path_returns_the_signed_value() {
    let (env, contract_address, deployer) = setup();
    env.mine_block_at(BASE + 10);
    store_capsule(contract_address, deployer, r100());
    let price = env.call_private(
        deployer,
        Main::at(contract_address).verify_and_consume_from_capsule(),
    );
    assert_eq(price, 320_000_000_000 as u128); // 3200.00000000 with 8 decimals, from the vector payload
}

#[test(should_fail)]
unconstrained fn test_missing_capsule_rejected() {
    let (env, contract_address, deployer) = setup();
    env.mine_block_at(BASE + 10);
    env.call_private(deployer, Main::at(contract_address).verify_and_consume_from_capsule());
}

#[test(should_fail)]
unconstrained fn test_capsule_in_other_scope_rejected() {
    // The capsule exists, but under another account's scope.
    let (mut env, contract_address, deployer) = setup();
    let other = env.create_light_account();
    env.mine_block_at(BASE + 10);
    store_capsule(contract_address, other, r100());
    env.call_private(deployer, Main::at(contract_address).verify_and_consume_from_capsule());
}