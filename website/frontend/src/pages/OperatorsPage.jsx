import React from 'react';
import { truncateMiddle } from '../utils/format';
import { StatusBadge } from '../components/StatusBadge';

// ---------------------------------------------------------------------------
// 2. Operators (/operators & /operators/[id])
// ---------------------------------------------------------------------------
export function OperatorsPage({ navigate, data }) {
  return (
    <div className="space-y-[1.618rem]">
      <div className="space-y-[0.618rem]">
        <h1 className="font-sora phi-text-h2 font-bold text-[#F4F0E9]">Operators</h1>
        <p className="phi-text-body text-[#F4F0E9]/65 max-w-2xl">
          {data.live && data.overview
            ? `${data.overview.quorumModel} quorum: ${data.overview.configuredOperators} independent operators observe prices on their own and sign the same canonical payload. Every status below is measured; what the Explorer cannot observe is Unknown.`
            : 'Current implementation runs a single trusted operator PoC. The planned target is 5 independent operators with a 3-of-5 quorum threshold.'}
        </p>
      </div>

      <div className="grid grid-cols-2 lg:grid-cols-4 gap-[1rem] tabular-nums">
        {(data.live && data.overview
          ? [
              ['Configured', `${data.overview.configuredOperators} operators`],
              ['Reachable', `${data.overview.activeOperators} / ${data.overview.configuredOperators}`],
              ['Recent Signatures', `${data.operators.filter((o) => o.signingHealth === 'Healthy').length} operators`],
              ['Quorum Threshold', data.overview.quorumModel],
            ]
          : [
              ['Configured', '1 PoC / 5 planned'],
              ['Reachable', 'Unknown'],
              ['Recent Signatures', 'Unknown'],
              ['Quorum Threshold', '1-of-1 PoC (3-of-5 planned)'],
            ]
        ).map(([label, val]) => (
          <div key={label} className="rounded-lg border border-white/10 bg-[#292929]/70 p-[1rem]">
            <span className="phi-text-sm text-[#F4F0E9]/55">{label}</span>
            <div className="mt-[0.382rem] font-sora phi-text-lead font-bold text-[#F4F0E9]">{val}</div>
          </div>
        ))}
      </div>

      <div className="rounded-lg border border-white/10 bg-[#292929]/50 overflow-x-auto">
        <table className="w-full text-left border-collapse min-w-[1060px]">
          <thead>
            <tr className="border-b border-white/10 phi-text-micro uppercase tracking-wider text-[#F4F0E9]/50">
              <th className="py-[0.786rem] px-[1rem] font-medium">Operator ID</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Connectivity</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">API Health</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Freshness</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Signing</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Verification</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Quorum</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Heartbeat</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Round</th>
              <th className="py-[0.786rem] px-[1rem] font-medium">Public Key (x)</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-white/5 phi-text-body">
            {data.operators.map((op) => (
              <tr
                key={op.id}
                onClick={() => navigate('operators', op.id)}
                className="hover:bg-white/[0.03] cursor-pointer transition-colors"
              >
                <td className="py-[1rem] px-[1rem]">
                  <div className="font-mono phi-text-sm font-medium text-[#D6A66A]">{op.id}</div>
                  <div className="phi-text-micro text-[#F4F0E9]/45">{op.slotType}</div>
                </td>
                <td className="py-[1rem] px-[1rem]"><StatusBadge status={op.connectivity} size="xs" /></td>
                <td className="py-[1rem] px-[1rem]"><StatusBadge status={op.apiHealth} size="xs" /></td>
                <td className="py-[1rem] px-[1rem]"><StatusBadge status={op.dataFreshness} size="xs" /></td>
                <td className="py-[1rem] px-[1rem]"><StatusBadge status={op.signingHealth} size="xs" /></td>
                <td className="py-[1rem] px-[1rem]"><StatusBadge status={op.verification} size="xs" /></td>
                <td className="py-[1rem] px-[1rem]"><StatusBadge status={op.quorumParticipation} size="xs" /></td>
                <td className="py-[1rem] px-[1rem] font-mono phi-text-sm text-[#F4F0E9]/50">
                  {op.lastHeartbeat || '—'}
                </td>
                <td className="py-[1rem] px-[1rem] font-mono phi-text-sm text-[#F4F0E9]/70">
                  {op.latestRound !== null ? `#${op.latestRound}` : '—'}
                </td>
                <td className="py-[1rem] px-[1rem] font-mono phi-text-sm text-[#F4F0E9]/60">
                  {op.pubKeyX ? truncateMiddle(op.pubKeyX, 8, 6) : 'Unassigned'}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
