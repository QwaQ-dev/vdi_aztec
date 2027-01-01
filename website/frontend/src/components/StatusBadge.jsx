import React from 'react';
import { AlertTriangle, CheckCircle2, HelpCircle, Layers, XCircle } from 'lucide-react';

// ---------------------------------------------------------------------------
// Reusable UI Components
// ---------------------------------------------------------------------------
export function StatusBadge({ status, size = 'sm' }) {
  const s = (status || 'Unknown').toLowerCase();
  let classes = 'bg-white/5 text-[#F4F0E9]/65 border-white/10';
  let Icon = HelpCircle;

  if (
    ['live', 'implemented', 'online', 'healthy', 'fresh', 'explorer verified', 'verified', 'valid', 'reachable', 'participating'].includes(s)
  ) {
    classes = 'bg-[#B7D7C0]/10 text-[#B7D7C0] border-[#B7D7C0]/25';
    Icon = CheckCircle2;
  } else if (
    ['experimental', 'demo vector', 'demo data', 'degraded', 'stale', 'pending', 'no data', 'not yet valid', 'unavailable'].includes(s)
  ) {
    classes = 'bg-[#D6A66A]/10 text-[#D6A66A] border-[#D6A66A]/30';
    Icon = AlertTriangle;
  } else if (['offline', 'unreachable', 'invalid', 'expired'].includes(s)) {
    classes = 'bg-red-500/10 text-red-400 border-red-500/25';
    Icon = XCircle;
  } else if (['planned', 'reference'].includes(s) || /^v\d/.test(s)) {
    classes = 'bg-white/[0.04] text-[#F4F0E9]/60 border-white/15';
    Icon = Layers;
  }

  return (
    <span
      className={`inline-flex items-center gap-[0.382rem] rounded border px-[0.618rem] py-[0.236rem] font-medium whitespace-nowrap ${
        size === 'xs' ? 'phi-text-micro' : 'phi-text-sm'
      } ${classes}`}
    >
      <Icon className={size === 'xs' ? 'w-3 h-3' : 'w-3.5 h-3.5'} />
      <span>{status}</span>
    </span>
  );
}
