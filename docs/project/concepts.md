# Core concepts

Read a VDI response as three things: a statement, evidence of who signed it, and a rule for deciding whether to accept it.

## The statement

- **Feed:** a stable question. BTC/USD means USD per BTC, not BTC per USD.
- **Schema:** the rules for reading the answer. At scale 8, the integer 125000000 means 1.25. A scale of 6 would yield 125 instead.
- **Observation:** a measurement and its time. This is not necessarily the time the operator signs.
- **Round:** a numbered scheduling slot. Different feeds can share a round. A drand beacon has its own separate sequence.
- **Manifest:** evidence metadata committed to by the header. It is not a proof that every source was accurate.

## Who agreed?

A **provider** supplies an observation. An **operator** evaluates observations and may sign. The **proposer** is the operator responsible for assembling a certificate for one feed and slot. Three sources at one operator are not three operator signatures.

The **header** is the fixed-size statement. Its **digest** identifies the signed bytes. A **certificate** combines that header with signer positions and signatures. The actual value and manifest travel alongside it.

## Who decides?

A **consumer** is the Aztec contract that enforces a deployment policy. Its **cursor** remembers the most recently accepted round and digest separately for each feed. Explorer's latest indexed round and the consumer's cursor can differ. [Follow the data flow](architecture.md) or [work through a replay example](freshness.md).
