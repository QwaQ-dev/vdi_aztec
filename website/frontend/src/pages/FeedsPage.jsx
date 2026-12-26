import React, { useMemo, useState } from 'react';
import { ArrowRight, Search } from 'lucide-react';
import { FEED_CATALOG, FEED_CATEGORIES } from '../constants/feedCatalog';
import { StatusBadge } from '../components/StatusBadge';

function normalizeFeedId(id = '') {
  return id.replaceAll('-', '/').toUpperCase();
}

export function FeedsPage({ navigate, data }) {
  const [status, setStatus] = useState('all');
  const [category, setCategory] = useState('all');
  const [query, setQuery] = useState('');

  const liveById = useMemo(() => new Map(
    (data.feeds || []).map((feed) => [normalizeFeedId(feed.name || feed.id), feed])
  ), [data.feeds]);

  const effectiveStatus = (feed) => liveById.has(feed.id) ? 'live' : feed.status;

  const visibleFeeds = FEED_CATALOG.filter((feed) => {
    const matchesStatus = status === 'all' || effectiveStatus(feed) === status;
    const matchesCategory = category === 'all' || feed.category === category;
    const q = query.trim().toLowerCase();
    const matchesQuery = !q || `${feed.id} ${feed.name} ${feed.description}`.toLowerCase().includes(q);
    return matchesStatus && matchesCategory && matchesQuery;
  });

  const counts = {
    all: FEED_CATALOG.length,
    live: FEED_CATALOG.filter((feed) => effectiveStatus(feed) === 'live').length,
    planned: FEED_CATALOG.filter((feed) => effectiveStatus(feed) === 'planned').length,
  };

  return (
    <div className="space-y-[1.618rem]">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div className="space-y-[0.618rem]">
          <p className="font-mono phi-text-sm uppercase tracking-[0.16em] text-[#D6A66A]">VDI / DATA PRODUCTS</p>
          <h1 className="font-sora phi-text-h2 font-bold text-[#F4F0E9]">Feed Catalog</h1>
          <p className="phi-text-body text-[#F4F0E9]/65 max-w-2xl">
            Explore data feeds available in VDI and the feeds planned for future releases.
            Planned entries are roadmap items, not currently consumable data.
          </p>
        </div>
        <button type="button" onClick={() => navigate('propose-feed')}
          className="inline-flex items-center gap-2 rounded-md border border-[#D6A66A]/50 px-4 py-2.5 phi-text-body font-semibold text-[#D6A66A] hover:bg-[#D6A66A]/10 transition-colors">
          Propose a Feed <ArrowRight className="w-3.5 h-3.5" />
        </button>
      </div>

      <div className="grid grid-cols-3 gap-2 sm:gap-3">
        {[
          ['Total feeds', counts.all], ['Live', counts.live], ['Planned', counts.planned],
        ].map(([label, value]) => (
          <div key={label} className="rounded-lg border border-white/10 bg-[#292929]/40 p-3 sm:p-4">
            <p className="phi-text-body text-[#F4F0E9]/50">{label}</p>
            <p className="font-sora text-xl sm:text-2xl font-semibold tabular-nums mt-1">{value}</p>
          </div>
        ))}
      </div>

      <div className="flex flex-col sm:flex-row gap-3">
        <label className="relative flex-1">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-[#F4F0E9]/35" />
          <input value={query} onChange={(event) => setQuery(event.target.value)}
            placeholder="Search by feed ID or name"
            className="w-full rounded-md border border-white/10 bg-[#202020] py-2.5 pl-10 pr-3 phi-text-body text-[#F4F0E9] placeholder:text-[#F4F0E9]/30 outline-none focus:border-[#D6A66A]/60" />
        </label>
        <div className="flex gap-1 rounded-md border border-white/10 bg-[#202020] p-1">
          {['all', 'live', 'planned'].map((value) => (
            <button key={value} type="button" onClick={() => setStatus(value)}
              className={`rounded px-3 py-1.5 phi-text-body capitalize transition-colors ${status === value ? 'bg-[#D6A66A]/15 text-[#D6A66A]' : 'text-[#F4F0E9]/55 hover:text-[#F4F0E9]'}`}>
              {value}
            </button>
          ))}
        </div>
      </div>

      <div className="flex flex-wrap gap-2">
        <button type="button" onClick={() => setCategory('all')}
          className={`rounded border px-3 py-1.5 phi-text-body transition-colors ${category === 'all' ? 'border-[#D6A66A]/50 text-[#D6A66A] bg-[#D6A66A]/10' : 'border-white/10 text-[#F4F0E9]/55 hover:text-[#F4F0E9]'}`}>
          All categories
        </button>
        {FEED_CATEGORIES.map((item) => (
          <button key={item.id} type="button" onClick={() => setCategory(item.id)}
            className={`rounded border px-3 py-1.5 phi-text-body transition-colors ${category === item.id ? 'border-[#D6A66A]/50 text-[#D6A66A] bg-[#D6A66A]/10' : 'border-white/10 text-[#F4F0E9]/55 hover:text-[#F4F0E9]'}`}>
            {item.name}
          </button>
        ))}
      </div>

      <div className="space-y-5">
        {FEED_CATEGORIES.filter((item) => category === 'all' || item.id === category).map((item) => {
          const feeds = visibleFeeds.filter((feed) => feed.category === item.id);
          if (feeds.length === 0 && item.id !== 'real_world_data') return null;
          return (
            <section key={item.id} className="space-y-3">
              <div className="flex flex-wrap items-baseline justify-between gap-2 border-b border-white/10 pb-2">
                <div>
                  <h2 className="font-sora phi-text-lead font-semibold">{item.name}</h2>
                  <p className="phi-text-body text-[#F4F0E9]/45 mt-1">{item.description}</p>
                </div>
                <span className="font-mono phi-text-sm text-[#F4F0E9]/40">{feeds.length} {feeds.length === 1 ? 'feed' : 'feeds'}</span>
              </div>
              {feeds.length > 0 ? (
                <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-2">
                  {feeds.map((feed) => {
                    const liveFeed = liveById.get(feed.id);
                    return (
                      <button key={feed.id} type="button" onClick={() => navigate('feeds', feed.id)}
                        className="text-left rounded-lg border border-white/10 bg-[#222222]/65 p-4 hover:border-[#D6A66A]/35 hover:bg-[#292929]/80 transition-colors group">
                        <div className="flex items-start justify-between gap-3">
                          <div className="min-w-0">
                            <p className="font-mono phi-text-body text-[#D6A66A]">{feed.id}</p>
                            <h3 className="font-sora font-semibold text-[#F4F0E9] mt-1">{feed.name}</h3>
                          </div>
                          <StatusBadge status={effectiveStatus(feed)} />
                        </div>
                        <p className="phi-text-body text-[#F4F0E9]/50 mt-3 min-h-[2.25rem]">{feed.description}</p>
                        <div className="flex items-center justify-between gap-2 mt-4 pt-3 border-t border-white/5">
                          <span className="font-mono phi-text-sm text-[#F4F0E9]/40">{feed.valueType}{feed.unit ? ` · ${feed.unit}` : ''}</span>
                          {effectiveStatus(feed) === 'live' && data.live && liveFeed?.latestValue && (
                            <span className="font-mono phi-text-body text-[#F4F0E9] tabular-nums">{liveFeed.latestValue}</span>
                          )}
                          <span className="phi-text-sm text-[#F4F0E9]/35 group-hover:text-[#D6A66A]">Details →</span>
                        </div>
                      </button>
                    );
                  })}
                </div>
              ) : item.id === 'real_world_data' && (
                <div className="rounded-lg border border-dashed border-white/15 bg-[#202020]/40 p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                  <div>
                    <p className="font-medium phi-text-body">No predefined feeds yet</p>
                    <p className="phi-text-body text-[#F4F0E9]/50 mt-1">This category is intentionally open. Suggest a concrete data source and use case.</p>
                  </div>
                  <button type="button" onClick={() => navigate('propose-feed')}
                    className="shrink-0 text-left phi-text-body font-semibold text-[#D6A66A] hover:underline">Propose real-world data →</button>
                </div>
              )}
            </section>
          );
        })}
        {visibleFeeds.length === 0 && (
          <div className="rounded-lg border border-white/10 bg-[#202020]/50 p-8 text-center">
            <p className="font-medium">No feeds match your filters.</p>
            <button type="button" onClick={() => { setQuery(''); setStatus('all'); setCategory('all'); }}
              className="mt-2 phi-text-body text-[#D6A66A] hover:underline">Clear filters</button>
          </div>
        )}
      </div>
      <p className="phi-text-sm text-[#F4F0E9]/35">
        Live describes implementation status. Current telemetry is shown only when returned by the Explorer API.
      </p>
    </div>
  );
}
