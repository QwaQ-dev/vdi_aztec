import capsuleGuide from '../../../../docs/project/capsules.md?raw';
import multiFeedGuide from '../../../../docs/project/multi-feed.md?raw';
import registryGuide from '../../../../docs/project/registry.md?raw';
import monitoringGuide from '../../../../docs/project/monitoring.md?raw';
import operatorsGuide from '../../../../docs/project/operators.md?raw';
import freshnessGuide from '../../../../docs/project/freshness.md?raw';
import trustGuide from '../../../../docs/project/trust.md?raw';
import privacyGuide from '../../../../docs/project/privacy.md?raw';
import persistenceGuide from '../../../../docs/project/persistence.md?raw';
import aggregationGuide from '../../../../docs/project/aggregation.md?raw';
import signaturesGuide from '../../../../docs/project/signatures.md?raw';
import encodingGuide from '../../../../docs/project/encoding.md?raw';
import statusGuide from '../../../../docs/project/status.md?raw';
import applicationsGuide from '../../../../docs/project/applications.md?raw';
import architectureGuide from '../../../../docs/project/architecture.md?raw';
import conceptsGuide from '../../../../docs/project/concepts.md?raw';
import whyGuide from '../../../../docs/project/why.md?raw';
import overviewGuide from '../../../../docs/project/overview.md?raw';
import setup from '../../../../README.md?raw';
import offline from '../../../../docs/offline.md?raw';
import start from '../../../../docs/start.md?raw';
import explorer from '../../../../docs/explorer.md?raw';
import integration from '../../../../docs/integration.md?raw';
import migration from '../../../../docs/migration.md?raw';
import http from '../../API_INTEGRATION.md?raw';
import oracle from '../../../../oracle/README.md?raw';
import protocol from '../../../../spec/attestation-v2.md?raw';
import api from '../../../../docs/api/v2.md?raw';
import sdk from '../../../../client/aztec-sdk/README.md?raw';
import consumer from '../../../../contracts/aztec/vdi_consumer/README.md?raw';
import verifier from '../../../../contracts/aztec/vdi_verifier/README.md?raw';
import contracts from '../../../../contracts/README.md?raw';
import feeds from '../../../../oracle/FEEDS.md?raw';
import providers from '../../../../oracle/PROVIDERS.md?raw';
import backend from '../../../../oracle/cmd/backend/README.md?raw';
import runtime from '../../../../oracle/typed-v2-runtime.md?raw';
import quorum from '../../../../docs/QUORUM.md?raw';
import testing from '../../../../docs/testing.md?raw';
import architecture from '../../../../docs/feed-architecture.md?raw';
import security from '../../../../docs/SECURITY.md?raw';
import proposals from '../../../../docs/feed-proposals.md?raw';
import { SDK_NAME, SDK_VERSION } from './sdk';

const page = (slug, title, path, content_markdown, status = 'reference') =>
  ({ slug, title, path, content_markdown, status });

const guide = (slug, title, name, content) =>
  page(slug, title, 'docs/project/' + name + '.md', content);

export const DOCS_TREE = [
  { section: 'Introduction', pages: [
    guide('introduction/overview', 'What is VDI?', 'overview', overviewGuide),
    guide('introduction/why-vdi', 'Why VDI?', 'why', whyGuide),
    guide('introduction/core-concepts', 'Core concepts', 'concepts', conceptsGuide),
    guide('introduction/architecture', 'Architecture', 'architecture', architectureGuide),
    guide('introduction/applications', 'Application examples', 'applications', applicationsGuide),
    guide('introduction/status', 'Project status', 'status', statusGuide),
  ] },
  { section: 'Get started', pages: [
    page('start', 'Start here', 'docs/start.md', start, 'v' + SDK_VERSION),
    page('guides/offline', 'Try V2 offline', 'docs/offline.md', offline),
    page('guides/explorer', 'Use Explorer', 'docs/explorer.md', explorer),
    page('guides/setup', 'Local setup', 'README.md', setup),
    page('guides/integration', 'Node.js to Aztec', 'docs/integration.md', integration),
    page('guides/migration', 'Migration and testnet', 'docs/migration.md', migration),
  ] },
  { section: 'Protocol', pages: [
    page('protocol/wire', 'Attestation V2', 'spec/attestation-v2.md', protocol, 'v2.0.0'),
    guide('protocol/payload-encoding', 'Payload encoding', 'encoding', encodingGuide),
    guide('protocol/signatures', 'Poseidon2 and Schnorr', 'signatures', signaturesGuide),
  ] },
  { section: 'Oracle', pages: [
    page('oracle/architecture', 'How VDI works', 'docs/feed-architecture.md', architecture),
    page('ops/services', 'Go services', 'oracle/README.md', oracle),
    page('protocol/feeds', 'Feed schemas', 'oracle/FEEDS.md', feeds),
    page('ops/providers', 'Data providers', 'oracle/PROVIDERS.md', providers),
    guide('oracle/aggregation', 'Price aggregation', 'aggregation', aggregationGuide),
    guide('oracle/persistence', 'Persistence and recovery', 'persistence', persistenceGuide),
  ] },
  { section: 'SDK', pages: [
    page('sdk/typescript', 'TypeScript SDK', 'client/aztec-sdk/README.md',
      '## ' + SDK_NAME + ' v' + SDK_VERSION + '\n\n' + sdk.replace(/^# .*\n+/, ''), 'v' + SDK_VERSION),
  ] },
  { section: 'Aztec integration', pages: [
    guide('aztec/capsules', 'Aztec Capsules', 'capsules', capsuleGuide),
    guide('aztec/multi-feed', 'One consumer, 25 feeds', 'multi-feed', multiFeedGuide),
    guide('aztec/private-execution', 'Private execution', 'privacy', privacyGuide),
    page('contracts/build', 'Build and codegen', 'contracts/README.md', contracts),
    page('contracts/consumer', 'Aztec consumer', 'contracts/aztec/vdi_consumer/README.md', consumer),
    page('contracts/verifier', 'Noir verifier', 'contracts/aztec/vdi_verifier/README.md', verifier),
  ] },
  { section: 'Security', pages: [
    guide('security/threat-model', 'Threat model and trust', 'trust', trustGuide),
    guide('security/freshness', 'Freshness and replay', 'freshness', freshnessGuide),
    page('protocol/security', 'Key management and security', 'docs/SECURITY.md', security),
  ] },
  { section: 'Network', pages: [
    guide('network/operators', 'Operators and sets', 'operators', operatorsGuide),
    page('protocol/quorum', 'Operator quorum', 'docs/QUORUM.md', quorum),
    guide('network/monitoring', 'Monitoring and troubleshooting', 'monitoring', monitoringGuide),
  ] },
  { section: 'API reference', pages: [
    page('api/reference', 'Operator API', 'docs/api/v2.md', api),
    page('api/http', 'Explorer HTTP examples', 'website/frontend/API_INTEGRATION.md', http),
    page('api/explorer', 'Explorer backend', 'oracle/cmd/backend/README.md', backend),
  ] },
  { section: 'Operations', pages: [
    guide('ops/registry', 'Updating the feed registry', 'registry', registryGuide),
    page('ops/runtime', 'Run an operator', 'oracle/typed-v2-runtime.md', runtime),
    page('ops/proposals', 'Feed proposals', 'docs/feed-proposals.md', proposals),
    page('ops/testing', 'Tests and local E2E', 'docs/testing.md', testing),
  ] },
];
