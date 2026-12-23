# VDI quorum (3 of 5)

Five independent operators each observe prices on their own and sign **the same canonical
107-byte payload** with their own Schnorr key. A consumer accepts an attestation only if
at least 3 distinct operators of the trusted operator set signed it. Nobody - not the leader,
not the API server - is trusted for that.

## How a round works

1. **Slot.** `round_id = issued_at / tick` (default tick 5 min). The leader of a feed in a
   slot is `ops[(round + hash(feed)) mod 5]`, computed locally by everyone.
2. **Reports.** The leader asks the other operators for a signed observation. Each operator
   answers with ONE stored report per `(feed, round)`, however often it is asked.
3. **Proposal.** The leader sends the collected reports (>= 3). The payload is *derived*:
   value = median, observed_at = min, source_count = number of reports, spread_bps =
   (max-min)/median. The leader can choose which reports to include, never the number.
4. **Vote.** Every follower re-derives the payload, checks every report signature, compares
   the value with its **own** observation (default: refuse beyond 0.5%), then signs behind a
   persistent guard: *one payload per (operator set, feed, round)*, claimed in SQLite before
   the signature leaves the process.
5. **Certificate.** At 3 signatures the leader stores and broadcasts the certificate.

A failed slot is lost; the next slot has another leader. There is no view change. With
`ttl = 4 x tick` consumers survive two skipped slots in a row.

## Run it

```bash
# everything locally, simulated prices, no internet:
go run ./cmd/vdi-devnet -tick 5s
go run ./cmd/vdi-devnet -tick 5s -down 2,3      # two operators never start: still certifies
curl localhost:18081/v1/attestations/BTC/USD/latest
curl localhost:18081/v1/status
```

Real operators (one process, key, database and URL each):

```bash
go run ./cmd/genkey > /tmp/k.env      # secret -> VDI_OPERATOR_SK, PUBKEY_X/Y (stderr) -> operator_set.json
VDI_OPERATOR_SK=0x... go run ./cmd/vdi-node -id 1 -set operator_set.json \
    -listen :8081 -public :8080 -db node1.db -tick 5m -ttl 20m
```

* Use a **new `operator_set.json` id** (not the old single-signer set id).
* `-listen` serves `/p2p/*` (authenticated: only set members, signed, fresh). `-public`
  serves the read API. Without `-public` both share one port.
* Never share a database between operators; never copy the secret key anywhere else.
* Run NTP on every operator (`max-clock-skew` defaults to 30 s).
* The protocol has no TLS of its own. Put a TLS reverse proxy in front for anything public.

## Public API

Routes are the single-signer routes, unchanged:

```
GET /v1/attestations/{feed}/latest        GET /v1/attestations/{feed}/{round}
GET /v1/feeds   GET /v1/feeds/{feed}      GET /v1/operator-set   GET /v1/status   GET /health
```

```jsonc
{
  "feed": "BTC/USD", "value": "9000500000000", "decimals": 8, "round_id": 5999999,
  "observed_at": 1799999990, "issued_at": 1800000000, "valid_until": 1800001200,
  "operator_set_id": 100,
  "payload_hex": "…107 bytes…", "digest_hex": "0x…",
  "s": "0x…", "e": "0x…",            // LEGACY: first signature, kept so old JSON parsers do not break.
                                      // Proves nothing alone; the set id differs, so old verifiers fail closed.
  "source_count": 5, "spread_bps": 11, "threshold": 3,   // threshold is informational
  "signatures": [ { "signer_id": 1, "s": "0x…", "e": "0x…" }, … ]
}
```

## What a consumer must verify (any language)

1. Take the operator set (ids, public keys, threshold) from a source **you** trust, not from the API.
2. `payload_hex` must equal the canonical encoding of the human-readable fields
   (`operator_set_id` included) - reject otherwise.
3. `digest = Poseidon2(Pack31(payload))`; it must equal `digest_hex`.
4. `operator_set_id` must be the set you trust; `signer_id`s unique and in the set.
5. Every signature must verify with that operator's key over `digest`.
6. Count of valid unique signers >= threshold of YOUR set.
7. `now <= valid_until`.

Go: `pkg/vdiclient` does all of it (`Client.Latest` asks several operators, returns the
freshest answer that verifies). It is the reference implementation. The TypeScript SDK checks structure and fields only; signatures are verified in Noir.

## Failure behaviour (tested)

| Situation | Result |
|---|---|
| 1-2 operators down | certified; slots whose leader is down are skipped |
| 3 operators down | nothing certified; `round failed ... not enough reports` |
| leader sends two different proposals | an overlapping honest operator signs only the first; evidence recorded |
| follower sees a value far from its own observation | refuses to sign |
| peer briefly unreachable / 503 | leader retries inside the slot, same proposal |
| operator restarts after signing | guard is on disk: same answer for the same payload, refusal for another |
| forged / tampered / replayed message | rejected (`/p2p` is signed, set-bound, timestamped) |

## Known limits

* **3 of 5 tolerates crashes, not Byzantine operators.** Two quorums overlap in one operator;
  if that one signs two payloads for one round, two valid certificates can exist
  (`TestKnownLimitation_OneByzantineBreaksSafety3of5` pins this). Compromise of any 3 keys
  forges any value. 4 of 5 needs only a new operator set with `threshold: 4`.
* Operator set changes (membership, keys, URLs, threshold) = new file, new `id`; the
  consumer/contract must be told about the new set. Key rotation/revocation is not automated.
* Cost (this machine): follower ~25 ms per proposal, consumer ~14 ms to verify a certificate.

## On chain (Noir / Aztec)

The Noir verifier checks the same certificate: `vdi_verifier::verify_quorum_attestation`
(3 distinct signers out of a fixed set of 5, all over the same payload digest). The consumer
contract stores ONE Field, the set commitment `Poseidon2(set_id, pk0.x, pk0.y, ..., pk4.x, pk4.y)`;
the five keys travel with the attestation and are checked against it.

```bash
go run ./cmd/vdi-commitment operator_set.json   # checks the set, prints the commitment for the constructor
go run ./cmd/genquorum > spec/quorum_vector.json # deterministic TEST vector the Noir tests are built on
```

* Only **3-of-5** sets verify on chain (circuit constants). A 4-of-5 set works off chain but is a new circuit on chain.
* Operator index in the circuit = position in ascending operator-id order.
* Consumer: `contracts/vdi_consumer_quorum` (132-Field capsule, slot 2). Serves BTC/USD and ETH/USD; a fresh round can be reused.
  TypeScript: `client/typescript`; Go: `vdiclient.Attestation.CapsuleFields(set)`.
* Set keys must be pairwise distinct (`NewSet` refuses duplicates): the circuit counts indices,
  so one key under two indices would count as two signers.
* Earlier prototype measurement: consumer function 18 160 gates (1 signature) -> 19 024 (3 of 5), `bb gates --scheme chonk`.
* A quorum consumer should keep the commitment immutable; rotating operators = new consumer / new set id.
