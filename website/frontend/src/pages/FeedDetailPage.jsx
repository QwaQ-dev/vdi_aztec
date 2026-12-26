import React from 'react';
import { ArrowLeft } from 'lucide-react';
import { StatusBadge } from '../components/StatusBadge';
import { CopyButton } from '../components/CopyButton';
import { FEED_CATALOG } from '../constants/feedCatalog';

function normalizeFeedId(id = '') {
  return id.replaceAll('-', '/').toUpperCase();
}

export function FeedDetailPage({ feedId, navigate, data }) {
  const catalogFeed = FEED_CATALOG.find((item) => item.id === normalizeFeedId(feedId));
  const liveFeed = (data.feeds || []).find((item) =>
    normalizeFeedId(item.name || item.id) === normalizeFeedId(feedId)
  );
  const feed = catalogFeed ? { ...catalogFeed, status: liveFeed ? 'live' : catalogFeed.status } : (liveFeed ? {
    id: normalizeFeedId(liveFeed.name || liveFeed.id),
    name: liveFeed.name || liveFeed.id,
    category: liveFeed.category || 'unknown',
    status: 'live',
    valueType: 'decimal',
    unit: null,
    description: liveFeed.description,
  } : null);

  if (!feed) {
    return (
      <div className="space-y-4">
        <button type="button" onClick={() => navigate('feeds')}
          className="inline-flex items-center gap-2 phi-text-body text-[#F4F0E9]/60 hover:text-[#F4F0E9]">
          <ArrowLeft className="w-3.5 h-3.5" /> Back to Feed Catalog
        </button>
        <p className="phi-text-body text-[#F4F0E9]/65">This feed is not present in the catalog.</p>
      </div>
    );
  }

  const hasLiveTelemetry = feed.status === 'live' && data.live && liveFeed;
  const stats = hasLiveTelemetry ? [
    ['source_count', liveFeed.sourceCount],
    ['spread_bps', liveFeed.spreadBps],
    ['round_id', liveFeed.roundId],
    ['operator_set_id', liveFeed.operatorSetId],
  ] : [];

  return (
    <div className="space-y-[1.618rem]">
      <button type="button" onClick={() => navigate('feeds')}
        className="inline-flex items-center gap-2 phi-text-body text-[#F4F0E9]/60 hover:text-[#F4F0E9]">
        <ArrowLeft className="w-3.5 h-3.5" /> Back to Feed Catalog
      </button>

      <div className="flex flex-wrap items-start justify-between gap-4 border-b border-white/10 pb-[1.618rem]">
        <div className="space-y-3 max-w-2xl">
          <div className="flex flex-wrap items-center gap-3">
            <h1 className="font-sora phi-text-h2 font-bold text-[#F4F0E9]">{feed.id}</h1>
            <StatusBadge status={feed.status} />
          </div>
          <p className="font-sora phi-text-lead text-[#F4F0E9]/80">{feed.name}</p>
          <p className="phi-text-body text-[#F4F0E9]/60 leading-[1.618]">{feed.description}</p>
        </div>
        <div className="min-w-[180px] rounded-lg border border-white/10 bg-[#292929]/50 p-4">
          <span className="phi-text-body text-[#F4F0E9]/45 block">
            {hasLiveTelemetry ? 'Latest Value' : feed.status === 'live' ? 'Telemetry unavailable' : 'Availability'}
          </span>
          <span className="font-sora phi-text-h3 font-semibold tabular-nums text-[#F4F0E9] block mt-2">
            {hasLiveTelemetry ? (liveFeed.latestValue ?? '- ') : feed.status === 'planned' ? 'Planned' : '- '}
          </span>
          {hasLiveTelemetry && liveFeed.observedAt && (
            <span className="font-mono phi-text-sm text-[#F4F0E9]/40 block mt-2">Observed {liveFeed.observedAt}</span>
          )}
        </div>
      </div>

      <section className="grid grid-cols-1 sm:grid-cols-2 gap-3">
        {[
          ['Feed ID', feed.id],
          ['Category', feed.category.replaceAll('_', ' ')],
          ['Value type', feed.valueType || 'Not finalized'],
          ['Unit', feed.unit || 'Not applicable / not specified'],
        ].map(([label, value]) => (
          <div key={label} className="rounded-lg border border-white/10 bg-[#292929]/45 p-4">
            <span className="phi-text-sm uppercase tracking-wider text-[#F4F0E9]/40 block">{label}</span>
            <span className="phi-text-body font-medium text-[#F4F0E9] block mt-1 capitalize">{value}</span>
          </div>
        ))}
      </section>

      {feed.possibleValues && (
        <section className="rounded-lg border border-white/10 bg-[#292929]/40 p-4 space-y-2">
          <h2 className="font-sora font-semibold">Possible values</h2>
          <div className="flex flex-wrap gap-2">
            {feed.possibleValues.map((value) => <span key={value} className="font-mono phi-text-body rounded border border-white/10 px-2 py-1 text-[#F4F0E9]/70">{value}</span>)}
          </div>
        </section>
      )}

      {hasLiveTelemetry ? (
        <>
          <section className="grid grid-cols-2 sm:grid-cols-4 gap-3">
            {stats.map(([label, value]) => (
              <div key={label} className="rounded-lg border border-white/10 bg-[#292929]/60 p-4">
                <span className="font-mono phi-text-sm text-[#F4F0E9]/45 block">{label}</span>
                <span className="font-mono phi-text-body font-semibold text-[#F4F0E9]">{value ?? '- '}</span>
              </div>
            ))}
          </section>
          <section className="rounded-lg border border-white/10 bg-[#292929]/50 p-5 space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <h2 className="font-sora font-semibold">Attestation v1 payload</h2>
              <CopyButton text={liveFeed.payloadHex || ''} label="Copy Hex" />
            </div>
            <div className="font-mono phi-text-body text-[#F4F0E9]/80 break-all bg-[#151515] border border-white/10 rounded p-3">
              {liveFeed.payloadHex || 'No payload available'}
            </div>
            <p className="phi-text-body text-[#F4F0E9]/50">
              {liveFeed.roundId != null
                ? `Verified against the operator set: ${liveFeed.signers ?? liveFeed.sourceCount ?? '- '} of ${liveFeed.threshold ?? '- '} operators signed round #${liveFeed.roundId}.`
                : 'No certified attestation has been reported for this feed.'}
            </p>
          </section>
        </>
      ) : (
        <section className="rounded-lg border border-white/10 bg-[#292929]/40 p-5 space-y-2">
          <h2 className="font-sora font-semibold">
            {feed.status === 'planned' ? 'Planned feed' : 'Live feed'}
          </h2>
          <p className="phi-text-body text-[#F4F0E9]/60 leading-relaxed">
            {feed.status === 'planned'
              ? 'This feed is part of the VDI roadmap but is not currently available for consumption. Provider selection, update policy, validation rules and operational guarantees will be published after implementation.'
              : 'The feed is implemented in VDI, but current Explorer telemetry is unavailable. No current value or operational health is being inferred.'}
          </p>
        </section>
      )}
    </div>
  );
}
