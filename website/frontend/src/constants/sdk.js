// Versions shown in the docs. Keep in step with the published npm package.
export const SDK_VERSION = '0.2.1';
export const AZTEC_VERSION = '6.0.0';
export const INSTALL_COMMAND = [
  `npm install @vdi_aztec/sdk@${SDK_VERSION}`,
  ...['aztec.js', 'wallets', 'noir-contracts.js', 'stdlib'].map((name) => `@aztec-labs/${name}@${AZTEC_VERSION}`),
].join(' ');
