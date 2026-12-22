import React from 'react';

// ---------------------------------------------------------------------------
// Brand Emblem SVG
// ---------------------------------------------------------------------------
export function VDIEmblem({ className = 'w-6 h-6', color = '#D6A66A' }) {
  return (
    <svg
      viewBox="0 0 32 32"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      className={className}
      aria-label="VDI Diamond Emblem"
    >
      <g transform="translate(16 16) rotate(45)">
        <rect x="-8" y="-9.5" width="12.5" height="4.2" rx="0.8" fill={color} />
        <rect x="5.3" y="-8" width="4.2" height="12.5" rx="0.8" fill={color} />
        <rect x="-4.5" y="5.3" width="12.5" height="4.2" rx="0.8" fill={color} />
        <rect x="-9.5" y="-4.5" width="4.2" height="12.5" rx="0.8" fill={color} />
      </g>
    </svg>
  );
}
