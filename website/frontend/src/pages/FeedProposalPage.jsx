import React, { useState } from 'react';
import { ArrowLeft, CheckCircle2 } from 'lucide-react';
import { FEED_CATEGORIES } from '../constants/feedCatalog';
import { submitFeedProposal } from '../api/vdiApi';

const inputClass = 'w-full rounded-md border border-white/10 bg-[#202020] px-3 py-2.5 phi-text-body text-[#F4F0E9] placeholder:text-[#F4F0E9]/30 outline-none focus:border-[#D6A66A]/60';
const labelClass = 'block phi-text-body font-medium text-[#F4F0E9]/75 mb-1.5';

export function FeedProposalPage({ navigate }) {
  const [form, setForm] = useState({
    category: 'crypto_digital_assets', requested_data: '', description: '',
    use_case: '', suggested_sources: '', desired_update_interval: '',
    suggested_type: 'decimal', unit: '', contact: '', project_url: '',
    honeypot: '',
  });
  const [state, setState] = useState({ loading: false, error: '', result: null });
  const update = (key) => (event) => setForm((current) => ({ ...current, [key]: event.target.value }));

  const onSubmit = async (event) => {
    event.preventDefault();
    setState({ loading: true, error: '', result: null });
    const payload = {
      category: form.category,
      requested_data: form.requested_data.trim(),
      description: form.description.trim(),
      use_case: form.use_case.trim(),
      suggested_sources: form.suggested_sources.split('\n').map((v) => v.trim()).filter(Boolean),
      desired_update_interval: form.desired_update_interval.trim() || null,
      suggested_type: form.suggested_type,
      unit: form.unit.trim() || null,
      contact: form.contact.trim() || null,
      project_url: form.project_url.trim() || null,
      honeypot: form.honeypot,
    };
    try {
      const result = await submitFeedProposal(payload);
      setState({ loading: false, error: '', result });
    } catch (error) {
      setState({ loading: false, error: error.message || 'Could not submit proposal.', result: null });
    }
  };

  if (state.result) {
    return (
      <div className="max-w-2xl space-y-6">
        <button type="button" onClick={() => navigate('feeds')} className="inline-flex items-center gap-2 phi-text-body text-[#F4F0E9]/60 hover:text-[#F4F0E9]">
          <ArrowLeft className="w-3.5 h-3.5" /> Back to Feed Catalog
        </button>
        <div className="rounded-lg border border-[#B7D7C0]/25 bg-[#B7D7C0]/5 p-6 space-y-3">
          <CheckCircle2 className="w-7 h-7 text-[#B7D7C0]" />
          <h1 className="font-sora phi-text-h3 font-semibold">Proposal submitted</h1>
          <p className="phi-text-body text-[#F4F0E9]/65">Your request was accepted by the VDI API for review. Submission does not guarantee implementation.</p>
          {state.result.id && <p className="font-mono phi-text-body text-[#F4F0E9]/60">Reference: {state.result.id}</p>}
          <button type="button" onClick={() => navigate('feeds')} className="text-[#D6A66A] phi-text-body hover:underline">Return to catalog →</button>
        </div>
      </div>
    );
  }

  return (
    <div className="max-w-3xl space-y-6">
      <button type="button" onClick={() => navigate('feeds')} className="inline-flex items-center gap-2 phi-text-body text-[#F4F0E9]/60 hover:text-[#F4F0E9]">
        <ArrowLeft className="w-3.5 h-3.5" /> Back to Feed Catalog
      </button>
      <div className="space-y-2">
        <p className="font-mono phi-text-sm uppercase tracking-[0.16em] text-[#D6A66A]">COMMUNITY / FEED REQUEST</p>
        <h1 className="font-sora phi-text-h2 font-bold">Propose a Feed</h1>
        <p className="phi-text-body text-[#F4F0E9]/60">Tell us what data your application needs. Every request is reviewed manually; a submission is not a commitment to implement the feed.</p>
      </div>

      <form onSubmit={onSubmit} className="rounded-lg border border-white/10 bg-[#222222]/60 p-4 sm:p-6 space-y-5">
        <div>
          <label className={labelClass} htmlFor="proposal-category">Category *</label>
          <select id="proposal-category" required value={form.category} onChange={update('category')} className={inputClass}>
            {FEED_CATEGORIES.map((category) => <option key={category.id} value={category.id}>{category.name}</option>)}
          </select>
        </div>
        <div>
          <label className={labelClass} htmlFor="proposal-data">Requested data / Feed ID *</label>
          <input id="proposal-data" required maxLength={120} value={form.requested_data} onChange={update('requested_data')} placeholder="e.g. AZTEC/USD or WEATHER/LOCATION/TEMP" className={inputClass} />
        </div>
        <div>
          <label className={labelClass} htmlFor="proposal-description">What data should VDI provide? *</label>
          <textarea id="proposal-description" required maxLength={3000} rows={4} value={form.description} onChange={update('description')} placeholder="Describe the value, event or measurement and its semantics." className={inputClass} />
        </div>
        <div>
          <label className={labelClass} htmlFor="proposal-use-case">Intended use case *</label>
          <textarea id="proposal-use-case" required maxLength={2000} rows={3} value={form.use_case} onChange={update('use_case')} placeholder="What would your application or smart contract do with this data?" className={inputClass} />
        </div>
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label className={labelClass} htmlFor="proposal-type">Suggested value type</label>
            <select id="proposal-type" value={form.suggested_type} onChange={update('suggested_type')} className={inputClass}>
              {['decimal', 'bool', 'enum', 'string', 'bytes', 'other'].map((type) => <option key={type} value={type}>{type}</option>)}
            </select>
          </div>
          <div>
            <label className={labelClass} htmlFor="proposal-unit">Unit / denomination</label>
            <input id="proposal-unit" maxLength={80} value={form.unit} onChange={update('unit')} placeholder="e.g. USD, Celsius, status" className={inputClass} />
          </div>
        </div>
        <div>
          <label className={labelClass} htmlFor="proposal-sources">Suggested sources (optional)</label>
          <textarea id="proposal-sources" rows={2} maxLength={1500} value={form.suggested_sources} onChange={update('suggested_sources')} placeholder="Provider names or URLs, one per line" className={inputClass} />
          <p className="phi-text-sm text-[#F4F0E9]/35 mt-1">Submitted URLs are reviewed manually and are not fetched automatically.</p>
        </div>
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label className={labelClass} htmlFor="proposal-interval">Desired update interval</label>
            <input id="proposal-interval" maxLength={40} value={form.desired_update_interval} onChange={update('desired_update_interval')} placeholder="e.g. 60s, 1h, event-based" className={inputClass} />
          </div>
          <div>
            <label className={labelClass} htmlFor="proposal-contact">Contact (optional)</label>
            <input id="proposal-contact" maxLength={160} value={form.contact} onChange={update('contact')} placeholder="Email or X handle" className={inputClass} />
          </div>
        </div>
        <div>
          <label className={labelClass} htmlFor="proposal-project">Project URL (optional)</label>
          <input id="proposal-project" type="url" maxLength={500} value={form.project_url} onChange={update('project_url')} placeholder="https://" className={inputClass} />
        </div>
        <div className="hidden" aria-hidden="true">
          <label htmlFor="proposal-website">Website</label>
          <input id="proposal-website" tabIndex={-1} autoComplete="off" value={form.honeypot} onChange={update('honeypot')} />
        </div>
        {state.error && <div role="alert" className="rounded border border-red-400/25 bg-red-400/5 px-3 py-2 phi-text-body text-red-300">{state.error}</div>}
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-t border-white/10 pt-4">
          <p className="phi-text-sm text-[#F4F0E9]/35 max-w-sm">Do not submit API keys, passwords, secrets or sensitive personal information.</p>
          <button type="submit" disabled={state.loading} className="rounded-md bg-[#D6A66A] px-5 py-2.5 phi-text-body font-semibold text-[#151515] hover:bg-[#e1b77f] disabled:opacity-50 disabled:cursor-wait">
            {state.loading ? 'Submitting…' : 'Submit proposal'}
          </button>
        </div>
      </form>
    </div>
  );
}
