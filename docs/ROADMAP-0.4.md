# VDI 0.4 — Multichain Core

**Status: local EVM pilot.** The current [Aztec integration](../contracts/aztec/vdi_consumer/README.md) remains the default. The [EVM pilot](../contracts/evm/README.md) uses temporary signers, not live Go operators.

The release goal is to issue separate certificates for BTC/USD and ETH/USD on local EVMs using Avalanche Fuji and Arbitrum Sepolia chain IDs. Each pair of target certificates must refer to the same validated observation. Keep existing Aztec clients, keys and [V2 vectors](../spec/v2-vectors.json) compatible.

## Proposed commits and acceptance checks

These are suggested review boundaries, not published commits. Public deployments and grant demos belong to 0.5. Post-quantum and private EVM proofs are outside this release.

## P1 — Layout and protocol

### C01 · `docs(roadmap): define VDI 0.4 milestones and release gates`

Link the plan from the root README. No runtime change. Check links and scope before staging.

### C02 · `feat(evm): add isolated EIP-712 quorum verifier pilot`

Keep Noir in contracts/aztec and the local Solidity pilot in contracts/evm. Run both Anvil chain IDs and the Aztec regression suite. No live EVM issuance.

### C03 · `docs(protocol): specify EVM targets and shared observation identity`

Specify exact bytes, target identity, signer order and shared observation identity. Resolve the pilot suite ID before registration. Preserve the frozen Aztec format.

### C04 · `test(protocol): publish deterministic Fuji and Arbitrum vectors`

Generate deterministic public test fixtures for both targets. Regeneration must produce no diff. Reject signatures for another network or contract.

## P2 — Node compatibility

### C05 · `feat(config): add opt-in EVM target registry`

Allow explicit targets in the Go node. Default to Aztec only. Fail startup for duplicate names, missing verifier addresses or unsupported profiles.

### C06 · `refactor(typedfeeds): separate observations from target headers`

Reuse a validated observation without refetching per target. Compare provider call counts and Aztec bytes with a fixed clock.

### C07 · `feat(store): persist observation decisions and target signing locks`

Migrate SQLite without losing existing locks. Persist decisions before signing. Test concurrent retries, conflicting values across destinations and restart recovery.

### C08 · `feat(evm): implement Go profile codec and certificate verification`

Verify the shared fixtures in Go. Compare exact bytes and reject unknown profiles without fallback.

## P3 — Operator quorum

### C09 · `feat(signer): add isolated EVM operator signing`

Use distinct EVM keys per operator. Check trusted configuration before signing. A repeated request returns the stored result.

### C10 · `feat(quorum): collect and validate EVM certificates per target`

Collect three distinct matching signatures from five operators. Reject duplicates, mixed sets and conflicting rounds. Two signatures must never publish a certificate.

### C11 · `feat(runtime): issue independent EVM certificates from shared rounds`

Enable scheduled issuance explicitly. Verify both feeds on both targets with five local processes. A stalled destination must not block the others or extend freshness.

## P4 — Application integration

### C12 · `feat(api): expose target-scoped EVM attestations`

Expose GET /v2/targets/{target}/attestations/{feed...}. Preserve the Aztec route. Distinguish unknown feeds, missing quorum and expiry without falling back.

### C13 · `feat(sdk): verify EVM attestations offline against pinned policy`

Verify saved certificates against application-owned configuration without RPC or API access. Preserve existing Aztec imports and run SDK tests.

### C14 · `feat(evm): add policy-bound BTC and ETH consumer`

Pin the verifier, schema, feed and freshness policy in Solidity. Check independent replay floors, fresh repeated reads and rejection of older rounds.

## P5 — Release candidate

### C15 · `test(e2e): exercise five operators against two local EVM chains`

Start two Anvil instances and five nodes from one command using local fixtures. Test quorum loss, restart and offline verification for all four feed/target pairs.

### C16 · `ci(multichain): gate releases on compatibility and failure tests`

Run interoperability and failure tests in CI. Record proof execution separately from simulation. Report packet size, latency and local gas, not public fees.

### C17 · `docs(operators): document multichain rollout and safe recovery`

Rehearse an Aztec-only upgrade followed by one destination at a time. Disable issuance without deleting signing history. Document recovery and trust boundaries.

## P6 — Release

### C18 · `release(vdi): publish 0.4.0 multichain core`

Update release metadata only after all gates pass on the candidate revision. Keep the V2 wire version unchanged. Tagging and deployment are separate operations.
