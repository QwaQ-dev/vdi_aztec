import React from 'react';
import { ArrowLeft } from 'lucide-react';
import { StatusBadge } from '../components/StatusBadge';
import { CopyButton } from '../components/CopyButton';

export function FeedDetailPage({ feedId, navigate, data }) {
  const feed = data.feeds.find((f) => f.id === feedId) || data.feeds[0];
  if (!feed) {
    return (
      <div className="space-y-[1.618rem]">
        <button
          type="button"
          onClick={() => navigate('feeds')}
          className="inline-flex items-center gap-[0.382rem] phi-text-sm text-[#F4F0E9]/60 hover:text-[#F4F0E9]"
        >
          <ArrowLeft className="w-3.5 h-3.5" /> Back to Feeds
        </button>
        <p className="phi-text-body text-[#F4F0E9]/65">No feeds are known yet.</p>
      </div>
    );
  }

  return (
    <div className="space-y-[1.618rem]">
      <button
        type="button"
        onClick={() => navigate('feeds')}
        className="inline-flex items-center gap-[0.382rem] phi-text-sm text-[#F4F0E9]/60 hover:text-[#F4F0E9]"
      >
        <ArrowLeft className="w-3.5 h-3.5" /> Back to Feeds
      </button>

      <div className="flex flex-wrap items-start justify-between gap-[1rem] border-b border-white/10 pb-[1.618rem]">
        <div className="space-y-[0.618rem] max-w-2xl">
          <div className="flex items-center gap-[0.786rem]">
            <h1 className="font-sora phi-text-h2 font-bold text-[#F4F0E9]">{feed.name}</h1>
            <StatusBadge status={feed.freshness} />
          </div>
          <p className="phi-text-sm text-[#F4F0E9]/60 leading-[1.618]">{feed.description}</p>
        </div>
        <div className="text-right">
          <span className="phi-text-sm text-[#F4F0E9]/50 block">{data.live ? 'Latest Value' : 'Demo Value'}</span>
          <span className="font-sora phi-text-h2 font-bold tabular-nums text-[#F4F0E9]">
            {feed.latestValue ?? '—'}
          </span>
        </div>
      </div>

      <div className="grid grid-cols-2 sm:grid-cols-4 gap-[1rem] phi-text-sm font-mono">
        {[
          ['decimals', feed.decimals],
          ['source_count', feed.sourceCount],
          ['spread_bps', feed.spreadBps],
          ['operator_set_id', feed.operatorSetId],
        ].map(([k, v]) => (
          <div key={k} className="rounded-lg border border-white/10 bg-[#292929]/60 p-[1rem]">
            <span className="text-[#F4F0E9]/45 block mb-[0.236rem]">{k}</span>
            <span className="text-[#F4F0E9] phi-text-body font-semibold">{v ?? '—'}</span>
          </div>
        ))}
      </div>

      <div className="rounded-lg border border-white/10 bg-[#292929]/50 p-[1.618rem] space-y-[1rem]">
        <div className="flex flex-wrap items-center justify-between gap-[0.618rem]">
          <h2 className="font-sora phi-text-body font-semibold text-[#F4F0E9]">
            107-Byte Payload Hex Preview
          </h2>
          <CopyButton text={feed.payloadHex || ''} label="Copy Hex" />
        </div>
        <div className="font-mono phi-text-sm text-[#F4F0E9]/85 break-all bg-[#151515] border border-white/10 rounded p-[0.786rem]">
          {feed.payloadHex || '—'}
        </div>
        <div className="flex items-center gap-[0.786rem] pt-[0.618rem] border-t border-white/5 phi-text-sm text-[#F4F0E9]/60">
          <img
            src="./images/mascot_standing.jpeg"
            alt="VDI Mascot awaiting telemetry"
            className="w-10 h-10 rounded-md object-cover border border-white/10 opacity-75 shrink-0"
          />
          {data.live ? (
            <span>
              {feed.roundId != null
                ? `Verified against the operator set: ${feed.signers} of ${feed.threshold} operators signed round #${feed.roundId}.`
                : 'No certified attestation has been seen for this feed yet.'}{' '}
              {feed.attestationId && (
                <button
                  type="button"
                  onClick={() => navigate('attestations', feed.attestationId)}
                  className="text-[#D6A66A] hover:underline"
                >
                  View attestation
                </button>
              )}
            </span>
          ) : (
            <span>
              Awaiting live telemetry connection. Displayed value and payload hex are demo data for
              round #{feed.roundId}.
            </span>
          )}
        </div>
      </div>
    </div>
  );
}
