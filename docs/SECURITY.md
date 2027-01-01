# Security and trust boundaries

Report vulnerabilities through
GitHub private vulnerability reporting (Security > Report a vulnerability)
or contact @q_qwaq on X. Do not publish secrets or sensitive logs.

## Credentials and incident response

Earlier development archives were reported to include provider credentials,
a Telegram token and operator keys. Treat any affected copies as exposed
unless rotation is confirmed. Revoke affected API keys and tokens at their
issuers. Replace compromised signing keys through a coordinated operator-set
change; update trusted commitments and redeploy consumers as needed. Removing
a file or ignoring it in Git does not revoke a leaked credential.

Keep environment files, local quorum keys, wallet data and SQLite state
out of source control, support bundles, browser variables and build contexts.
Never send a private key to Explorer. The vector secrets are deliberately
public. The local Go signer is not constant-time. When using a Unix socket,
review the signing service separately. See [external signing](../oracle/typed-v2-runtime.md).

## Bind each application action to a feed

A multi-feed address identifies the verifier, not an asset. Pin the consumer address
and expected feed ID in the calling contract. Never derive both the requested ID
and the supplied certificate from the same untrusted request. BTC/USD and ETH/USD
share a schema. A valid price with the wrong ID must not authorize a payout.
The public slot and digest can identify which feed was used. Keep a separate
replay floor per feed when migrating; application claims need their own controls.

## Deployment review

- Restrict peer signing to the private network. Use TLS and an explicit
  browser origin. Trust forwarded client IPs only from controlled proxies.
- Preserve durable signing locks. Never restore stale voting state under a
  current key or allow two independent processes to sign with it.
- Pin the network descriptor, feed, schema, operator set, aggregation and
  time policy. The SDK preview and an HTTP 200 are not proof of quorum.
- Source manifests bind bytes, not source truth. Numeric manifests describe
  contributing sources but do not prove individual observations. Drand BLS
  verification is operator-side. A signed verified flag is not a BLS proof.
- Review Aztec 6 compiler diagnostics about Brillig constraints before a
  release. Local E2E skips proving by default; use `VDI_PROVE=1` for local proof checks. Successful simulation,
  compilation and local transactions do not replace proof testing.

See the [wire specification](../spec/attestation-v2.md) for normative
checks and [test coverage](testing.md) for the current test boundaries.
