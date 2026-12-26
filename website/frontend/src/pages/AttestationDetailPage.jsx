import React, { useState, useEffect } from 'react';
import { ArrowLeft } from 'lucide-react';
import { fetchAttestation } from '../api/vdiApi';
import { FALLBACK_ATTESTATIONS } from '../constants/fallbackData';
import { StatusBadge } from '../components/StatusBadge';
import { CopyButton } from '../components/CopyButton';

export function AttestationDetailPage({ attestationId, navigate, data }) {
  // round ids are shared by all feeds, so an attestation is identified by "feed:round"
  const local = data.attestations.find((a) => (a.id ?? String(a.roundId)) === attestationId);
  const [fetched, setFetched] = useState(null);
  const [notFound, setNotFound] = useState(false);
  useEffect(() => {
    let alive = true;
    setFetched(null);
    setNotFound(false);
    if (data.live) {
      fetchAttestation(attestationId)
        .then((a) => alive && setFetched(a))
        .catch(() => alive && setNotFound(true));
    }
    return () => {
      alive = false;
    };
  }, [attestationId, data.live]);
  const att = fetched || local || (data.live ? null : FALLBACK_ATTESTATIONS[0]);

  if (!att) {
    return (
      <div className="space-y-[1.618rem]">
        <button
          type="button"
          onClick={() => navigate('attestations')}
          className="inline-flex items-center gap-[0.382rem] phi-text-sm text-[#F4F0E9]/60 hover:text-[#F4F0E9]"
        >
          <ArrowLeft className="w-3.5 h-3.5" /> Back to Attestations
        </button>
        <p className="phi-text-body text-[#F4F0E9]/65">
          {notFound ? 'Attestation not found.' : 'Loading attestation…'}
        </p>
      </div>
    );
  }

  return (
    <div className="space-y-[1.618rem]">
      <button
        type="button"
        onClick={() => navigate('attestations')}
        className="inline-flex items-center gap-[0.382rem] phi-text-sm text-[#F4F0E9]/60 hover:text-[#F4F0E9]"
      >
        <ArrowLeft className="w-3.5 h-3.5" /> Back to Attestations
      </button>

      <div className="flex flex-wrap items-start justify-between gap-[1rem] border-b border-white/10 pb-[1.618rem]">
        <div>
          <div className="flex items-center gap-[0.786rem]">
            <h1 className="font-sora phi-text-h2 font-bold font-mono text-[#F4F0E9]">
              Round #{att.roundId}
            </h1>
            <StatusBadge status={att.result} />
          </div>
          <p className="phi-text-sm text-[#F4F0E9]/55 mt-[0.382rem] font-mono">
            {att.vectorName} · {att.feedName} · operator_set_id = {att.operatorSetId}
          </p>
        </div>
        <div className="text-right">
          <span className="phi-text-sm text-[#F4F0E9]/50 block">Attested Value</span>
          <span className="font-sora phi-text-h2 font-bold tabular-nums text-[#F4F0E9]">
            {att.value}
          </span>
        </div>
      </div>

      <div className="rounded-lg border border-white/10 bg-[#292929]/50 p-[1.618rem] space-y-[1rem]">
        <h2 className="font-sora phi-text-body font-semibold text-[#F4F0E9]">
          Decoded Attestation v1 Fields (107 bytes)
        </h2>
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-[0.786rem] phi-text-sm font-mono">
          {[
            ['domain (0..15)', att.domain],
            ['version (16)', att.version],
            ['value u128 (49..64)', att.rawValue],
            ['decimals u8 (65)', att.decimals],
            ['round_id u64 (90..97)', att.roundId],
            ['source_count u8 (98)', att.sourceCount],
            ['spread_bps u32 (99..102)', att.spreadBps],
            ['operator_set_id u32 (103..106)', att.operatorSetId],
            ['observed_at (66..73)', att.observedAt],
          ].map(([k, v]) => (
            <div key={k} className="rounded border border-white/5 bg-[#1B1B1B] p-[0.786rem]">
              <span className="text-[#F4F0E9]/45 block mb-[0.236rem]">{k}</span>
              <span className="text-[#F4F0E9]/90 break-all">{String(v)}</span>
            </div>
          ))}
        </div>
      </div>

      <div className="rounded-lg border border-white/10 bg-[#292929]/50 p-[1.618rem] space-y-[1rem]">
        <h2 className="font-sora phi-text-body font-semibold text-[#F4F0E9]">
          Cryptographic Material
        </h2>
        {[
          ['Raw Payload Hex (107 bytes)', att.payloadHex],
          ['Poseidon2 Digest (BN254)', att.digest],
          [att.signatures ? 'Schnorr Signature s (first signer, 32B BE)' : 'Schnorr Signature s (32B BE)', att.sigS],
          [att.signatures ? 'Schnorr Signature e (first signer, 32B BE)' : 'Schnorr Signature e (32B BE)', att.sigE],
        ].map(([label, val]) => (
          <div key={label} className="space-y-[0.236rem]">
            <div className="flex items-center justify-between phi-text-sm text-[#F4F0E9]/55">
              <span>{label}</span>
              <CopyButton text={val} />
            </div>
            <div className="font-mono phi-text-sm text-[#F4F0E9]/85 break-all bg-[#151515] border border-white/10 rounded p-[0.618rem]">
              {val}
            </div>
          </div>
        ))}
      </div>

      {att.signatures && att.signatures.length > 0 && (
        <div className="rounded-lg border border-white/10 bg-[#292929]/50 p-[1.618rem] space-y-[1rem]">
          <h2 className="font-sora phi-text-body font-semibold text-[#F4F0E9]">
            Quorum Signatures -  {att.signers} of {att.threshold} required
          </h2>
          {att.signatures.map((sg) => (
            <div key={sg.signerId} className="space-y-[0.236rem]">
              <div className="flex items-center justify-between phi-text-sm text-[#F4F0E9]/55">
                <span className="font-mono">{sg.operatorId}</span>
                <CopyButton text={`s=${sg.s} e=${sg.e}`} />
              </div>
              <div className="font-mono phi-text-sm text-[#F4F0E9]/85 break-all bg-[#151515] border border-white/10 rounded p-[0.618rem]">
                s: {sg.s}
                <br />
                e: {sg.e}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
