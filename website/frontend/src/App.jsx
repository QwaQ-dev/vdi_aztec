import { SDK_SOURCE } from './constants/sdk';
import React, { useState, useEffect, useCallback } from 'react';
import { AlertTriangle, ExternalLink, GitBranch, Menu, RefreshCw, X } from 'lucide-react';
import { API_ENABLED, loadSnapshot } from './api/vdiApi';
import { REPO_URL } from './constants/protocol';
import { FALLBACK_OPERATORS, FALLBACK_FEEDS, FALLBACK_ATTESTATIONS } from './constants/fallbackData';
import { VDIEmblem } from './components/VDIEmblem';
import { OverviewPage } from './pages/OverviewPage';
import { OperatorsPage } from './pages/OperatorsPage';
import { OperatorDetailPage } from './pages/OperatorDetailPage';
import { FeedsPage } from './pages/FeedsPage';
import { FeedDetailPage } from './pages/FeedDetailPage';
import { AttestationsPage } from './pages/AttestationsPage';
import { AttestationDetailPage } from './pages/AttestationDetailPage';
import { AboutPage } from './pages/AboutPage';
import { FeedProposalPage } from './pages/FeedProposalPage';
 
const DocsPage = React.lazy(() => import("./pages/DocsPage").then(module => ({ default: module.DocsPage })));

// ---------------------------------------------------------------------------
// Main Application Component
// ---------------------------------------------------------------------------
function readRoute() {
  const prefix = '#/docs/';
  if (!window.location.hash && window.history.state?.vdiRoute?.page === 'developers') {
    return { page: 'docs', id: 'sdk/typescript' };
  }
  return window.location.hash.startsWith(prefix)
    ? { page: 'docs', id: window.location.hash.slice(prefix.length) || 'introduction/overview' }
    : window.history.state?.vdiRoute || { page: 'overview', id: null };
}

