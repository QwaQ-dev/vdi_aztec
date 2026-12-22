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
import { DevelopersPage } from './pages/DevelopersPage';
import { DocsPage } from './pages/DocsPage';
import { AboutPage } from './pages/AboutPage';

// ---------------------------------------------------------------------------
// Main Application Component
// ---------------------------------------------------------------------------
export default function App() {
  const [route, setRoute] = useState({ page: 'overview', id: null });
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const [isRefreshing, setIsRefreshing] = useState(false);

  // Live data from the Explorer backend (VITE_API_URL). Without it, or when the backend cannot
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

  const navigate = (page, id = null) => {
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
    { key: 'developers', label: 'Developers' },
    { key: 'docs', label: 'Docs' },
    { key: 'about', label: 'About' },
  ];

  return (
    <div
      className="min-h-screen bg-[#151515] text-[#F4F0E9] flex flex-col selection:bg-[#D6A66A]/30 selection:text-[#F4F0E9]"
      style={{ fontFamily: "'Inter', system-ui, sans-serif" }}
    >
      <style>{`
        @import url('https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600&family=JetBrains+Mono:wght@400;500&family=Sora:wght@600;700&display=swap');
        :root {
          --phi: 1.618;
          --phi-inv: 0.618;
          --phi-base: 1rem;            /* 16px */
          --phi-space-1: 0.382rem;     /* ~6px */
          --phi-space-2: 0.618rem;     /* ~10px */
          --phi-space-3: 1rem;         /* 16px */
          --phi-space-4: 1.618rem;     /* ~26px */
          --phi-space-5: 2.618rem;     /* ~42px */
          --phi-space-6: 4.236rem;     /* ~68px */
          --phi-container: 78.625rem;  /* ~1258px (77.75rem * phi-ish golden container) */
        }
        .font-sora { font-family: 'Sora', system-ui, sans-serif; }
        .font-inter { font-family: 'Inter', system-ui, sans-serif; }
        .font-mono { font-family: 'JetBrains Mono', ui-monospace, SFMono-Regular, monospace; }
        html { background-color: #151515; font-size: 16px; scroll-behavior: smooth; }

        /* Golden Ratio Type Scale */
        .phi-text-micro { font-size: 0.618rem; line-height: 1.4; }
        .phi-text-sm    { font-size: 0.786rem; line-height: 1.5; }
        .phi-text-body  { font-size: 1rem;     line-height: 1.618; }
        .phi-text-lead  { font-size: 1.272rem; line-height: 1.55; }
        .phi-text-h3    { font-size: 1.618rem; line-height: 1.28; }
        .phi-text-h2    { font-size: 2.058rem; line-height: 1.2; }
        .phi-text-hero  { font-size: clamp(2.25rem, 4.236vw, 4.236rem); line-height: 1.08; }

        .phi-container { max-width: var(--phi-container); }

        @media (min-width: 1024px) {
          .phi-docs-grid {
            display: grid;
            grid-template-columns: minmax(0, 1fr) minmax(0, 1.618fr);
            gap: var(--phi-space-5);
          }
        }
      `}</style>

      {/* Persistent Amber Notice Banner */}
      <div className="bg-[#292929] border-b border-[#D6A66A]/30 px-[1rem] py-[0.382rem]">
        <div className="phi-container mx-auto flex flex-wrap items-center justify-between gap-[0.618rem] phi-text-sm">
          <div className="flex items-center gap-[0.618rem] text-[#D6A66A] font-medium">
            <AlertTriangle className="w-3.5 h-3.5 shrink-0" />
            <span>
              {data.live
                ? 'LIVE · Measured from the operators and verified against the operator set — VDI is an experimental, unaudited proof of concept.'
                : `DEMO DATA · ${
                    data.error ? 'Explorer API unreachable (' + data.error + ')' : 'Awaiting live telemetry'
                  } — VDI is an experimental, unaudited proof of concept.`}
            </span>
          </div>
          <a
            href={REPO_URL}
            target="_blank"
            rel="noreferrer"
            className="text-[#F4F0E9]/60 hover:text-[#D6A66A] transition-colors font-mono hidden sm:inline-flex items-center gap-1"
          >
            QwaQ-dev/vdi_aztec <ExternalLink className="w-3 h-3" />
          </a>
        </div>
      </div>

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
        {route.page === 'attestations' && !route.id && <AttestationsPage navigate={navigate} data={data} />}
        {route.page === 'attestations' && route.id && (
          <AttestationDetailPage attestationId={route.id} navigate={navigate} data={data} />
        )}
        {route.page === 'developers' && <DevelopersPage />}
        {route.page === 'docs' && <DocsPage initialSlug={route.id || 'intro/overview'} />}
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
                Verifiable Data Infrastructure for private Aztec applications. Go Oracle, canonical
                107-byte Attestation v1, Poseidon2, Schnorr/Grumpkin, Aztec Capsules, and Noir.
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
                onClick={() => navigate('developers')}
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
            </div>

            <div className="md:text-right space-y-[0.382rem]">
              <p className="phi-text-sm font-medium text-[#D6A66A]">
                Not audited · Experimental · Not production-ready
              </p>
              <p className="phi-text-sm text-[#F4F0E9]/45">
                Aztec 6.0.0 · Attestation v1 (draft) · MIT License
              </p>
            </div>
          </div>
        </div>
      </footer>
    </div>
  );
}
