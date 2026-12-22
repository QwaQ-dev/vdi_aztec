import React, { useState, useMemo } from 'react';
import { ChevronDown, ChevronRight, Search } from 'lucide-react';
import { DOMAIN_HEX, POSEIDON2_DST, ETH_USD_BASIC_DIGEST } from '../constants/protocol';
import { DOCS_TREE } from '../constants/docsTree';
import { StatusBadge } from '../components/StatusBadge';
import { CodeBlock } from '../components/CodeBlock';

// ---------------------------------------------------------------------------
// 6. Documentation Hub (/docs — 8 sections, 34 pages)
// ---------------------------------------------------------------------------
export function DocsPage({ initialSlug = 'intro/overview' }) {
  const [activeSlug, setActiveSlug] = useState(initialSlug);
  const [searchQuery, setSearchQuery] = useState('');
  const [openSections, setOpenSections] = useState(() =>
    DOCS_TREE.reduce((acc, s) => ({ ...acc, [s.section]: false }), {})
  );

  const activePage = useMemo(() => {
    for (const s of DOCS_TREE) {
      const found = s.pages.find((p) => p.slug === activeSlug);
      if (found) return { ...found, section: s.section };
    }
    return { ...DOCS_TREE[0].pages[0], section: DOCS_TREE[0].section };
  }, [activeSlug]);

  const filteredTree = useMemo(() => {
    const q = searchQuery.trim().toLowerCase();
    if (!q) return DOCS_TREE;
    return DOCS_TREE.map((s) => ({
      ...s,
      pages: s.pages.filter(
        (p) => p.title.toLowerCase().includes(q) || s.section.toLowerCase().includes(q)
      ),
    })).filter((s) => s.pages.length > 0);
  }, [searchQuery]);

  const toggleSection = (sec) =>
    setOpenSections((prev) => ({ ...prev, [sec]: !prev[sec] }));

  return (
    <div className="grid grid-cols-1 phi-docs-grid">
      {/* Sidebar (~1 part) */}
      <aside className="space-y-[1rem] mb-[1.618rem] lg:mb-0">
        <div className="relative">
          <Search className="w-3.5 h-3.5 text-[#F4F0E9]/40 absolute left-[0.786rem] top-1/2 -translate-y-1/2" />
          <input
            type="text"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Filter docs..."
            className="w-full rounded-md border border-white/10 bg-[#292929]/60 pl-[2.1rem] pr-[0.786rem] py-[0.382rem] phi-text-sm text-[#F4F0E9] placeholder:text-[#F4F0E9]/35 focus:outline-none focus:border-[#D6A66A]/60"
          />
        </div>

        <div className="space-y-[0.382rem]">
          {filteredTree.map((group) => (
            <div key={group.section} className="space-y-[0.236rem]">
              <button
                type="button"
                onClick={() => toggleSection(group.section)}
                className="w-full flex items-center justify-between px-[0.618rem] py-[0.382rem] phi-text-micro uppercase tracking-wider font-semibold text-[#F4F0E9]/55 hover:text-[#F4F0E9]"
              >
                <span>{group.section}</span>
                {openSections[group.section] ? (
                  <ChevronDown className="w-3.5 h-3.5" />
                ) : (
                  <ChevronRight className="w-3.5 h-3.5" />
                )}
              </button>
              {openSections[group.section] && (
                <div className="space-y-[0.236rem] pl-[0.382rem]">
                  {group.pages.map((p) => {
                    const active = activeSlug === p.slug;
                    return (
                      <button
                        key={p.slug}
                        type="button"
                        onClick={() => setActiveSlug(p.slug)}
                        className={`w-full flex items-center justify-between gap-[0.618rem] text-left px-[0.618rem] py-[0.382rem] rounded phi-text-sm transition-colors ${
                          active
                            ? 'bg-[#D6A66A]/15 text-[#D6A66A] font-medium'
                            : 'text-[#F4F0E9]/65 hover:text-[#F4F0E9] hover:bg-white/5'
                        }`}
                      >
                        <span className="truncate">{p.title}</span>
                        <span
                          className={`w-1.5 h-1.5 rounded-full shrink-0 ${
                            p.status === 'Implemented'
                              ? 'bg-[#B7D7C0]'
                              : p.status === 'Experimental'
                              ? 'bg-[#D6A66A]'
                              : 'bg-white/30'
                          }`}
                        />
                      </button>
                    );
                  })}
                </div>
              )}
            </div>
          ))}
        </div>
      </aside>

      {/* Main Article (~1.618 parts) */}
      <article className="space-y-[1.618rem]">
        <div className="border-b border-white/10 pb-[1.618rem] space-y-[0.618rem]">
          <div className="flex flex-wrap items-center gap-[0.382rem] phi-text-sm text-[#F4F0E9]/50 font-mono">
            <span>{activePage.section}</span>
            <span>/</span>
            <span className="text-[#F4F0E9]/80">{activePage.title}</span>
          </div>
          <div className="flex flex-wrap items-center justify-between gap-[1rem]">
            <h1 className="font-sora phi-text-h2 font-bold text-[#F4F0E9]">{activePage.title}</h1>
            <StatusBadge status={activePage.status} />
          </div>
        </div>

        {activeSlug.startsWith('protocol/') ? (
          <div className="space-y-[1.618rem]">
            <p className="phi-text-body text-[#F4F0E9]/70">
              Attestation v1 defines a canonical 107-byte big-endian binary payload hashed with
              Poseidon2 (4 chunks: 31 + 31 + 31 + 14 bytes) and signed with Schnorr over Grumpkin.
            </p>
            <div className="rounded-lg border border-white/10 bg-[#292929]/50 overflow-x-auto">
              <table className="w-full text-left phi-text-sm border-collapse font-mono">
                <thead>
                  <tr className="border-b border-white/10 text-[#F4F0E9]/50 uppercase phi-text-micro">
                    <th className="py-[0.618rem] px-[0.786rem]">Field</th>
                    <th className="py-[0.618rem] px-[0.786rem]">Type</th>
                    <th className="py-[0.618rem] px-[0.786rem]">Bytes</th>
                    <th className="py-[0.618rem] px-[0.786rem]">Range</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-white/5">
                  {[
                    ['Domain', 'bytes16', '16', '0–15'],
                    ['version', 'u8', '1', '16'],
                    ['feed_id', 'Field (32B)', '32', '17–48'],
                    ['value', 'u128', '16', '49–64'],
                    ['decimals', 'u8', '1', '65'],
                    ['observed_at', 'u64', '8', '66–73'],
                    ['issued_at', 'u64', '8', '74–81'],
                    ['valid_until', 'u64', '8', '82–89'],
                    ['round_id', 'u64', '8', '90–97'],
                    ['source_count', 'u8', '1', '98'],
                    ['spread_bps', 'u32', '4', '99–102'],
                    ['operator_set_id', 'u32', '4', '103–106'],
                  ].map(([f, t, sz, r]) => (
                    <tr key={f}>
                      <td className="py-[0.618rem] px-[0.786rem] text-[#D6A66A]">{f}</td>
                      <td className="py-[0.618rem] px-[0.786rem] text-[#F4F0E9]/80">{t}</td>
                      <td className="py-[0.618rem] px-[0.786rem] text-[#F4F0E9]/65">{sz}</td>
                      <td className="py-[0.618rem] px-[0.786rem] text-[#F4F0E9]/65">{r}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            <CodeBlock
              title="Canonical Constants & Vectors"
              language="txt"
              code={`Domain (ASCII):     VDI-ATTEST-V1 (+ 3 zero bytes)
Domain (Hex):       ${DOMAIN_HEX}
Poseidon2 DST:      ${POSEIDON2_DST}
eth_usd_basic msg:  ${ETH_USD_BASIC_DIGEST}
Generate vectors:   go run ./oracle/cmd/genvectors > spec/vectors.json`}
            />
          </div>
        ) : activeSlug.startsWith('aztec/') ? (
          <div className="space-y-[1.618rem]">
            <p className="phi-text-body text-[#F4F0E9]/70">
              Toolchain: <span className="font-mono">nargo 1.0.0</span>,{' '}
              <span className="font-mono">bb 6.0.0</span>,{' '}
              <span className="font-mono">Aztec 6.0.0</span>,{' '}
              <span className="font-mono">noir-lang/schnorr v0.4.0</span>,{' '}
              <span className="font-mono">noir-lang/poseidon v0.4.0</span>.
            </p>
            <div className="rounded-lg border border-white/10 bg-[#292929]/50 overflow-x-auto">
              <table className="w-full text-left phi-text-sm border-collapse font-mono">
                <thead>
                  <tr className="border-b border-white/10 text-[#F4F0E9]/50 uppercase phi-text-micro">
                    <th className="py-[0.618rem] px-[0.786rem]">UltraHonk Component</th>
                    <th className="py-[0.618rem] px-[0.786rem]">Capsule Path</th>
                    <th className="py-[0.618rem] px-[0.786rem]">Arguments Path</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-white/5 tabular-nums">
                  {[
                    ['Standalone Poseidon2', '385 gates', '385 gates'],
                    ['Standalone Schnorr / Grumpkin', '4,155 gates', '4,155 gates'],
                    ['Consumer verification', '17,072', '18,110'],
                    ['Account entrypoint', '15,777', '15,777'],
                    ['Protocol kernels', '201,884', '201,884'],
                    ['Full Aztec 6.0.0 Tx Total', '234,733', '235,771'],
                  ].map(([c, cap, arg]) => (
                    <tr key={c}>
                      <td className="py-[0.618rem] px-[0.786rem] font-inter text-[#F4F0E9]/85">{c}</td>
                      <td className="py-[0.618rem] px-[0.786rem] text-[#B7D7C0]">{cap}</td>
                      <td className="py-[0.618rem] px-[0.786rem] text-[#F4F0E9]/65">{arg}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        ) : activeSlug.startsWith('oracle/') || activeSlug.startsWith('ops/') ? (
          <div className="space-y-[1.618rem]">
            <CodeBlock
              title="Go Oracle Environment Variables"
              language="env"
              code={`COINGECKO_API=...
COINMARKETCAP_API=...
VDI_OPERATOR_SK=<secret-scalar>   # never commit to Git
VDI_TICK=5m
VDI_DB=./vdi.db
VDI_ADDR=:1234`}
            />
            <CodeBlock
              title="Repository Structure (vdi_aztec/)"
              language="txt"
              code={`vdi_aztec/
├── spec/          (attestation-v1.md, vectors.json)
├── oracle/        (cmd/reporter, cmd/api, cmd/genvectors, internal/attest)
├── contracts/     (vdi_verifier, vdi_consumer)
└── client/typescript/ (@vdi-oracle/sdk)`}
            />
            <CodeBlock
              title="Testing Commands"
              language="bash"
              code={`cd oracle && go test ./internal/attest && go test ./...
cd client/typescript && npm install && npm run codegen && npm test && npm run test:e2e && npm run profile`}
            />
          </div>
        ) : activeSlug.startsWith('security/') ? (
          <div className="space-y-[1.618rem]">
            <div className="rounded-lg border border-white/10 bg-[#292929]/50 overflow-x-auto">
              <table className="w-full text-left phi-text-sm border-collapse">
                <thead>
                  <tr className="border-b border-white/10 text-[#F4F0E9]/50 uppercase phi-text-micro">
                    <th className="py-[0.618rem] px-[0.786rem]">Threat</th>
                    <th className="py-[0.618rem] px-[0.786rem]">Protection</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-white/5">
                  {[
                    ['Modified payload', 'Poseidon2 digest and Schnorr signature verification'],
                    ['Untrusted API / Capsule', 'Verification inside Noir consumer circuit'],
                    ['Wrong feed / decimals', 'Validated against immutable contract config'],
                    ['Expired / stale / future', 'issued_at <= now < valid_until & now - observed_at <= max_age'],
                    ['Older round replay', 'Monotonic last_round_ids rollback protection'],
                  ].map(([t, p]) => (
                    <tr key={t}>
                      <td className="py-[0.618rem] px-[0.786rem] font-medium text-[#D6A66A]">{t}</td>
                      <td className="py-[0.618rem] px-[0.786rem] text-[#F4F0E9]/75">{p}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        ) : (
          <div className="space-y-[1.618rem]">
            {activeSlug === 'intro/overview' && (
              <div className="relative overflow-hidden rounded-xl border border-white/10 bg-[#1B1B1B] px-[1.618rem] py-[2.618rem]">
                <img
                  src="./images/Docs.jpeg"
                  alt="VDI Mascot Banner"
                  className="pointer-events-none absolute inset-0 h-full w-full object-cover object-right opacity-65"
                />
                <div className="pointer-events-none absolute inset-0 bg-gradient-to-r from-[#151515] via-[#151515]/85 to-transparent" />
                <div className="relative z-10 max-w-lg space-y-[0.382rem]">
                  <span className="font-mono phi-text-micro uppercase tracking-wider text-[#D6A66A]">
                    Documentation Portal
                  </span>
                  <h2 className="font-sora phi-text-lead font-bold text-[#F4F0E9]">
                    Build with Verifiable Data Infrastructure
                  </h2>
                  <p className="phi-text-sm text-[#F4F0E9]/70">
                    End-to-end guide from Go Oracle collection to Noir verification in Aztec.
                  </p>
                </div>
              </div>
            )}
            <p className="phi-text-body text-[#F4F0E9]/70">
              VDI separates external data delivery from cryptographic verification. The application
              must never trust the API, TypeScript SDK, or Aztec Capsule — it verifies the canonical
              107-byte Attestation v1 payload inside a Noir circuit.
            </p>
            <div className="rounded-lg border border-white/10 bg-[#292929]/50 p-[1rem] phi-text-sm text-[#F4F0E9]/70 space-y-[0.618rem]">
              <strong className="text-[#F4F0E9] block">Trust Boundaries (§3.2)</strong>
              <p>
                External Providers (untrusted) → Go Oracle (trusted signer in single-op PoC) → REST
                API (untrusted delivery) → SDK (untrusted prep) → Capsule (untrusted carrier) →
                Noir Verifier (enforces signature &amp; protocol rules).
              </p>
            </div>
          </div>
        )}
      </article>
    </div>
  );
}
