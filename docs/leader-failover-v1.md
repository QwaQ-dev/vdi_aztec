# V2 leader failover proposal

The [current runtime](QUORUM.md) uses one proposer per round. Section 8
describes the SQLite changes already in place. The runtime does not yet
support view changes.

## 1. Current behavior

The V2 runtime deterministically elects exactly one proposer for each
`(feed_id, round_id)` using `Runtime.Leader`. The elected operator is checked
both before proposing in `Attest` and by every signer in
`verifySignRequest`. This prevents an arbitrary operator from collecting
signatures, but it also means that an unavailable elected proposer prevents
that feed's round from reaching quorum. There is no backup proposer today.

Do not implement failover by simply letting the next operator propose after a
local timeout. Operators can observe different network delays and clock
states; overlapping proposer views could then be accepted by different
subsets of the operator set.

## 2. Required safety properties

1. At most one proposal view can obtain a quorum for a given
   `(operator_set_id, feed_id, round_id)`.
2. An operator never signs two different V2 headers for the same feed and
   round, regardless of proposer or view.
3. An operator never both signs a proposal in a view and votes to abandon that
   view for the same feed and round.
4. A higher view is accepted only with a valid quorum-certified view-change
   proof; local timeout alone is not sufficient.
5. The view-change proof and proposal are bound to the network ID, operator
   set ID, feed ID, round ID, and view number.
6. Existing V2 header bytes and cryptographic signature semantics remain
   unchanged. Coordination metadata is a separate, versioned envelope.

## 3. Proposed protocol

### 3.1 Deterministic proposer order

Derive a stable proposer order from the existing operator-set order and the
existing feed/round rotation. View `v` selects the operator at
`(base_index + v) % operator_count`. Every operator computes the same order.

### 3.2 Proposal view

The initial proposer operates in view `0`. A proposal envelope contains:

- protocol version;
- network ID and operator-set ID;
- feed ID and round ID;
- view number and proposer operator ID;
- canonical V2 header bytes;
- proposer authentication signature.

Signers validate the envelope, proposer order, header binding, freshness,
local observation policy, and durable anti-equivocation state before signing.

### 3.3 View-change vote

A node may vote to abandon view `v` only after its configured view timeout.
The vote is authenticated by the operator key and binds all fields listed
above plus the target view `v+1` and a reason code. A node persists this vote
before returning it. It must reject a view-change vote if it has already
signed a proposal for that feed/round, and reject a proposal if it has already
cast a view-change vote that makes the proposal stale.

A view-change certificate requires the configured quorum threshold of unique
operator votes for the same transition `v -> v+1`. A candidate proposer may
start view `v+1` only after assembling and validating this certificate.

### 3.4 Cross-action anti-equivocation lock

The current typed signature lock is keyed by feed and round. Failover must
extend the durable store with a single mutually exclusive per-feed/round
coordination record. Its state must distinguish at least:

- `signed`: exact header hash and signature;
- `view_change`: source view, target view, and signed vote;
- `highest_view`: highest quorum-certified view accepted.

The transition must be atomic in SQLite. A signature claim and a view-change
vote must contend on the same record. Separate unrelated tables without a
transactional cross-check are not sufficient.

### 3.5 Recovery

After restart, an operator reloads the durable coordination record before
serving signing or view-change requests. A proposer reconstructs its current
view from quorum-certified view-change messages; it must not infer a higher
view solely from wall-clock time or in-memory state.

## 4. Timeout policy

Timeouts are liveness parameters, not safety proofs. Use a bounded per-view
timeout and bounded request deadlines. The timeout should be configurable,
with a conservative default derived from measured inter-node latency. Clock
skew is checked for authenticated message freshness, but must not decide
whether a view-change certificate is valid.

## 5. Implementation sequence

1. Add protocol types and canonical signing digests; no behavior change.
2. Add SQLite coordination records and atomic state transitions.
3. Add unit tests for cross-action anti-equivocation and invalid certificates.
4. Add signer endpoints for view-change votes and proposal envelopes.
5. Add proposer retry/view progression, retaining the current view-0 path.
6. Add five-node integration tests with proposer loss, delayed packets,
   partitions, restart, and simultaneous view-change attempts.
7. Enable behind an explicit feature flag only after all tests pass.

## 6. Mandatory failure tests

- Primary proposer is stopped before proposing: next view reaches quorum.
- Primary proposer is slow but not stopped: only one view can reach quorum.
- Network partition splits operators 2/3: no partition below threshold can
  certify a view change or an attestation.
- Three operators vote to change view while two have already signed the old
  proposal: those two cannot form an old-view quorum, and the three voters
  cannot sign the new proposal without a valid transition certificate.
- Duplicate and reordered view-change messages are idempotent.
- Restart after persisting a vote but before responding does not permit a
  conflicting signature.
- Restart after persisting a signature does not permit a view-change vote.
- Operator-set mismatch, feed mismatch, round mismatch, and replayed
  certificates are rejected.

## 7. Rollout decision

The SQLite lock alone is insufficient. Do not enable failover until the
protocol checks and five-node failure tests pass. Until then, keep the current deterministic single-proposer
behavior. This deliberately favors safety over liveness.

## 8. SQLite coordination state implementation

The storage layer now has a unified `typed_coordination` record per
`(feed_id, round_id)` containing the highest accepted view and, when present,
the exact signed view/header/signature. Durable view-change votes are stored
separately by transition. The storage API provides atomic operations for
signature claims, view-change vote claims, and monotonic view acceptance.

Existing `typed_signing_locks` entries are migrated as view-0 signatures.
This preserves existing anti-equivocation guarantees when the new schema is
initialized. A node that has signed cannot vote to abandon that round; a node
that has voted cannot sign the abandoned view. After a verified transition is
accepted, it may sign the new highest view.

`AcceptTypedView` intentionally accepts only a non-empty proof hash and
monotonic transition; it does not itself verify a quorum certificate. The
protocol layer must validate unique operator identities, signatures, set
membership, and threshold before persisting the transition. The runtime does
not yet expose or enable view-change endpoints.
