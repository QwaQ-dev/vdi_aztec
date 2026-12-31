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
      fetchAttestation(attestationId, local?.feedId)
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
            {att.v2 ? 'Typed Attestation V2' : att.vectorName} · {att.feedName} · operator_set_id = {att.operatorSetId ?? '- '}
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
        <h2 className="font-sora phi-text-body font-semibold text-[#F4F0E9]">Typed Attestation V2 Data</h2>
        <p className="phi-text-sm text-[#F4F0E9]/60">Explorer checks the quorum signatures separately from source verification. Multiple callers can use the same signed round until expiry, the observation age limit or a newer accepted round.</p>
        <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 phi-text-sm">
          {[['Signers', att.signers], ['Threshold', att.threshold], ['Source verified', String(!!att.sourceVerified)], ['Observed', att.observedAt], ['Issued', att.issuedAt], ['Expires', att.validUntil], ['First seen', att.firstSeenAt || '- ']].map(([k,v]) => <div key={k} className="rounded border border-white/5 bg-[#1B1B1B] p-3"><span className="text-[#F4F0E9]/45 block">{k}</span><span className="font-mono text-[#F4F0E9] break-all">{String(v ?? '- ')}</span></div>)}
        </div>
        {[['Digest', att.digest], ['Value CBOR (base64)', att.valueCbor], ['Schema CBOR (base64)', att.schemaCbor], ['Manifest CBOR (base64)', att.manifestCbor], ['Header (base64)', att.header], ['Certificate (base64)', att.certificate]].map(([label, val]) => <div key={label} className="space-y-1"><div className="flex items-center justify-between phi-text-sm text-[#F4F0E9]/55"><span>{label}</span><CopyButton text={val || ''} /></div><div className="font-mono phi-text-sm text-[#F4F0E9]/85 break-all bg-[#151515] border border-white/10 rounded p-3">{val || 'Not supplied'}</div></div>)}
      </div>
    </div>
  );
}
