// Explorer API client for typed V2 telemetry.
const RAW = typeof import.meta !== 'undefined' && import.meta.env ? import.meta.env.VITE_API_URL : '';
const BASE = (RAW || '').replace(/\/+$/, '');
export const API_ENABLED = RAW !== 'disabled';
const TIMEOUT_MS = 8000;

async function request(path, options = {}) {
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), TIMEOUT_MS);
  try {
    const res = await fetch(BASE + path, {
      headers: { Accept: 'application/json', ...(options.headers || {}) },
      signal: ctrl.signal,
      ...options,
    });
    if (!res.ok) {
      let detail = '';
      try { detail = (await res.json()).error || ''; } catch (_) { /* non-JSON error */ }
      const err = new Error(detail || `VDI API ${res.status}`);
      err.status = res.status;
      throw err;
    }
    if (res.status === 204 || res.status === 304) return null;
    return await res.json();
  } catch (e) {
    if (e.name === 'AbortError') throw new Error('VDI API request timed out');
    if (e instanceof TypeError) throw new Error('Could not reach the VDI Explorer API');
    throw e;
  } finally { clearTimeout(timer); }
}

export const fetchOverview = ({ refresh = false } = {}) => request('/api/v2/overview' + (refresh ? '?refresh=1' : ''));
export const fetchOperators = () => request('/api/v2/operators');
export const fetchOperator = (id) => request(`/api/v2/operators/${encodeURIComponent(id)}`);

// V2 feed definitions use {items, operatorSetId, threshold}; normalize to the
// common page model while preserving the protocol fields for detail views.
export async function fetchFeeds() {
  const doc = await request('/api/v2/feeds');
  return (doc.items || doc.feeds || []).map((f) => ({
    ...f,
    id: f.id,
    name: f.id,
    valueType: f.value_type || f.valueType || f.category || 'typed',
    unit: f.unit || null,
    category: f.category || 'other',
    description: f.description || `${f.category || 'Typed'} feed using schema ${f.schema || 'unknown'}`,
    status: f.enabled === false ? 'disabled' : 'implemented',
    schema: f.schema,
    schemaVersion: f.schema_version,
    decimals: f.decimals,
  }));
}
export const fetchFeed = (id) => request(`/api/v2/feeds/${id.split('/').map(encodeURIComponent).join('/')}`);

function numericValue(value) {
  if (value && typeof value === 'object' && value.value !== undefined) {
    const raw = String(value.value);
    const scale = Number(value.scale || 0);
    if (!Number.isInteger(scale) || scale < 0 || scale > 30 || !/^-?\d+$/.test(raw)) return raw;
    const negative = raw.startsWith('-');
    const digits = negative ? raw.slice(1) : raw;
    const padded = digits.padStart(scale + 1, '0');
    const whole = scale ? padded.slice(0, -scale) : padded;
    const fraction = scale ? padded.slice(-scale) : '';
    return `${negative ? '-' : ''}${BigInt(whole).toLocaleString('en-US')}${scale ? `.${fraction}` : ''}`;
  }
  if (value && typeof value === 'object' && value.round != null) return `Beacon #${value.round}`;
  return typeof value === 'string' ? value : JSON.stringify(value);
}
function normalizeAttestation(a) {
  const feedId = a.feedId || a.feed_id || '';
  const roundId = a.roundId ?? a.round;
  const value = numericValue(a.value);
  return {
    ...a,
    id: a.id || `${feedId.replaceAll('/', '-')}:${roundId}`,
    feedId,
    feedName: feedId,
    roundId,
    value,
    typedValue: a.value,
    rawValue: a.value && typeof a.value === 'object' ? String(a.value.value ?? '') : value,
    decimals: Number(a.value?.scale ?? 0),
    issuedAt: a.issuedAt || a.issued_at,
    validUntil: a.validUntil || a.valid_until,
    digest: a.digest || '',
    operatorSetId: a.operatorSetId ?? a.operator_set_id ?? null,
    result: 'Explorer verified',
    v2: true,
  };
}
export async function fetchAttestations({ q = '', limit = 50 } = {}) {
  const doc = await request(`/api/v2/attestations?limit=${encodeURIComponent(String(limit))}`);
  const items = (doc.items || []).map(normalizeAttestation);
  const needle = q.trim().toLowerCase();
  const filtered = needle ? items.filter((a) =>
    String(a.roundId).includes(needle) || a.feedName.toLowerCase().includes(needle) ||
    String(a.digest).toLowerCase().includes(needle)
  ) : items;
  return { items: filtered, nextCursor: null };
}
export async function fetchAttestation(id, feedIdHint = null) {
  const [feedSlug, round] = id.split(':');
  if (!feedSlug || !round) throw new Error('Invalid attestation identifier');
  const feed = feedIdHint || feedSlug.replaceAll('-', '/');
  const raw = await request(`/api/v2/attestations/${feed.split('/').map(encodeURIComponent).join('/')}/${encodeURIComponent(round)}`);
  return normalizeAttestation(raw);
}
export async function fetchLatestAttestation(feedId) {
  try {
    return normalizeAttestation(await request(`/api/v2/attestations/${feedId.split('/').map(encodeURIComponent).join('/')}/latest`));
  } catch (e) {
    if (e.status === 404) return null;
    throw e;
  }
}

