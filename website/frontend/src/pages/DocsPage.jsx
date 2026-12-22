import React, { useState, useMemo } from 'react';
import Markdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import { ChevronDown, ChevronRight, Search } from 'lucide-react';
import { DOCS_TREE } from '../constants/docsTree';
import { StatusBadge } from '../components/StatusBadge';

// "implemented" -> "Implemented", as StatusBadge expects
const cap = (s = '') => s.charAt(0).toUpperCase() + s.slice(1);

// Tailwind resets all default styles, so every markdown element is styled here.
const el = (Tag, className) => ({ node, ...props }) => <Tag className={className} {...props} />;
const MD = {
  h2: el('h2', 'font-sora phi-text-h2 font-bold pt-[1rem]'),
  h3: el('h3', 'font-sora phi-text-lead font-bold'),
  p: el('p', 'phi-text-body text-[#F4F0E9]/70'),
  ul: el('ul', 'list-disc pl-[1.618rem] space-y-[0.382rem] text-[#F4F0E9]/70'),
  ol: el('ol', 'list-decimal pl-[1.618rem] space-y-[0.382rem] text-[#F4F0E9]/70'),
  a: el('a', 'text-[#D6A66A] underline'),
  code: el('code', 'font-mono text-[#D6A66A]'),
  pre: el('pre', 'overflow-x-auto rounded-lg border border-white/10 bg-[#1B1B1B] p-[1rem] phi-text-sm [&_code]:text-[#F4F0E9]/90'),
  table: ({ node, ...props }) => (
    <div className="overflow-x-auto rounded-lg border border-white/10">
      <table className="w-full phi-text-sm border-collapse" {...props} />
    </div>
  ),
  th: el('th', 'border-b border-white/10 py-[0.618rem] px-[0.786rem] text-left text-[#F4F0E9]/50'),
  td: el('td', 'border-b border-white/5 py-[0.618rem] px-[0.786rem] text-[#F4F0E9]/75'),
};

export function DocsPage({ initialSlug = 'introduction/overview' }) {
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
        (p) => `${p.title} ${s.section} ${p.content_markdown || ''}`.toLowerCase().includes(q)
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
                <span className='phi-text-body'>{group.section}</span>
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
                        <span className="truncate phi-text-sm">{p.title}</span>
                        <span
                          className={`w-1.5 h-1.5 rounded-full shrink-0 ${
                            cap(p.status) === 'Implemented'
                              ? 'bg-[#B7D7C0]'
                              : cap(p.status) === 'Experimental'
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

      <article className="space-y-[1.618rem] min-w-0">
        <div className="border-b border-white/10 pb-[1.618rem] space-y-[0.618rem]">
          <div className="phi-text-sm text-[#F4F0E9]/50 font-mono">
            {activePage.section} / {activePage.title}
          </div>
          <div className="flex flex-wrap items-center justify-between gap-[1rem]">
            <h1 className="font-sora phi-text-h2 font-bold text-[#F4F0E9]">{activePage.title}</h1>
            <StatusBadge status={cap(activePage.status)} />
          </div>
        </div>
        {activePage.slug === 'introduction/overview' && (
          <img src="./images/Docs.jpeg" alt="VDI banner" className="w-full h-48 object-cover object-right rounded-xl" />
        )}
        <div className="space-y-[1rem]">
          <Markdown remarkPlugins={[remarkGfm]} components={MD}>
            {/* the page title is already shown above */}
            {(activePage.content_markdown || '').replace(/^# .*\n+/, '')}
          </Markdown>
        </div>
      </article>
    </div>
  );
}