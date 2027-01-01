import React, { useState, useEffect } from 'react';
import { ArrowLeft } from 'lucide-react';
import { fetchOperator } from '../api/vdiApi';
import { StatusBadge } from '../components/StatusBadge';
import { CopyButton } from '../components/CopyButton';

export function OperatorDetailPage({ operatorId, navigate, data }) {
  const base = data.operators.find((o) => o.id === operatorId) || data.operators[0];
  const [detail, setDetail] = useState(null);
  useEffect(() => {
    let alive = true;
    setDetail(null);
    if (data.live) {
      fetchOperator(operatorId)
        .then((d) => alive && setDetail(d))
        .catch(() => {});
    }
    return () => {
      alive = false;
    };
  }, [operatorId, data.live]);
  const op = detail || base;

  return (
    <div className="space-y-[1.618rem]">
      <button
        type="button"
        onClick={() => navigate('operators')}
        className="inline-flex items-center gap-[0.382rem] phi-text-sm text-[#F4F0E9]/60 hover:text-[#F4F0E9]"
      >
        <ArrowLeft className="w-3.5 h-3.5" /> Back to Operators
      </button>

      <div className="flex flex-wrap items-start justify-between gap-[1rem] border-b border-white/10 pb-[1.618rem]">
        <div>
          <div className="flex items-center gap-[0.786rem]">
            <h1 className="font-sora phi-text-h2 font-bold font-mono text-[#F4F0E9]">{op.id}</h1>
            <StatusBadge status={op.overallStatus} />
          </div>
          <p className="phi-text-sm text-[#F4F0E9]/55 mt-[0.382rem] max-w-xl">{op.note}</p>
        </div>
        <div className="font-mono phi-text-sm text-[#F4F0E9]/60 space-y-[0.236rem]">
          <div>operator_set_id: {op.operatorSetId ?? '- '}</div>
          <div>latest_round: {op.latestRound !== null ? `#${op.latestRound}` : '- '}</div>
        </div>
      </div>

      {op.pubKeyX && (
        <div className="rounded-lg border border-white/10 bg-[#292929]/60 p-[1rem] space-y-[0.786rem]">
          <h2 className="phi-text-micro uppercase tracking-wider text-[#F4F0E9]/55">
            {data.live ? 'Grumpkin Public Key (public, from the operator set)' : 'Grumpkin Public Key (Demo Reference -  never expose private keys)'}
          </h2>
          {[['x', op.pubKeyX], ['y', op.pubKeyY]].map(([coord, val]) => (
            <div key={coord} className="space-y-[0.236rem]">
              <div className="flex items-center justify-between phi-text-sm font-mono text-[#F4F0E9]/55">
                <span>P.{coord} (32 bytes BE)</span>
                <CopyButton text={val} />
              </div>
              <div className="font-mono phi-text-sm text-[#F4F0E9]/90 break-all bg-[#151515] border border-white/10 rounded p-[0.618rem]">
                {val}
              </div>
            </div>
          ))}
        </div>
      )}

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-[1rem]">
        {[
          ['Connectivity', op.connectivity],
          ['API Health', op.apiHealth],
          ['Data Freshness', op.dataFreshness],
          ['Signing Health', op.signingHealth],
          ['Verification', op.verification],
          ['Quorum Participation', op.quorumParticipation],
        ].map(([label, val]) => (
          <div key={label} className="rounded-lg border border-white/10 bg-[#292929]/50 p-[1rem] flex items-center justify-between">
            <span className="phi-text-body text-[#F4F0E9]">{label}</span>
            <StatusBadge status={val} size="xs" />
          </div>
        ))}
      </div>

      <div className="rounded-lg border border-white/10 bg-[#292929]/50 p-[1.618rem] space-y-[0.382rem]">
        <h3 className="font-sora phi-text-body font-semibold text-[#F4F0E9]">
          Telemetry History
        </h3>
        {op.telemetry && op.telemetry.length > 0 ? (
          <div className="overflow-x-auto">
            <table className="w-full text-left border-collapse phi-text-sm font-mono">
              <thead>
                <tr className="text-[#F4F0E9]/45 phi-text-micro uppercase">
                  <th className="py-[0.382rem] pr-[1rem] font-medium">Time (UTC)</th>
                  <th className="py-[0.382rem] pr-[1rem] font-medium">Poll</th>
                  <th className="py-[0.382rem] pr-[1rem] font-medium">Latency</th>
                  <th className="py-[0.382rem] pr-[1rem] font-medium">Latest round</th>
                  <th className="py-[0.382rem] font-medium">Error</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-white/5 text-[#F4F0E9]/80">
                {op.telemetry.map((t, i) => (
                  <tr key={i}>
                    <td className="py-[0.382rem] pr-[1rem]">{t.at.replace('T', ' ').replace('Z', '')}</td>
                    <td className="py-[0.382rem] pr-[1rem]">{t.ok ? 'ok' : 'failed'}</td>
                    <td className="py-[0.382rem] pr-[1rem]">{t.latencyMs} ms</td>
                    <td className="py-[0.382rem] pr-[1rem]">{t.latestRound ? `#${t.latestRound}` : '- '}</td>
                    <td className="py-[0.382rem]">{t.error || '- '}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <p className="phi-text-sm text-[#F4F0E9]/55">
            Awaiting live telemetry connection. No historical uptime or signing metrics are fabricated.
          </p>
        )}
      </div>
    </div>
  );
}