export default function App() {
  const [route, setRoute] = useState(readRoute);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const [isRefreshing, setIsRefreshing] = useState(false);

  // Live data from the Explorer backend (VITE_API_URL). Defaults to same origin. When the backend cannot
  // be reached, the built-in demo data is shown and labelled as such.
  const [data, setData] = useState({
    live: false,
    error: null,
    overview: null,
    operators: FALLBACK_OPERATORS,
    feeds: FALLBACK_FEEDS,
    attestations: FALLBACK_ATTESTATIONS,
    nextCursor: null,
  });
  const lastRefreshed =
    data.live && data.overview && data.overview.lastUpdatedUtc
      ? data.overview.lastUpdatedUtc
      : 'Awaiting telemetry';

  const loadAll = useCallback(async (refresh) => {
    if (!API_ENABLED) return;
    try {
      const snap = await loadSnapshot({ refresh });
      setData({ live: true, error: null, ...snap });
    } catch (err) {
      setData({
        live: false,
        error: (err && err.message) || 'unreachable',
        overview: null,
        operators: FALLBACK_OPERATORS,
        feeds: FALLBACK_FEEDS,
        attestations: FALLBACK_ATTESTATIONS,
        nextCursor: null,
      });
    }
  }, []);

  useEffect(() => {
    loadAll(false);
    if (!API_ENABLED) return undefined;
    const t = setInterval(() => loadAll(false), 15000);
    return () => clearInterval(t);
  }, [loadAll]);

  useEffect(() => {
    const restore = () => {
      setRoute(readRoute());
      setMobileMenuOpen(false);
    };
    window.addEventListener('popstate', restore);
    return () => window.removeEventListener('popstate', restore);
  }, []);

  const navigate = (page, id = null) => {
    const url = new URL(window.location.href);
    url.hash = page === 'docs' ? '/docs/' + (id || 'introduction/overview') : '';
    window.history.pushState({ vdiRoute: { page, id } }, '', url);
    setRoute({ page, id });
    setMobileMenuOpen(false);
    window.scrollTo({ top: 0, behavior: 'smooth' });
  };

  const handleRefresh = async () => {
    setIsRefreshing(true);
    try {
      await loadAll(true); // the backend polls the operators now, then answers
    } finally {
      setIsRefreshing(false);
    }
  };

  const navItems = [
    { key: 'overview', label: 'Overview' },
    { key: 'operators', label: 'Operators' },
    { key: 'feeds', label: 'Feeds' },
    { key: 'attestations', label: 'Attestations' },
    { key: 'docs', label: 'Docs' },
    { key: 'about', label: 'About' },
  ];

  return (
    <div
      className="min-h-screen bg-[#151515] text-[#F4F0E9] flex flex-col selection:bg-[#D6A66A]/30 selection:text-[#F4F0E9]"
      style={{ fontFamily: "'Inter', system-ui, sans-serif" }}
    >

      {/* Sticky Header */}
      <header className="sticky top-0 z-40 bg-[#151515]/92 backdrop-blur-md border-b border-white/10">
        <div className="phi-container mx-auto px-[1rem] sm:px-[1.618rem] h-[4rem] flex items-center justify-between gap-[1rem]">
          <button
            type="button"
            onClick={() => navigate('overview')}
            className="flex items-center gap-[0.618rem] text-left group shrink-0 focus:outline-none"
          >
            <VDIEmblem className="w-7 h-7 transition-transform duration-300 group-hover:rotate-12" />
            <div className="h-6 w-px bg-white/15 hidden sm:block" />
            <div className="flex flex-col leading-none">
              <span className="font-sora font-bold phi-text-lead tracking-tight text-[#F4F0E9]">
                VDI
              </span>
              <span className="phi-text-micro uppercase tracking-[0.16em] text-[#F4F0E9]/50 hidden sm:block mt-[0.236rem]">
                Verifiable Data Infrastructure
              </span>
            </div>
          </button>

          <nav className="hidden lg:flex items-center gap-[0.236rem]" aria-label="Primary Navigation">
            {navItems.map((item) => {
              const active = route.page === item.key;
              return (
                <button
                  key={item.key}
                  type="button"
                  onClick={() => navigate(item.key)}
                  className={`px-[0.786rem] py-[0.382rem] rounded-md phi-text-sm font-medium transition-colors focus:outline-none focus:ring-1 focus:ring-[#D6A66A]/60 ${
                    active
                      ? 'text-[#D6A66A] bg-[#D6A66A]/10'
                      : 'text-[#F4F0E9]/65 hover:text-[#F4F0E9] hover:bg-white/5'
                  }`}
                >
                  {item.label}
                </button>
              );
            })}
          </nav>

          <div className="flex items-center gap-[0.618rem]">
            <div className="hidden sm:flex items-center gap-[0.618rem] rounded-full border border-white/10 bg-[#292929]/70 px-[0.786rem] py-[0.236rem] phi-text-sm">
              <span className="w-1.5 h-1.5 rounded-full bg-[#D6A66A]" />
              <span className="text-[#F4F0E9]/85 font-medium">
                {data.live ? (data.overview && data.overview.networkStatus) || 'Unknown' : 'Unknown / Demo'}
              </span>
              <span className="text-[#F4F0E9]/40 font-mono hidden xl:inline tabular-nums">
                {lastRefreshed === 'Awaiting telemetry' ? 'No live feed' : lastRefreshed.slice(11, 19) + ' UTC'}
              </span>
              <button
                type="button"
                onClick={handleRefresh}
                title="Refresh from the Explorer API"
                className="text-[#F4F0E9]/50 hover:text-[#F4F0E9] transition-colors ml-0.5"
              >
                <RefreshCw className={`w-3.5 h-3.5 ${isRefreshing ? 'animate-spin' : ''}`} />
              </button>
            </div>

            <a
              href={REPO_URL}
              target="_blank"
              rel="noreferrer"
              aria-label="GitHub Repository"
              className="p-[0.618rem] rounded-md border border-white/10 bg-[#292929]/50 text-[#F4F0E9]/70 hover:text-[#F4F0E9] hover:border-white/25 transition-colors"
            >
              <GitBranch className="w-4 h-4" />
            </a>

            <button
              type="button"
              onClick={() => setMobileMenuOpen(!mobileMenuOpen)}
              className="lg:hidden p-[0.618rem] rounded-md border border-white/10 bg-[#292929]/50 text-[#F4F0E9]/80"
              aria-label="Toggle Menu"
            >
              {mobileMenuOpen ? <X className="w-4 h-4" /> : <Menu className="w-4 h-4" />}
            </button>
          </div>
        </div>

        {mobileMenuOpen && (
          <div className="lg:hidden border-t border-white/10 bg-[#1B1B1B] px-[1rem] py-[0.618rem] space-y-[0.236rem]">
            {navItems.map((item) => (
              <button
                key={item.key}
                type="button"
                onClick={() => navigate(item.key)}
                className={`w-full text-left px-[0.786rem] py-[0.618rem] rounded-md phi-text-body font-medium transition-colors ${
                  route.page === item.key
                    ? 'text-[#D6A66A] bg-[#D6A66A]/10'
                    : 'text-[#F4F0E9]/75 hover:bg-white/5'
                }`}
              >
                {item.label}
              </button>
            ))}
          </div>
        )}
      </header>

      {/* Main Content */}
      <main className="flex-1 w-full phi-container mx-auto px-[1rem] sm:px-[1.618rem] py-[2.618rem]">
        {route.page === 'overview' && (
          <OverviewPage navigate={navigate} lastRefreshed={lastRefreshed} data={data} />
        )}
        {route.page === 'operators' && !route.id && <OperatorsPage navigate={navigate} data={data} />}
        {route.page === 'operators' && route.id && (
          <OperatorDetailPage operatorId={route.id} navigate={navigate} data={data} />
        )}
        {route.page === 'feeds' && !route.id && <FeedsPage navigate={navigate} data={data} />}
        {route.page === 'feeds' && route.id && (
          <FeedDetailPage feedId={route.id} navigate={navigate} data={data} />
        )}
        {route.page === 'propose-feed' && <FeedProposalPage navigate={navigate} />}
        {route.page === 'attestations' && !route.id && <AttestationsPage navigate={navigate} data={data} />}
        {route.page === 'attestations' && route.id && (
          <AttestationDetailPage attestationId={route.id} navigate={navigate} data={data} />
        )}
        {route.page === 'docs' && (
          <React.Suspense fallback={<p>Loading documentation...</p>}>
            <DocsPage key={route.page + ':' + route.id} initialSlug={route.id || 'introduction/overview'} />
          </React.Suspense>
        )}
        {route.page === 'about' && <AboutPage navigate={navigate} />}
      </main>

      {/* Footer */}
      <footer className="border-t border-white/10 bg-[#151515] mt-[4.236rem]">
        <div className="phi-container mx-auto px-[1rem] sm:px-[1.618rem] py-[2.618rem]">
          <div className="grid grid-cols-1 md:grid-cols-3 gap-[1.618rem] items-start">
            <div className="space-y-[0.618rem]">
              <div className="flex items-center gap-[0.618rem]">
                <VDIEmblem className="w-5 h-5" />
                <span className="font-sora font-bold phi-text-body tracking-tight">VDI Explorer</span>
              </div>
              <p className="phi-text-sm text-[#F4F0E9]/55 leading-[1.618] max-w-xs">
                Inspect prices, market sessions and drand beacons signed by a 3-of-5 quorum.
                Aztec applications verify V2 certificates in Noir.
              </p>
            </div>

            <div className="flex flex-wrap gap-x-[1.618rem] gap-y-[0.618rem] phi-text-sm text-[#F4F0E9]/65">
              <a
                href={REPO_URL}
                target="_blank"
                rel="noreferrer"
                className="hover:text-[#D6A66A] transition-colors inline-flex items-center gap-1"
              >
                GitHub <ExternalLink className="w-3 h-3" />
              </a>
              <button type="button" onClick={() => navigate('docs')} className="hover:text-[#D6A66A]">
                Documentation
              </button>
              <button
                type="button"
                onClick={() => navigate('docs', 'sdk/typescript')}
                className="hover:text-[#D6A66A]"
              >
                API &amp; SDK
              </button>
              <button
                type="button"
                onClick={() => navigate('operators')}
                className="hover:text-[#D6A66A]"
              >
                Network Status
              </button>
              <a
                href={SDK_SOURCE}
                target="_blank"
                rel="noreferrer"
                className="hover:text-[#D6A66A]"
              >
                SDK source
              </a>
            </div>

            <div className="md:text-right space-y-[0.382rem]">
              <p className="phi-text-sm text-[#F4F0E9]/45">
                Aztec 6.2.0 · Attestation V2 · 3-of-5 Quorum · MIT License
              </p>
            </div>
          </div>
        </div>
      </footer>
    </div>
  );
}