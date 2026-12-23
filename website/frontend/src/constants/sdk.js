// Source versions shown in docs. SDK_VERSION is the repo package version; npm latest may lag until publish.
export const SDK_VERSION = '0.2.1';
export const AZTEC_VERSION = '6.0.0';
export const INSTALL_COMMAND = [
  `npm install @vdi_aztec/sdk@${SDK_VERSION}`,
  ...['aztec.js', 'wallets', 'noir-contracts.js', 'stdlib'].map((name) => `@aztec-labs/${name}@${AZTEC_VERSION}`),
].join(' ');
