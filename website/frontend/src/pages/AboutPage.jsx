import { SDK_SOURCE, SDK_VERSION, AZTEC_VERSION } from '../constants/sdk';
import React from 'react';
import { ArrowRight, GitBranch } from 'lucide-react';
import { REPO_URL } from '../constants/protocol';

// ---------------------------------------------------------------------------
// 7. About (/about)
// ---------------------------------------------------------------------------
export function AboutPage({ navigate }) {
  const limitations = [
    'The contract requires three distinct signatures from five configured operators. If the elected proposer is offline, that feed can miss a round.',
    'Signatures authenticate the operators, not the upstream data. Bybit quotes some assets in USDT, which can trade away from USD.',
    'Operators verify drand BLS signatures. The contract checks the signed beacon fields and randomness, not the BLS proof.',
    'Changing the trusted operator set requires a new consumer instance and a plan for migrating replay state.',
    'The local Go signer is for testing only. Local proof checks are optional and do not establish public testnet acceptance.',
  ];

  const components = [
    ['Go operator', 'Collects observations, validates proposals and persists signing decisions in SQLite.'],
    ['Attestation V2', 'Commits to typed CBOR in a 217-byte header. Operators sign its Poseidon2 digest using Grumpkin Schnorr.'],
    ['Explorer', 'Polls the operators and verifies certificates before adding them to the history.'],
    ['TypeScript SDK', 'Checks commitments, decodes previews and builds PXE capsules for VdiConsumer.'],
    ['Noir verifier', 'Checks the signed header, operator membership, signatures and value and manifest commitments.'],
    ['Aztec consumer', 'Anyone can reuse the current signed round while it is fresh. One address serves 25 feeds, each with its own round and digest.'],
  ];

  return (
    <div className="space-y-[2.618rem] max-w-4xl">
      <div className="space-y-[0.786rem]">
        <h1 className="font-sora phi-text-h2 font-bold text-[#F4F0E9]">About VDI</h1>
        <p className="phi-text-lead text-[#F4F0E9]/75">
          Aztec applications use VDI to check prices, market sessions and drand randomness
          without trusting the server that delivered the data.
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
            <span>VDI · Attestation V2</span>
          </div>
          <p className="phi-text-body text-[#F4F0E9]/80">
            Repository:{' '}
            <a href={REPO_URL} target="_blank" rel="noreferrer" className="underline font-mono break-all">
              {REPO_URL}
            </a>{' '}
            License: MIT. Aztec {AZTEC_VERSION}. SDK {SDK_VERSION}.
          </p>
        </div>
      </div>

      <div className="space-y-[1rem]">
        <h2 className="font-sora phi-text-lead font-semibold text-[#F4F0E9]">
          Known limitations
        </h2>
        <div className="rounded-lg border border-white/10 bg-[#292929]/50 p-[1.618rem]">
          <ul className="space-y-[0.618rem] phi-text-body text-[#F4F0E9]/70 list-disc pl-[1rem]">
            {limitations.map((item) => (
              <li key={item}>{item}</li>
            ))}
          </ul>
        </div>
      </div>

      <div className="space-y-[1rem]">
        <h2 className="font-sora phi-text-lead font-semibold text-[#F4F0E9]">Current implementation</h2>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-[1rem]">
          {components.map(([phase, desc]) => (
            <div key={phase} className="rounded-lg border border-white/10 bg-[#292929]/50 p-[1rem]">
              <span className="font-mono phi-text-body text-[#D6A66A] font-medium">{phase}</span>
              <p className="phi-text-body text-[#F4F0E9]/75 mt-[0.382rem] leading-[1.618]">{desc}</p>
            </div>
          ))}
        </div>
      </div>

      <div className="flex flex-wrap gap-[1rem]">
        <a
          href={REPO_URL}
          target="_blank"
          rel="noreferrer"
          className="inline-flex items-center gap-[0.618rem] rounded-md bg-[#292929] border border-white/15 px-[1rem] py-[0.618rem] phi-text-body font-medium text-[#F4F0E9] hover:border-[#D6A66A]/40"
        >
          <GitBranch className="w-4 h-4" /> QwaQ-dev/vdi_aztec
        </a>
        <a
          href={SDK_SOURCE}
          target="_blank"
          rel="noreferrer"
          className="inline-flex items-center gap-[0.618rem] rounded-md border border-white/10 px-[1rem] py-[0.618rem] phi-text-body font-medium text-[#F4F0E9]/75 hover:text-[#F4F0E9]"
        >
          SDK source
        </a>
        <button
          type="button"
          onClick={() => navigate('docs')}
          className="inline-flex items-center gap-[0.618rem] rounded-md border border-white/10 px-[1rem] py-[0.618rem] phi-text-body font-medium text-[#F4F0E9]/75 hover:text-[#F4F0E9]"
        >
          Explore Docs <ArrowRight className="w-3.5 h-3.5" />
        </button>
      </div>
    </div>
  );
}
