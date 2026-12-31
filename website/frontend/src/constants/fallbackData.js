// Placeholder rows carry no keys, observations or claimed quorum activity.
export const FALLBACK_OPERATORS = Array.from({ length: 5 }, (_, i) => ({
  id: `op-${i + 1}`,
  alias: `operator-${i + 1}`,
  slotType: 'Quorum 3-of-5 (demo)',
  overallStatus: 'Unknown',
  connectivity: 'Unknown',
  apiHealth: 'Unknown',
  dataFreshness: 'Unknown',
  signingHealth: 'Unknown',
  verification: 'Unknown',
  quorumParticipation: 'Unknown',
  lastHeartbeat: null,
  latestRound: null,
  operatorSetId: null,
  pubKeyX: null,
  pubKeyY: null,
  configuredFeeds: [],
  note: 'Demo slot. Operator health is unknown without live telemetry.',
}));

export const FALLBACK_FEEDS = [];
export const FALLBACK_ATTESTATIONS = [];
