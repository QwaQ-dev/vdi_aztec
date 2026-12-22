import React, { useState, useMemo, useEffect } from 'react';
import { Search } from 'lucide-react';
import { fetchAttestations } from '../api/vdiApi';
import { truncateMiddle } from '../utils/format';
import { StatusBadge } from '../components/StatusBadge';

// ---------------------------------------------------------------------------
// 4. Attestations (/attestations & /attestations/[roundId])
// ---------------------------------------------------------------------------
export function AttestationsPage({ navigate, data }) {
  const [query, setQuery] = useState('');
  const [remote, setRemote] = useState(null); // { items, nextCursor } from a server-side search
  const [loadingMore, setLoadingMore] = useState(false);
  const stamp = data.overview && data.overview.lastUpdatedUtc;

  // Live: the server searches and paginates. Demo: the built-in list is filtered locally.
  useEffect(() => {
    if (!data.live) {
      setRemote(null);
      return undefined;
    }
    let alive = true;
    const t = setTimeout(
      () => {
        fetchAttestations({ q: query.trim(), limit: 50 })
          .then((r) => alive && setRemote({ items: r.items, nextCursor: r.nextCursor }))
          .catch(() => alive && setRemote(null));
      },
      query ? 300 : 0
    );
    return () => {
      alive = false;
      clearTimeout(t);
    };
  }, [query, data.live, stamp]);

  const loadMore = () => {
    if (!remote || !remote.nextCursor || loadingMore) return;
    setLoadingMore(true);
    fetchAttestations({ q: query.trim(), limit: 50, cursor: remote.nextCursor })
      .then((r) => setRemote({ items: [...remote.items, ...r.items], nextCursor: r.nextCursor }))
      .catch(() => {})
      .finally(() => setLoadingMore(false));
  };

  const filtered = useMemo(() => {
    if (data.live && remote) return remote.items;
    const q = query.trim().toLowerCase();
    return data.attestations.filter(
      (a) =>
        !q ||
        String(a.roundId).includes(q) ||
        a.feedName.toLowerCase().includes(q) ||
        a.digest.toLowerCase().includes(q)
    );
  }, [query, data.live, data.attestations, remote]);

  return (
    <div className="space-y-[1.618rem]">
      <div className="space-y-[0.618rem]">
        <h1 className="font-sora phi-text-h2 font-bold text-[#F4F0E9]">Attestations</h1>
        <p className="phi-text-body text-[#F4F0E9]/65 max-w-2xl">
          {data.live ? (
            'Every attestation listed here was verified against the operator set before it was stored. Search by round, feed, or digest.'
          ) : (
            <>
              Includes the canonical <span className="font-mono text-[#F4F0E9]">eth_usd_basic</span>{' '}
              Poseidon2 digest reference from <span className="font-mono">spec/vectors.json</span>.
            </>
          )}
        </p>
      </div>

      <div className="relative max-w-md">
        <Search className="w-4 h-4 text-[#F4F0E9]/40 absolute left-[0.786rem] top-1/2 -translate-y-1/2" />
        <input
          type="text"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Search round ID, feed, or digest..."
          className="w-full rounded-md border border-white/10 bg-[#292929]/70 pl-[2.25rem] pr-[0.786rem] py-[0.618rem] phi-text-body text-[#F4F0E9] placeholder:text-[#F4F0E9]/35 focus:outline-none focus:border-[#D6A66A]/60"
        />
      </div>

      <div className="rounded-lg border border-white/10 bg-[#292929]/50 overflow-x-auto">
        <table className="w-full text-left border-collapse min-w-[820px]">
          <thead>
            <tr className="border-b border-white/10 phi-text-micro uppercase tracking-wider text-[#F4F0E9]/50">
              <th className="py-[0.786rem] px-[1rem] font-medium">Round</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Feed</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Value</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Poseidon2 Digest</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Operator Set</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Result</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-white/5 phi-text-body">
            {filtered.map((a) => (
              <tr
                key={a.id ?? a.roundId}
                onClick={() => navigate('attestations', a.id ?? String(a.roundId))}
                className="hover:bg-white/[0.03] cursor-pointer transition-colors"
              >
                <td className="py-[1rem] px-[1rem] font-mono text-[#D6A66A] font-medium">#{a.roundId}</td>
                <td className="py-[1rem] px-[1rem] font-mono phi-text-sm text-[#F4F0E9]">{a.feedName}</td>
                <td className="py-[1rem] px-[1rem] font-sora font-semibold tabular-nums text-[#F4F0E9]">
                  {a.value}
                </td>
                <td className="py-[1rem] px-[1rem] font-mono phi-text-sm text-[#F4F0E9]/65">
                  {truncateMiddle(a.digest, 12, 8)}
                </td>
                <td className="py-[1rem] px-[1rem] font-mono phi-text-sm text-[#F4F0E9]/65">
                  set #{a.operatorSetId}
                </td>
                <td className="py-[1rem] px-[1rem]"><StatusBadge status={a.result} size="xs" /></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {data.live && remote && remote.nextCursor && (
        <div className="flex justify-center">
          <button
            type="button"
            onClick={loadMore}
            disabled={loadingMore}
            className="rounded-md border border-white/10 bg-[#292929]/70 px-[1rem] py-[0.618rem] phi-text-sm text-[#F4F0E9]/80 hover:border-white/25 disabled:opacity-50"
          >
            {loadingMore ? 'Loading…' : 'Load more'}
          </button>
        </div>
      )}
    </div>
  );
}
