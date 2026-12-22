import React from 'react';
import { truncateMiddle } from '../utils/format';
import { StatusBadge } from '../components/StatusBadge';

// ---------------------------------------------------------------------------
// 3. Feeds (/feeds & /feeds/[id])
// ---------------------------------------------------------------------------
export function FeedsPage({ navigate, data }) {
  return (
    <div className="space-y-[1.618rem]">
      <div className="space-y-[0.618rem]">
        <h1 className="font-sora phi-text-h2 font-bold text-[#F4F0E9]">Feeds</h1>
        <p className="phi-text-body text-[#F4F0E9]/65 max-w-2xl">
          {data.live ? (
            'VDI is general-purpose verifiable data infrastructure, not limited to price feeds. Values below are the latest attestations certified by the operator quorum.'
          ) : (
            <>
              VDI is general-purpose verifiable data infrastructure, not limited to price feeds. The
              initial PoC configures BTC/USD and ETH/USD with <span className="font-mono">decimals = 8</span>.
            </>
          )}
        </p>
      </div>

      <div className="rounded-lg border border-white/10 bg-[#292929]/50 overflow-x-auto">
        <table className="w-full text-left border-collapse min-w-[960px]">
          <thead>
            <tr className="border-b border-white/10 phi-text-micro uppercase tracking-wider text-[#F4F0E9]/50">
              <th className="py-[0.786rem] px-[1rem] font-medium">Feed</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">feed_id (SHA-256[0..31])</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Value</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Dec</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Sources</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Spread</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Round</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Freshness</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-white/5 phi-text-body">
            {data.feeds.map((f) => (
              <tr
                key={f.id}
                onClick={() => navigate('feeds', f.id)}
                className="hover:bg-white/[0.03] cursor-pointer transition-colors"
              >
                <td className="py-[1rem] px-[1rem] font-sora font-semibold text-[#D6A66A]">{f.name}</td>
                <td className="py-[1rem] px-[1rem] font-mono phi-text-sm text-[#F4F0E9]/65">
                  {truncateMiddle(f.feedIdHex, 10, 6)}
                </td>
                <td className="py-[1rem] px-[1rem] font-sora font-semibold tabular-nums text-[#F4F0E9]">
                  {f.latestValue ?? '—'}
                </td>
                <td className="py-[1rem] px-[1rem] font-mono phi-text-sm text-[#F4F0E9]/70">{f.decimals ?? '—'}</td>
                <td className="py-[1rem] px-[1rem] font-mono phi-text-sm text-[#F4F0E9]/70">{f.sourceCount ?? '—'}</td>
                <td className="py-[1rem] px-[1rem] font-mono phi-text-sm text-[#F4F0E9]/70">{f.spreadBps ?? '—'} bps</td>
                <td className="py-[1rem] px-[1rem] font-mono phi-text-sm text-[#F4F0E9]/85">#{f.roundId ?? '—'}</td>
                <td className="py-[1rem] px-[1rem]"><StatusBadge status={f.freshness} size="xs" /></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
