import { SDK_VERSION, AZTEC_VERSION } from '../constants/sdk';
import React from 'react';
import { ArrowRight, ChevronRight, FileCode2, Globe, KeyRound, ShieldCheck } from 'lucide-react';
import { StatusBadge } from '../components/StatusBadge';

// ---------------------------------------------------------------------------
// 1. Overview Page (/)
// ---------------------------------------------------------------------------
export function OverviewPage({ navigate, lastRefreshed, data }) {
  const ov = data.live ? data.overview : null;
  const kpis = ov
    ? [
        { label: 'Network Status', value: ov.networkStatus, sub: 'Measured from operators', badge: <StatusBadge status={ov.networkStatus} size="xs" /> },
        { label: 'Active Operators', value: `${ov.activeOperators} / ${ov.configuredOperators}`, sub: 'reachable / configured' },
        { label: 'Quorum Model', value: ov.quorumModel, sub: `operator set #${ov.operatorSetId}` },
        { label: 'Registered feeds', value: String(data.feeds.length), sub: ov.currentRoundCount == null ? 'Prices, sessions and drand' : `${ov.currentRoundCount} / ${ov.feedsCount} signed this round` },
        { label: 'Latest Attestation', value: ov.latestAttestationRound != null ? `#${ov.latestAttestationRound}` : '- ', sub: ov.latestAttestationFeed || 'none yet', mono: true },
        { label: 'Last Status Update', value: lastRefreshed.slice(11, 19), sub: 'UTC', mono: true },
      ]
    : [
    { label: 'Network Status', value: 'Unknown', sub: 'Demo data', badge: <StatusBadge status="Unknown" size="xs" /> },
    { label: 'Active Operators', value: 'Unknown', sub: '5 in operator set' },
    { label: 'Quorum Model', value: '3-of-5', sub: 'quorum certificate' },
    { label: 'Registered feeds', value: 'Unknown', sub: 'Awaiting telemetry' },
    { label: 'Latest Attestation', value: '-', sub: 'Awaiting telemetry', mono: true },
    { label: 'Last Status Update', value: lastRefreshed === 'Awaiting telemetry' ? '- ' : lastRefreshed.slice(11, 19), sub: lastRefreshed === 'Awaiting telemetry' ? 'Awaiting telemetry' : 'UTC (demo)', mono: true },
      ];

  const steps = [
    {
      num: '01',
      title: 'Collect & Aggregate',
      desc: 'Operators filter price outliers and calculate a median. Separate handlers fetch market sessions and verify drand beacons.',
      icon: Globe,
    },
    {
      num: '02',
      title: 'Encode & Digest',
      desc: 'Encodes the typed value as canonical CBOR and commits to its value, schema and evidence in the V2 header.',
      icon: FileCode2,
    },
    {
      num: '03',
      title: 'Build the 3-of-5 Certificate',
      desc: 'Each operator signs the same Poseidon2 digest with Schnorr over Grumpkin. The quorum protocol collects three distinct signatures and persists anti-equivocation state per operator.',
      icon: KeyRound,
    },
    {
      num: '04',
      title: 'Verify & Inspect',
      desc: 'The Explorer verifies the certificate against its configured operator set and displays the typed value alongside the signed material.',
      icon: ShieldCheck,
    },
  ];

  return (
    <div className="space-y-[2.618rem]">
      {/* Hero */}
      <section className="relative overflow-hidden rounded-2xl border border-white/10 bg-[#1B1B1B] px-[1.618rem] py-[2.618rem] sm:px-[2.618rem] sm:py-[4.236rem]">
        <img
          src="./images/Hero.jpg"
          alt="VDI Frog Oracle Mascot holding a glowing attestation cube amidst obsidian pillars"
          className="pointer-events-none absolute inset-0 h-full w-full object-cover object-right opacity-85"
        />
        <div className="pointer-events-none absolute inset-0 bg-gradient-to-r from-[#151515] via-[#151515]/80 to-[#151515]/20" />
        <div className="pointer-events-none absolute inset-0 bg-gradient-to-t from-[#151515]/85 via-transparent to-[#151515]/30" />

        <div className="relative z-10 max-w-2xl space-y-[1.618rem]">
          <div className="inline-flex items-center gap-[0.618rem] rounded-full border border-white/15 bg-[#151515]/70 backdrop-blur-sm px-[0.786rem] py-[0.236rem] phi-text-sm text-[#F4F0E9]/80">
            <span className="w-1.5 h-1.5 rounded-full bg-[#D6A66A]" />
            <span>Attestation V2 · 3-of-5 Quorum · Aztec {AZTEC_VERSION} · SDK {SDK_VERSION}</span>
          </div>
          <h1 className="font-sora phi-text-hero font-bold tracking-tight text-[#F4F0E9]">
            Verifiable data.
            <br />
            <span className="text-[#D6A66A]">Private by design.</span>
          </h1>
          <p className="phi-text-lead text-[#F4F0E9]/75 max-w-xl">
            Aztec contracts verify signed prices, market sessions and drand beacons in Noir.
            One consumer contract supports 25 feeds and tracks each feed’s rounds independently.
          </p>
          <div className="flex flex-wrap items-center gap-[1rem] pt-[0.382rem]">
            <button
              type="button"
              onClick={() => navigate('operators')}
              className="inline-flex items-center gap-[0.618rem] rounded-md bg-[#D6A66A] text-[#151515] px-[1.618rem] py-[0.786rem] phi-text-body font-semibold hover:bg-[#D6A66A]/90 transition-colors"
            >
              Explore the network <ArrowRight className="w-4 h-4" />
            </button>
            <button
              type="button"
              onClick={() => navigate('docs')}
              className="inline-flex items-center gap-[0.618rem] rounded-md border border-white/20 bg-[#151515]/60 backdrop-blur-sm text-[#F4F0E9] px-[1.618rem] py-[0.786rem] phi-text-body font-medium hover:bg-[#292929]/80 transition-colors"
            >
              Read the documentation
            </button>
          </div>
        </div>
      </section>

      {/* Network Summary */}
      <section className="space-y-[1rem]">
        <div className="flex items-center justify-between">
          <h2 className="font-sora phi-text-sm font-semibold uppercase tracking-wider text-[#F4F0E9]/60">
            Network Summary
          </h2>
          <span className="phi-text-micro font-mono text-[#D6A66A] border border-[#D6A66A]/30 bg-[#D6A66A]/10 px-[0.618rem] py-[0.236rem] rounded">
            {data.live ? 'LIVE · MEASURED' : data.error ? 'DEMO DATA · API UNREACHABLE' : 'DEMO DATA · API NOT CONFIGURED'}
          </span>
        </div>
        <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-6 gap-[1rem]">
          {kpis.map((k) => (
            <div
              key={k.label}
              className="rounded-lg border border-white/10 bg-[#292929]/70 p-[1rem] flex flex-col justify-between gap-[0.618rem] tabular-nums"
            >
              <span className="phi-text-sm text-[#F4F0E9]/55">{k.label}</span>
              <div className="space-y-[0.236rem]">
                <div className={`font-bold text-[#F4F0E9] ${k.mono ? 'font-mono phi-text-lead' : 'font-sora phi-text-h3'}`}>
                  {k.value}
                </div>
                {k.badge ? k.badge : <span className="phi-text-micro text-[#F4F0E9]/45 block">{k.sub}</span>}
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* Operator Preview */}
      <section className="space-y-[1rem]">
        <div className="flex items-center justify-between">
          <div>
            <h2 className="font-sora phi-text-lead font-semibold text-[#F4F0E9]">
              {data.live ? `Operators (${data.overview.quorumModel} quorum)` : 'Operators (3-of-5 quorum)'}
            </h2>
            <p className="phi-text-sm text-[#F4F0E9]/55 mt-[0.236rem]">
              Missing telemetry is shown as Unknown, never Healthy. Connectivity is distinct from signing and verification.
            </p>
          </div>
          <button
            type="button"
            onClick={() => navigate('operators')}
            className="phi-text-sm text-[#D6A66A] hover:underline inline-flex items-center gap-1"
          >
            View all <ArrowRight className="w-3.5 h-3.5" />
          </button>
        </div>

        <div className="rounded-lg border border-white/10 bg-[#292929]/50 overflow-x-auto">
          <table className="w-full text-left border-collapse min-w-[700px]">
            <thead>
              <tr className="border-b border-white/10 phi-text-micro uppercase tracking-wider text-[#F4F0E9]/50">
                <th className="py-[0.786rem] px-[1rem] font-medium">Operator</th>
                <th className="py-[0.786rem] px-[1rem] font-medium">Role</th>
                <th className="py-[0.786rem] px-[1rem] font-medium">Connectivity</th>
                <th className="py-[0.786rem] px-[1rem] font-medium">Signing</th>
                <th className="py-[0.786rem] px-[1rem] font-medium">Verification</th>
                <th className="py-[0.786rem] px-[1rem] font-medium text-right">Details</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-white/5 phi-text-body">
              {data.operators.map((op) => (
                <tr
                  key={op.id}
                  onClick={() => navigate('operators', op.id)}
                  className="hover:bg-white/[0.03] cursor-pointer transition-colors"
                >
                  <td className="py-[0.786rem] px-[1rem] font-mono phi-text-sm text-[#F4F0E9]">{op.id}</td>
                  <td className="py-[0.786rem] px-[1rem] phi-text-sm text-[#F4F0E9]/65">{op.slotType}</td>
                  <td className="py-[0.786rem] px-[1rem]"><StatusBadge status={op.connectivity} size="xs" /></td>
                  <td className="py-[0.786rem] px-[1rem]"><StatusBadge status={op.signingHealth} size="xs" /></td>
                  <td className="py-[0.786rem] px-[1rem]"><StatusBadge status={op.verification} size="xs" /></td>
                  <td className="py-[0.786rem] px-[1rem] text-right phi-text-sm text-[#D6A66A] font-medium">
                    Inspect <ChevronRight className="w-3.5 h-3.5 inline" />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      {/* Feed Preview */}
      <section className="space-y-[1rem]">
        <div className="flex items-center justify-between">
          <div>
            <h2 className="font-sora phi-text-lead font-semibold text-[#F4F0E9]">Configured Feeds</h2>
            <p className="phi-text-sm text-[#F4F0E9]/55 mt-[0.236rem]">
              {data.live
                ? `${data.feeds.length} configured feeds. ${data.feeds.filter(f => f.freshness === "Valid").length} have an unexpired certificate.`
                : 'Prices, market sessions and drand beacons. Connect to Explorer to see current values.'}
            </p>
          </div>
          <button
            type="button"
            onClick={() => navigate('feeds')}
            className="phi-text-sm text-[#D6A66A] hover:underline inline-flex items-center gap-1"
          >
            View all feeds <ArrowRight className="w-3.5 h-3.5" />
          </button>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-[1.618rem]">
          {data.feeds.slice(0, 2).map((f) => (
            <button
              key={f.id}
              type="button"
              onClick={() => navigate('feeds', f.id)}
              className="text-left rounded-lg border border-white/10 bg-[#292929]/60 p-[1.618rem] hover:border-[#D6A66A]/40 hover:bg-[#292929] transition-colors space-y-[1rem]"
            >
              <div className="flex items-start justify-between gap-[0.618rem]">
                <div>
                  <span className="phi-text-micro uppercase tracking-wider text-[#F4F0E9]/45 font-mono">
                    {f.category}
                  </span>
                  <h3 className="font-sora phi-text-lead font-bold text-[#F4F0E9]">{f.name}</h3>
                </div>
                <StatusBadge status={f.freshness} size="xs" />
              </div>

              <div className="font-sora phi-text-h2 font-bold text-[#F4F0E9] tabular-nums">
                {f.freshness === 'Valid' ? f.latestValue : 'No current value'}
              </div>

              <div className="grid grid-cols-2 sm:grid-cols-4 gap-[0.618rem] phi-text-micro font-mono text-[#F4F0E9]/60 pt-[0.618rem] border-t border-white/5">
                <div>schema: {f.schema}</div>
                <div>signers: {f.signers ?? '-'}</div>
                <div>threshold: {f.threshold ?? '-'}</div>
                <div className="text-[#D6A66A]">round #{f.roundId ?? '- '}</div>
              </div>
            </button>
          ))}
        </div>
      </section>

      {/* 4-Step Protocol Explanation */}
      <section className="space-y-[1rem]">
        <h2 className="font-sora phi-text-lead font-semibold text-[#F4F0E9]">How VDI Works</h2>
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-[1rem]">
          {steps.map((s) => {
            const Icon = s.icon;
            return (
              <div
                key={s.num}
                className="rounded-lg border border-white/10 bg-[#292929]/50 p-[1.618rem] space-y-[0.786rem]"
              >
                <div className="flex items-center justify-between">
                  <span className="font-mono phi-text-sm text-[#D6A66A]">{s.num}</span>
                  <Icon className="w-4 h-4 text-[#F4F0E9]/50" />
                </div>
                <h3 className="font-sora phi-text-body font-semibold text-[#F4F0E9]">{s.title}</h3>
                <p className="phi-text-sm text-[#F4F0E9]/60 leading-[1.618]">{s.desc}</p>
              </div>
            );
          })}
        </div>
      </section>
    </div>
  );
}
