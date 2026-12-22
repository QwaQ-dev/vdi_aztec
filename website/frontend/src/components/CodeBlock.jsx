import React from 'react';
import { CopyButton } from './CopyButton';

export function CodeBlock({ code, language = 'ts', title }) {
  return (
    <div className="rounded-lg border border-white/10 bg-[#1B1B1B] overflow-hidden">
      {title && (
        <div className="flex items-center justify-between px-[1rem] py-[0.618rem] border-b border-white/10 bg-[#222222]">
          <span className="phi-text-sm font-mono text-[#F4F0E9]/60">{title}</span>
          <div className="flex items-center gap-[0.618rem]">
            <span className="phi-text-micro uppercase tracking-wider text-[#F4F0E9]/40 font-mono">
              {language}
            </span>
            <CopyButton text={code} />
          </div>
        </div>
      )}
      <pre className="p-[1rem] overflow-x-auto phi-text-sm leading-[1.618] font-mono text-[#F4F0E9]/90">
        <code>{code}</code>
      </pre>
    </div>
  );
}
