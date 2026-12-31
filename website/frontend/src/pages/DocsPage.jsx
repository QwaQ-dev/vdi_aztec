import { CodeBlock } from '../components/CodeBlock';
import React, { useState, useMemo } from 'react';
import Markdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import { ChevronDown, ChevronRight, Search } from 'lucide-react';
import { REPO_URL } from '../constants/protocol';
import { DOCS_TREE } from '../constants/docsTree';
import { StatusBadge } from '../components/StatusBadge';

// "implemented" -> "Implemented", as StatusBadge expects
const cap = (s = '') => s.charAt(0).toUpperCase() + s.slice(1);

// Tailwind resets all default styles, so every markdown element is styled here.
const el = (Tag, className) => ({ node, ...props }) => <Tag className={className} {...props} />;
const pages = DOCS_TREE.flatMap(group => group.pages);
const MD = {
  h2: el('h2', 'font-sora phi-text-h2 font-bold pt-[1rem]'),
  h3: el('h3', 'font-sora phi-text-lead font-bold'),
  p: el('p', 'phi-text-body text-[#F4F0E9]/70'),
  ul: el('ul', 'list-disc pl-[1.618rem] space-y-[0.382rem] text-[#F4F0E9]/70'),
  ol: el('ol', 'list-decimal pl-[1.618rem] space-y-[0.382rem] text-[#F4F0E9]/70'),
  a: el('a', 'text-[#D6A66A] underline'),
  code: el('code', 'font-mono text-[#D6A66A]'),
  pre: ({ children }) => {
    const language = children.props.className?.replace(/^language-/, '') || 'text';
    return <CodeBlock title="Example" language={language} code={String(children.props.children).replace(/\n$/, '')} />;
  },
  table: ({ node, ...props }) => (
    <div className="overflow-x-auto rounded-lg border border-white/10">
      <table className="w-full phi-text-sm border-collapse" {...props} />
    </div>
  ),
  th: el('th', 'border-b border-white/10 py-[0.618rem] px-[0.786rem] text-left text-[#F4F0E9]/50'),
  td: el('td', 'border-b border-white/5 py-[0.618rem] px-[0.786rem] text-[#F4F0E9]/75'),
};

export function DocsPage({ initialSlug = 'introduction/overview' }) {
  const activeSlug = DOCS_TREE.some(group => group.pages.some(p => p.slug === initialSlug))
    ? initialSlug : 'introduction/overview';
  React.useEffect(() => { window.scrollTo(0, 0); }, [activeSlug]);
  const [searchQuery, setSearchQuery] = useState('');
  const [openSections, setOpenSections] = useState(() =>
    DOCS_TREE.reduce((acc, s) => ({ ...acc, [s.section]: s.pages.some(p => p.slug === activeSlug) }), {})
  );

  const activePage = useMemo(() => {
    for (const s of DOCS_TREE) {
      const found = s.pages.find((p) => p.slug === activeSlug);
      if (found) return { ...found, section: s.section };
    }
    return { ...DOCS_TREE[0].pages[0], section: DOCS_TREE[0].section };
  }, [activeSlug]);

  const index = pages.findIndex(page => page.slug === activeSlug);
  const previous = pages[index - 1];
  const next = pages[index + 1];

  function docLink({ href = '', children }) {
    if (/^(https?:|mailto:|#)/.test(href)) return <a className="text-[#D6A66A] underline" href={href}>{children}</a>;
    const url = new URL(href, 'https://docs.local/' + activePage.path);
    const path = url.pathname.slice(1);
    const group = DOCS_TREE.find(g => g.pages.some(p => p.path === path));
    if (group) {
      const target = group.pages.find(p => p.path === path);
      return <a className="text-[#D6A66A] underline" href={'#/docs/' + target.slug}>{children}</a>;
    }
    const type = path.endsWith('/') ? 'tree' : 'blob';
    return <a className="text-[#D6A66A] underline" href={REPO_URL + '/' + type + '/main/' + path + url.hash}
      target="_blank" rel="noreferrer">{children}</a>;
  }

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
      <aside className="space-y-[1rem] mb-[1.618rem] lg:mb-0 lg:sticky lg:top-24 lg:self-start lg:max-h-[calc(100vh-7rem)] lg:overflow-y-auto">
        <div className="relative">
          <Search className="w-3.5 h-3.5 text-[#F4F0E9]/40 absolute left-[0.786rem] top-1/2 -translate-y-1/2" />
          <input
            type="text"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            aria-label="Search documentation"
            placeholder="Search documentation…"
            className="w-full rounded-md border border-white/10 bg-[#292929]/60 pl-[2.1rem] pr-[0.786rem] py-[0.382rem] phi-text-sm text-[#F4F0E9] placeholder:text-[#F4F0E9]/35 focus:outline-none focus:border-[#D6A66A]/60"
          />
        </div>

        {!filteredTree.length && <p role="status">No matching guides. Try “BTC/USD” or “quorum”.</p>}
        <div className="space-y-[0.382rem]">
          {filteredTree.map((group) => (
            <div key={group.section} className="space-y-[0.236rem]">
              <button
                type="button"
                aria-expanded={Boolean(searchQuery.trim() || openSections[group.section])}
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
              {(searchQuery.trim() || openSections[group.section]) && (
                <div className="space-y-[0.236rem] pl-[0.382rem]">
                  {group.pages.map((p) => {
                    const active = activeSlug === p.slug;
                    return (
                      <a
                        key={p.slug}
                        href={'#/docs/' + p.slug}
                        aria-current={active ? 'page' : undefined}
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
                      </a>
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
        <div className="space-y-[1rem] [overflow-wrap:anywhere]">
          <Markdown remarkPlugins={[remarkGfm]} components={{ ...MD, a: docLink }}>
            {/* the page title is already shown above */}
            {(activePage.content_markdown || '').replace(/^# .*\n+/, '')}
          </Markdown>
        </div>
        <nav aria-label="Related documentation" className="flex justify-between gap-4 border-t border-white/10 pt-5 text-[#D6A66A]">
          {previous && <a href={'#/docs/' + previous.slug}>← {previous.title}</a>}
          {next && <a className="ml-auto text-right" href={'#/docs/' + next.slug}>{next.title} →</a>}
        </nav>
      </article>
    </div>
  );
}