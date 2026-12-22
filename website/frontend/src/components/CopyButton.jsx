import React, { useState } from 'react';
import { Check, Copy } from 'lucide-react';

export function CopyButton({ text, label = '' }) {
  const [copied, setCopied] = useState(false);
  const handleCopy = (e) => {
    e.stopPropagation();
    if (navigator?.clipboard?.writeText) {
      navigator.clipboard.writeText(text).catch(() => {});
    }
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  };
  return (
    <button
      type="button"
      onClick={handleCopy}
      title="Copy to clipboard"
      className="inline-flex items-center gap-1 rounded px-[0.382rem] py-[0.236rem] phi-text-sm text-[#F4F0E9]/50 hover:text-[#F4F0E9] hover:bg-white/5 focus:outline-none focus:ring-1 focus:ring-[#D6A66A]/60 transition-colors"
    >
      {copied ? (
        <>
          <Check className="w-3.5 h-3.5 text-[#B7D7C0]" />
          {label && <span className="text-[#B7D7C0]">Copied</span>}
        </>
      ) : (
        <>
          <Copy className="w-3.5 h-3.5" />
          {label && <span>{label}</span>}
        </>
      )}
    </button>
  );
}