export function feedFreshness(feed, result, now = Date.now(), tickSeconds) {
  if (feed.status === 'disabled') return 'Disabled';
  if (result.status === 'rejected') return 'Unavailable';
  const att = result.value;
  if (!att) return 'No data';
  const issued = Date.parse(att.issuedAt);
  const expiry = Date.parse(att.validUntil);
  if (!Number.isFinite(issued) || !Number.isFinite(expiry) || issued >= expiry) return 'Unknown';
  if (now < issued) return 'Not yet valid';
  if (now >= expiry) return 'Expired';
  const observed = Date.parse(att.observedAt);
  // Altare: quote age at signing is not the publication interval.
  // Allow five minutes for the next round, never beyond Consumer maxAge.
  if (tickSeconds === 900 && feed.category === 'numeric') {
    if (!Number.isFinite(observed) || observed > issued) return 'Unknown';
    return now - issued > 20 * 60_000 || now - observed > 30 * 60_000 ? 'Stale' : 'Valid';
  }
  if (feed.max_age_seconds > 0 && Number.isFinite(observed) &&
      now - observed > feed.max_age_seconds * 1000) return 'Stale';
  return 'Valid';
}

export async function loadSnapshot({ refresh = false } = {}) {
  const overview = await fetchOverview({ refresh });
  const [operators, feeds, atts] = await Promise.all([
    fetchOperators(), fetchFeeds(), fetchAttestations({ limit: 50 }),
  ]);
  // Latest values are not embedded in the V2 feed-definition endpoint. Fetch each
  // latest attestation independently; missing feeds remain present without a value.
  const latest = await Promise.allSettled(feeds.map((f) => fetchLatestAttestation(f.id)));
  const feedsWithValues = feeds.map((f, i) => {
    const result = latest[i];
    const att = result.status === 'fulfilled' ? result.value : null;
    return {
      ...f,
      attestation: att,
      freshness: feedFreshness(f, result, Date.now(), overview.tickSeconds),
      operatorSetId: att?.operatorSetId,
      latestValue: att?.value ?? null,
      rawValue: att?.rawValue ?? null,
      roundId: att?.roundId ?? null,
      issuedAt: att?.issuedAt ?? null,
      validUntil: att?.validUntil ?? null,
      signers: att?.signers ?? null,
      threshold: att?.threshold ?? null,
      sourceVerified: att?.sourceVerified ?? false,
      attestationId: att?.id ?? null,
      digest: att?.digest ?? null,
    };
  });
  return { overview, operators, feeds: feedsWithValues, attestations: atts.items, nextCursor: atts.nextCursor };
}

export async function submitFeedProposal(payload) {
  return request('/api/feed-proposals', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(payload) });
}

// Transport only: verification happens in VdiConsumer.consume_from_capsule. Never infer
// trusted keys from an Explorer response or re-encode the displayed value.
export function toConsumerInputs(att, trustedKeysHex, expectedFeedId) {
  const bytes = (base64) => Array.from(atob(base64), (c) => c.charCodeAt(0));
  const header = bytes(att.header);
  const cert = bytes(att.certificate);
  if (header.length !== 217 || header.some((b, i) => cert[i] !== b)) {
    throw new Error('Certificate header mismatch');
  }
  if (expectedFeedId?.length !== 32 || header.slice(50, 82).some((b, i) => expectedFeedId[i] !== b)) {
    throw new Error('Expected feed mismatch');
  }
  const bitmap = cert[217];
  const indices = [0, 1, 2, 3, 4].filter((i) => bitmap & (1 << i));
  if (bitmap > 31 || indices.length !== 3 || cert.length !== 410) {
    throw new Error('Expected an exact 3-of-5 V2 certificate');
  }
  if (trustedKeysHex.length !== 5) throw new Error('Expected five trusted keys');
  const keys = trustedKeysHex.map((key) => {
    if (!/^0x[0-9a-f]{128}$/i.test(key)) throw new Error('Invalid operator key');
    return [BigInt(key.slice(0, 66)), BigInt('0x' + key.slice(66))];
  });
  const limb = (offset) => cert.slice(offset, offset + 16)
    .reduce((n, b) => (n << 8n) | BigInt(b), 0n);
  const limbs = indices.map((_, i) => {
    const start = 218 + i * 64;
    return [16, 0, 48, 32].map((offset) => limb(start + offset));
  });
  const value = bytes(att.valueCbor);
  const manifest = bytes(att.manifestCbor);
  if (!value.length || value.length > 384 || manifest.length > 256) {
    throw new Error('Invalid V2 witness length');
  }
  const pad = (raw, size) => raw.concat(Array(size - raw.length).fill(0));
  return { header, keys, indices, limbs, value: pad(value, 384), value_len: value.length,
    manifest: pad(manifest, 256), manifest_len: manifest.length, expected_feed: Array.from(expectedFeedId) };
}
