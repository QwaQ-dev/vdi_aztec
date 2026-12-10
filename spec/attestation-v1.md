# Attestation v1

Status: **draft v1**. Defines the exact bytes an operator signs, how they are hashed, and the signature scheme. [`vectors.json`](vectors.json) is the **normative** test data: Go, TypeScript and Noir must reproduce it exactly.

## Summary of the scheme

```
payload   = 107-byte canonical encoding of the attestation fields          (below)
message   = Poseidon2( pack31(payload) )                                   (one BN254 Field)
signature = Schnorr over Grumpkin, challenge hashed with Poseidon2         (noir-lang/schnorr v0.4.0)
```

Everything after the encoding is native to Aztec/Noir (BN254 Field, Poseidon2, Grumpkin), which keeps in-circuit verification cheap.

## Fields

| # | Field | Type | Bytes | Notes |
|---|---|---|---|---|
| 1 | `version` | u8 | 1 | MUST be `1` |
| 2 | `feed_id` | Field (BN254) | 32 | see [Feed ID](#feed-id) |
| 3 | `value` | u128 | 16 | price × 10^decimals, MUST be > 0 |
| 4 | `decimals` | u8 | 1 | fixed per feed, checked against the contract's expectation |
| 5 | `observed_at` | u64 | 8 | unix seconds, when the aggregated price was observed |
| 6 | `issued_at` | u64 | 8 | unix seconds, when the operator signed. `>= observed_at` |
| 7 | `valid_until` | u64 | 8 | unix seconds. `> issued_at` |
| 8 | `round_id` | u64 | 8 | strictly increasing per (`operator_set_id`, `feed_id`) |
| 9 | `source_count` | u8 | 1 | sources used after outlier filtering, MUST be >= 1 |
| 10 | `spread_bps` | u32 | 4 | (max−min)/median in basis points |
| 11 | `operator_set_id` | u32 | 4 | selects the trusted key set stored in the contract |

The signature and the public key are **not** part of the payload. The verifying key comes from contract state, never from the capsule.

## Payload layout

```
payload = DOMAIN || version || feed_id || value || decimals
          || observed_at || issued_at || valid_until || round_id
          || source_count || spread_bps || operator_set_id
```

- All integers are **big-endian**, fixed width, no padding between fields, no length prefixes.
- `DOMAIN` = ASCII `VDI-ATTEST-V1` followed by 3 zero bytes (16 bytes, hex `5644492d4154544553542d5631000000`).
- Total length is always **107 bytes**. A verifier MUST reject any other length.

## Message (digest)

1. Split `payload` into big-endian chunks of 31 bytes: three chunks of 31 bytes and a last chunk of 14 bytes, giving **4 field elements** (each chunk is below 2^248, so no reduction occurs; the length is fixed, so the packing is injective).
2. `message = Poseidon2::hash([f0, f1, f2, f3], 4)`: the Poseidon2 of `noir-lang/poseidon` v0.4.0 / Barretenberg (BN254, t=4, rate 3, 8 full + 56 partial rounds, capacity element `len << 64`).

Example (`eth_usd_basic`): `0x05b1abd35274e8c53cbd93b3ebfccbd94a8b26e427ce9ec817dbabf60f1e4b9b`.

## Signature: Schnorr on Grumpkin

Identical to `noir-lang/schnorr` v0.4.0 (which mirrors Barretenberg's native implementation). Curve `y² = x³ − 17` over the BN254 scalar field, generator `G` as in Noir's `EmbeddedCurvePoint::generator()`, group order = BN254 base field modulus `n`.

- Key: secret `sk ∈ [1, n)`, public `P = sk·G` (affine `x`, `y`).
- Challenge: `e = Poseidon2([DST, R.x, P.x, P.y, message], 5)` with
  `DST = 0x024c76938ed06b8ec1d9094b1013d190baa4011372f0604643bda812a63b832e` (`Poseidon2` of the string `schnorr_grumpkin_poseidon2`, little-endian packed).
- Sign: choose nonce `k`, `R = k·G`, `e` as above, `s = k − e·sk mod n`. Signature is `(s, e)`; both MUST be non-zero.
- Verify: `R = s·G + e·P`, `R` not at infinity, `e == Poseidon2(...)`, `P` on the curve.

Wire format: signature = `s` (32 bytes BE) ‖ `e` (32 bytes BE); public key = `x` ‖ `y` (64 bytes BE). Noir takes each scalar as two 128-bit limbs: `lo = v mod 2^128`, `hi = v >> 128`.

The nonce is not part of the consensus rules; any secure nonce works. The reference signer derives it deterministically (`SHA-256("VDI-SCHNORR-NONCE-V1" ‖ sk ‖ msg ‖ ctr) mod n`) so test vectors are reproducible. The reference Go signer is **not constant-time** and is for the PoC only.

## Feed ID

```
feed_id = big_endian_int( SHA-256( utf8(feed_name) )[0..31] )   // first 31 bytes
```

Dropping the last byte keeps the value below 2^248, so it always fits in a `Field`. `feed_name` is the exact, case-sensitive string used in `oracle/internal/config/feeds.go` (for example `ETH/USD`).

## Fixed-point conversion

- `value = round_half_even( price × 10^decimals )`
- `spread_bps = round_half_even( spread_pct × 100 )`

Both are computed in **exact arithmetic on the float64's binary value** (Go: `big.Rat` from `SetFloat64`), not with float multiplication. This is deliberately literal: for example `spread_pct = 0.005` yields `1` bps because `0.005` is slightly above one half-unit in binary.

## Encoder rules (MUST reject)

An encoder refuses to produce a payload when any of these hold:

- `version != 1`
- `value == 0` or `value >= 2^128`
- `price` is `<= 0`, NaN or Inf
- `source_count == 0`
- `issued_at < observed_at`
- `valid_until <= issued_at`

## What the contract checks

Implemented in later stages; listed so the Noir side stays aligned:

1. Signature valid under the trusted key for `operator_set_id`.
2. `feed_id` and `decimals` equal what the consuming contract expects.
3. `issued_at <= now < valid_until` and `now - observed_at <= max_age`.
4. `round_id` greater than the last accepted round (replay protection).
5. `value` within any bounds the app requires.

## Test data and how it is checked

[`vectors.json`](vectors.json) is generated by `go run ./oracle/cmd/genvectors > spec/vectors.json` and contains, for each valid vector: attestation fields, `payload_hex`, `digest_hex` (the Poseidon2 message), and a signature `(s, e)` under the test key (TEST ONLY secret key listed in the file).

- Go: `go test ./internal/attest` recomputes payload, digest and signature and verifies them.
- Noir: `nargo execute` accepts the vector signature and rejects a changed message (bench package `schnorr_go_signed`).
- The first payload encoding was cross-checked against an independent implementation before it was frozen.

Pinned toolchain for these vectors: nargo 1.0.0, bb 6.0.0 (Aztec 6.0.0), `noir-lang/schnorr` v0.4.0, `noir-lang/poseidon` v0.4.0.

## Measured cost (informative)

UltraHonk gate counts, standalone circuits, nargo 1.0.0 / bb 6.0.0:

| Circuit | Gates |
|---|---|
| Poseidon2 digest of the payload (4 fields) | 385 |
| Schnorr/Grumpkin verification | 4 155 |
| **Total (this scheme)** | **≈ 4 540** |
| For comparison: SHA-256 + ECDSA secp256k1 | 51 051 (SHA-256 alone: 33 944) |

Cost inside an Aztec contract (capsule read, state read, kernel) has not been measured yet.

## Open decisions

1. **Chain/network binding**: there is no `chain_id` in the payload. Wrong-network rejection currently relies on the `operator_set_id` to key mapping per deployment. Adding `chain_id` is a **v2** change (new `DOMAIN`).
2. **Quorum (3-of-5)**: N signatures over the *same* message, no payload change. Verification cost scales roughly linearly with N for the signature part; the digest is computed once.
3. **Constant-time signing**: the Go reference signer is not constant-time; a production signer needs a hardened implementation or an HSM-backed path.
4. **Library pinning**: the Schnorr and Poseidon2 definitions above follow `noir-lang/schnorr` v0.4.0 and `noir-lang/poseidon` v0.4.0; an upgrade of either requires re-running the vectors.
