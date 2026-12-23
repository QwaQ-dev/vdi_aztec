import React from 'react';
import { ArrowRight, GitBranch, ShieldAlert } from 'lucide-react';
import { REPO_URL } from '../constants/protocol';

// ---------------------------------------------------------------------------
// 7. About (/about)
// ---------------------------------------------------------------------------
export function AboutPage({ navigate }) {
  const limitations = [
    'Quorum: 3-of-5 tolerates crashed operators, not Byzantine ones. Only 3-of-5 is supported on chain.',
    'Limited feed set: BTC/USD and ETH/USD in initial implementation.',
    'Consumer configuration: BTC/USD, ETH/USD and the operator set are fixed at deployment time.',
    'Key rotation: complete rotation and operator-set registry remain future work.',
    'External provider trust: Bybit quotes in USDT (depeg risk); signatures do not prove source honesty.',
    'Reference signer: Go signer is not constant-time (not hardened for production).',
    'No independent audit: project is unaudited and experimental.',
    'No chain_id: Attestation v1 does not bind a chain identifier in the payload.',
    'Private execution scope: Capsule flow targets transaction-scoped private execution.',
    'Round semantics: a fresh round can be reused; apps needing one-time use must track it themselves.',
  ];

  const roadmap = [
    ['Phase 1', 'Cryptographic foundation (Attestation v1, Poseidon2, Schnorr, Noir verifier, vectors)'],
    ['Phase 2', 'Oracle infrastructure (Go Oracle, CoinGecko/CMC/Bybit, outlier filter, SQLite, REST API)'],
    ['Phase 3', 'Aztec integration (quorum Capsule, consumer contract, TypeScript SDK, testnet E2E flow)'],
    ['Phase 4', 'Developer experience (Docs hub, stable schemas, payload decoder, examples)'],
    ['Phase 5', 'Operational hardening (constant-time signer/HSM, key rotation, monitoring, audit)'],
    ['Phase 6', 'Distributed operators (3-of-5 quorum and consumer implemented; SDK 0.2.0 release prepared; next: npm publication and independent hosting)'],
  ];

  return (
    <div className="space-y-[2.618rem] max-w-4xl">
      <div className="space-y-[0.786rem]">
        <h1 className="font-sora phi-text-h2 font-bold text-[#F4F0E9]">About VDI</h1>
        <p className="phi-text-body text-[#F4F0E9]/70">
          Verifiable Data Infrastructure (VDI) delivers externally sourced data to private Aztec
          applications in a cryptographically verifiable format.
        </p>
      </div>

      <div className="rounded-lg border border-[#D6A66A]/35 bg-[#D6A66A]/10 p-[1.618rem] flex flex-col sm:flex-row sm:items-center gap-[1rem]">
        <img
          src="./images/mascot_standing.jpeg"
          alt="VDI Mascot"
          className="w-16 h-16 rounded-lg object-cover border border-white/10 shrink-0"
        />
        <div className="space-y-[0.382rem]">
          <div className="flex items-center gap-[0.618rem] text-[#D6A66A] font-sora font-semibold phi-text-body">
            <ShieldAlert className="w-4 h-4" />
            <span>Unaudited · Experimental Proof of Concept</span>
          </div>
          <p className="phi-text-sm text-[#F4F0E9]/80">
            Repository:{' '}
            <a href={REPO_URL} target="_blank" rel="noreferrer" className="underline font-mono">
              {REPO_URL}
            </a>{' '}
            · License: MIT · Target: Aztec 6.0.0 · SDK: 0.2.0 release pending
          </p>
        </div>
      </div>

      <div className="space-y-[1rem]">
        <h2 className="font-sora phi-text-lead font-semibold text-[#F4F0E9]">
          Known Limitations (§18)
        </h2>
        <div className="rounded-lg border border-white/10 bg-[#292929]/50 p-[1.618rem]">
          <ul className="space-y-[0.618rem] phi-text-sm text-[#F4F0E9]/70 list-disc pl-[1rem]">
            {limitations.map((item) => (
              <li key={item}>{item}</li>
            ))}
          </ul>
        </div>
      </div>

      <div className="space-y-[1rem]">
        <h2 className="font-sora phi-text-lead font-semibold text-[#F4F0E9]">Roadmap (§19)</h2>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-[1rem]">
          {roadmap.map(([phase, desc]) => (
            <div key={phase} className="rounded-lg border border-white/10 bg-[#292929]/50 p-[1rem]">
              <span className="font-mono phi-text-sm text-[#D6A66A] font-medium">{phase}</span>
              <p className="phi-text-sm text-[#F4F0E9]/75 mt-[0.382rem] leading-[1.618]">{desc}</p>
            </div>
          ))}
        </div>
      </div>

      <div className="flex gap-[1rem]">
        <a
          href={REPO_URL}
          target="_blank"
          rel="noreferrer"
          className="inline-flex items-center gap-[0.618rem] rounded-md bg-[#292929] border border-white/15 px-[1rem] py-[0.618rem] phi-text-sm font-medium text-[#F4F0E9] hover:border-[#D6A66A]/40"
        >
          <GitBranch className="w-4 h-4" /> QwaQ-dev/vdi_aztec
        </a>
        <a
          href="https://www.npmjs.com/package/@vdi_aztec/sdk"
          target="_blank"
          rel="noreferrer"
          className="inline-flex items-center gap-[0.618rem] rounded-md border border-white/10 px-[1rem] py-[0.618rem] phi-text-sm font-medium text-[#F4F0E9]/75 hover:text-[#F4F0E9]"
        >
          npm SDK
        </a>
        <button
          type="button"
          onClick={() => navigate('docs')}
          className="inline-flex items-center gap-[0.618rem] rounded-md border border-white/10 px-[1rem] py-[0.618rem] phi-text-sm font-medium text-[#F4F0E9]/75 hover:text-[#F4F0E9]"
        >
          Explore Docs <ArrowRight className="w-3.5 h-3.5" />
        </button>
      </div>
    </div>
  );
}
