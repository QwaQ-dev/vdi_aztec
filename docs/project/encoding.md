# Payload encoding

Explorer shows a human-readable answer and the bytes used to verify it. These serve different purposes. Two clients might print the same price as 1.5 and 1.50000000. Neither string is the signed representation.

## What travels over HTTP?

| Field in Explorer | Contents |
| --- | --- |
| value | Convenience JSON for display |
| schemaCbor | Rules for interpreting the answer |
| valueCbor | Canonical encoded answer |
| manifestCbor | Evidence metadata, when present |
| header | Fixed 217-byte statement containing commitments |
| certificate | The same header, signer bitmap and signatures |

Binary fields use base64 in JSON. Decode once. CBOR is the underlying binary format; base64 is only a way to carry those bytes in text.

## Why the schema matters

For a numeric feed, the unit and decimal scale are part of the schema. The value commitment binds the encoded answer to that schema. The contract must check its expected schema and use the number it decoded from the committed bytes. A separate caller-supplied price is not authenticated by verifying a certificate.

The current consumer pads the value to 384 bytes and the manifest to 256 bytes for fixed-size Noir arguments. Actual lengths travel separately. Padding is not part of the original CBOR. Use the [SDK](../../client/typescript/README.md) rather than constructing the arrays by hand.

Next: [how operators sign](signatures.md) and the [wire specification](../../spec/attestation-v2.md).
