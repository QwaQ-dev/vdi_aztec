# Poseidon2 and Schnorr

A certificate answers two questions: which exact statement was signed, and which members of the trusted set signed it?

## One digest for the entire header

SHA-256 commitments in the header bind variable-length artifacts such as the value and manifest. For the signing digest, the V2 implementation splits the 217-byte header into seven consecutive 31-byte groups. Each group is read as a big-endian integer. Poseidon2 hashes the seven field elements in order.

Changing the feed, network, expiry or any other header field changes what the signatures must authenticate. Hashing the displayed JSON is not equivalent.

## Three signatures, not one combined signature

The current consumer expects three distinct Grumpkin Schnorr signatures on that digest. For example, bitmap 0x15 selects positions 0, 2 and 4 in the trusted ordered list. If the operator IDs are 1 through 5, that means operators 1, 3 and 5.

The certificate is **410 bytes**: 217 for the header, one for the bitmap and 192 for three signatures in ascending position order. Correct length alone proves nothing about authenticity.

## Checking an implementation

Start with the [frozen vectors](../../spec/v2-vectors.json). Compare header bytes, digest, signer order and decoded result across implementations. The [offline example](../offline.md) exercises SDK preparation only. Run the [cross-language tests](../testing.md) for verifier coverage. Use the [protocol specification](../../spec/attestation-v2.md) for exact encodings.
