// Client for the VDI Explorer backend (website/backend). Plain fetch, no dependencies.
//
// Set VITE_API_URL (e.g. http://localhost:8090) to talk to a backend. When it is not set, or
// when the backend cannot be reached, the app keeps showing its built-in demo data and says so.
const RAW = typeof import.meta !== 'undefined' && import.meta.env ? import.meta.env.VITE_API_URL : '';
const BASE = (RAW || '').replace(/\/+$/, '');

// "/" means same origin: BASE becomes '' but the API is still on.
export const API_ENABLED = !!RAW;

const TIMEOUT_MS = 6000;

async function request(path) {
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), TIMEOUT_MS);
  try {
    const res = await fetch(BASE + path, { headers: { Accept: 'application/json' }, signal: ctrl.signal });
    if (!res.ok) {
      let detail = '';
      try {
        detail = (await res.json()).error || '';
      } catch (_) {
        /* not JSON */
      }
      const err = new Error(detail || `Explorer API ${res.status}`);
      err.status = res.status;
      throw err;
    }
    return await res.json();
  } catch (e) {
    if (e.name === 'AbortError') throw new Error('Explorer API timed out');
    throw e;
  } finally {
    clearTimeout(timer);
  }
}

// refresh=true makes the backend poll the operators right now before answering.
export const fetchOverview = ({ refresh = false } = {}) =>
  request('/api/v1/overview' + (refresh ? '?refresh=1' : ''));

export const fetchOperators = () => request('/api/v1/operators');
export const fetchOperator = (id) => request(`/api/v1/operators/${encodeURIComponent(id)}`);

export const fetchFeeds = () => request('/api/v1/feeds');
export const fetchFeed = (id) => request(`/api/v1/feeds/${encodeURIComponent(id)}`);

// -> { items: [...], nextCursor: string | null }
export function fetchAttestations({ q = '', limit = 50, cursor = '' } = {}) {
  const p = new URLSearchParams();
  if (q) p.set('q', q);
  if (limit) p.set('limit', String(limit));
  if (cursor) p.set('cursor', cursor);
  const qs = p.toString();
  return request('/api/v1/attestations' + (qs ? '?' + qs : ''));
}

// id is "BTC-USD:6000123": round ids are shared by all feeds, so the feed is part of the id.
export const fetchAttestation = (id) => request(`/api/v1/attestations/${encodeURIComponent(id)}`);

// Everything the pages need, in one go. The overview goes first so that a manual refresh
// (which makes the backend poll) is complete before the lists are read.
export async function loadSnapshot({ refresh = false } = {}) {
  const overview = await fetchOverview({ refresh });
  const [operators, feeds, atts] = await Promise.all([
    fetchOperators(),
    fetchFeeds(),
    fetchAttestations({ limit: 50 }),
  ]);
  return { overview, operators, feeds, attestations: atts.items, nextCursor: atts.nextCursor };
}


// Feed proposal submission. The Explorer backend must implement this endpoint;
// a missing endpoint is surfaced to the user rather than silently discarding input.
export async function submitFeedProposal(payload) {
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), TIMEOUT_MS);
  try {
    const res = await fetch(BASE + '/api/feed-proposals', {
      method: 'POST',
      headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
      signal: ctrl.signal,
    });
    const body = await res.json().catch(() => ({}));
    if (!res.ok) {
      const err = new Error(body.error || `Proposal submission failed (${res.status})`);
      err.status = res.status;
      throw err;
    }
    return body;
  } catch (error) {
    if (error.name === 'AbortError') throw new Error('Proposal request timed out');
    if (error instanceof TypeError) throw new Error('Could not reach the VDI API. Your proposal has not been submitted.');
    throw error;
  } finally {
    clearTimeout(timer);
  }
}
