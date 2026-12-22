// ---------------------------------------------------------------------------
// 8-Section (34-Page) Documentation Structure
// ---------------------------------------------------------------------------
export const DOCS_TREE = [
  {
    section: 'Introduction',
    pages: [
      { slug: 'intro/overview', title: 'Overview', status: 'Implemented' },
      { slug: 'intro/why-vdi', title: 'Why VDI', status: 'Implemented' },
      { slug: 'intro/core-concepts', title: 'Core Concepts', status: 'Implemented' },
      { slug: 'intro/architecture', title: 'Architecture', status: 'Implemented' },
    ],
  },
  {
    section: 'Protocol',
    pages: [
      { slug: 'protocol/attestation-v1', title: 'Attestation v1', status: 'Experimental' },
      { slug: 'protocol/payload-encoding', title: 'Payload Encoding', status: 'Implemented' },
      { slug: 'protocol/poseidon2', title: 'Poseidon2', status: 'Implemented' },
      { slug: 'protocol/schnorr-signature', title: 'Schnorr Signature', status: 'Experimental' },
      { slug: 'protocol/test-vectors', title: 'Test Vectors', status: 'Implemented' },
    ],
  },
  {
    section: 'Oracle',
    pages: [
      { slug: 'oracle/architecture', title: 'Architecture', status: 'Implemented' },
      { slug: 'oracle/configuration', title: 'Configuration', status: 'Implemented' },
      { slug: 'oracle/data-providers', title: 'Data Providers', status: 'Implemented' },
      { slug: 'oracle/aggregation', title: 'Aggregation', status: 'Implemented' },
      { slug: 'oracle/persistence', title: 'Persistence', status: 'Implemented' },
      { slug: 'oracle/rest-api', title: 'REST API', status: 'Implemented' },
    ],
  },
  {
    section: 'SDK',
    pages: [
      { slug: 'sdk/installation', title: 'Installation', status: 'Implemented' },
      { slug: 'sdk/vdi-client', title: 'VDIClient', status: 'Implemented' },
      { slug: 'sdk/validation', title: 'Attestation Validation', status: 'Implemented' },
      { slug: 'sdk/capsule-integration', title: 'Capsule Integration', status: 'Implemented' },
    ],
  },
  {
    section: 'Aztec Integration',
    pages: [
      { slug: 'aztec/noir-verifier', title: 'Noir Verifier', status: 'Experimental' },
      { slug: 'aztec/consumer-contract', title: 'Consumer Contract', status: 'Experimental' },
      { slug: 'aztec/private-execution', title: 'Private Execution', status: 'Experimental' },
      { slug: 'aztec/e2e-example', title: 'End-to-End Example', status: 'Experimental' },
    ],
  },
  {
    section: 'Security',
    pages: [
      { slug: 'security/threat-model', title: 'Threat Model', status: 'Implemented' },
      { slug: 'security/trust-assumptions', title: 'Trust Assumptions', status: 'Implemented' },
      { slug: 'security/freshness', title: 'Freshness', status: 'Implemented' },
      { slug: 'security/replay-protection', title: 'Replay Protection', status: 'Implemented' },
      { slug: 'security/key-management', title: 'Key Management', status: 'Planned' },
    ],
  },
  {
    section: 'Network',
    pages: [
      { slug: 'network/operators', title: 'Operators', status: 'Planned' },
      { slug: 'network/operator-sets', title: 'Operator Sets', status: 'Planned' },
      { slug: 'network/quorum-architecture', title: 'Quorum Architecture', status: 'Planned' },
      { slug: 'network/monitoring', title: 'Monitoring', status: 'Planned' },
    ],
  },
  {
    section: 'Operations',
    pages: [
      { slug: 'ops/deployment', title: 'Deployment', status: 'Experimental' },
      { slug: 'ops/configuration', title: 'Configuration', status: 'Implemented' },
      { slug: 'ops/monitoring', title: 'Monitoring', status: 'Planned' },
      { slug: 'ops/troubleshooting', title: 'Troubleshooting', status: 'Experimental' },
    ],
  },
];
