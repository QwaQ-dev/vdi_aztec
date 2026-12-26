import React, { useState } from 'react';
import { POSEIDON2_DST, SAMPLE_ETH_USD_PAYLOAD_HEX } from '../constants/protocol';
import { FALLBACK_ATTESTATIONS } from '../constants/fallbackData';
import { decodeAttestationV1Payload } from '../utils/attestation';
import { truncateMiddle } from '../utils/format';
import { CodeBlock } from '../components/CodeBlock';
import { AZTEC_VERSION, INSTALL_COMMAND, SDK_VERSION } from '../constants/sdk';
import integrationExample from '../examples/aztec-integration.mjs?raw';

// ---------------------------------------------------------------------------
// 5. Developers Portal (/developers)
// ---------------------------------------------------------------------------
export function DevelopersPage() {
  const [tab, setTab] = useState('quickstart');
  const [hexInput, setHexInput] = useState(SAMPLE_ETH_USD_PAYLOAD_HEX);
  const [decodeResult, setDecodeResult] = useState(() =>
    decodeAttestationV1Payload(SAMPLE_ETH_USD_PAYLOAD_HEX)
  );
  const [sigInput, setSigInput] = useState(FALLBACK_ATTESTATIONS[0].sigS);
  const [verifyMsg, setVerifyMsg] = useState(null);
  const [preflightResult, setPreflightResult] = useState(null);
  const [maxAgeSeconds, setMaxAgeSeconds] = useState('900');

  const tabs = [
    { key: 'quickstart', label: 'Quickstart' },
    { key: 'api', label: 'API Reference' },
    { key: 'decoder', label: 'Attestation Preflight (No Crypto)' },
    { key: 'usecases', label: 'Use Cases' },
    { key: 'verifier', label: 'Signature Verifier' },
  ];

  return (
    <div className="space-y-[1.618rem]">
      <div className="space-y-[0.618rem]">
        <h1 className="font-sora phi-text-h2 font-bold text-[#F4F0E9]">Developer Portal</h1>
        <p className="phi-text-body text-[#F4F0E9]/65 max-w-2xl">
          Reusable Noir verifier, SDK preflight, Go Oracle workflow, the npm package{' '}
          <a href="https://www.npmjs.com/package/@vdi_aztec/sdk" target="_blank" rel="noreferrer" className="font-mono text-[#D6A66A] underline">@vdi_aztec/sdk</a>,
          3-of-5 Aztec Capsule integration, REST API, and Attestation v1 utilities.
        </p>
      </div>

      <div className="flex flex-wrap gap-[0.382rem] border-b border-white/10 pb-[0.786rem]">
        {tabs.map((t) => (
          <button
            key={t.key}
            type="button"
            onClick={() => setTab(t.key)}
            className={`px-[1rem] py-[0.618rem] rounded-md phi-text-body font-medium transition-colors ${
              tab === t.key
                ? 'bg-[#D6A66A]/15 text-[#D6A66A] border border-[#D6A66A]/35'
                : 'text-[#F4F0E9]/65 hover:text-[#F4F0E9] hover:bg-white/5 border border-transparent'
            }`}
          >
            {t.label}
          </button>
        ))}
      </div>

      {tab === 'quickstart' && (
        <div className="space-y-[1.618rem]">
          <CodeBlock
            title={`1. Install the 3-of-5 quorum SDK ${SDK_VERSION} (Node.js >= 24.15)`}
            language="bash"
            code={INSTALL_COMMAND}
          />
          <CodeBlock
            title="2. Save as your_file.js, next to your pinned operator_set.json"
            language="js"
            code={integrationExample}
          />
          <CodeBlock
            title="3. Run against your deployed consumer"
            language="bash"
            code="VDI_CONSUMER_ADDRESS=0xYOUR_CONSUMER node your_file.js"
          />
          <p className="phi-text-sm text-[#F4F0E9]/55">
            The source SDK is quorum version {SDK_VERSION}; npm currently lists legacy 0.1.0, so publish/verify the quorum release before installing it from the registry. The local check is a non-cryptographic preflight only; Noir verifies the 3-of-5 signatures. The SDK contract artifact is built
            with Aztec {AZTEC_VERSION}, while Aztec Testnet documentation lists 6.1.0: this combination has not been
            verified end to end. See Docs for deployment parameters and troubleshooting.
          </p>
        </div>
      )}

      {tab === 'api' && (
        <div className="space-y-[1rem]">
          <p className="phi-text-sm text-[#F4F0E9]/60">
            The REST API is an untrusted delivery mechanism. Never trust HTTP 200 or server-supplied
            public keys as proof of validity.
          </p>
          <div className="rounded-lg border border-white/10 bg-[#292929]/50 overflow-x-auto">
            <table className="w-full text-left phi-text-sm border-collapse">
              <thead>
                <tr className="border-b border-white/10 text-[#F4F0E9]/50 uppercase tracking-wider phi-text-micro">
                  <th className="py-[0.786rem] px-[1rem]">Endpoint</th>
                  <th className="py-[0.786rem] px-[1rem]">Description</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-white/5 font-mono">
                {[
                  ['GET /health', 'API process responsiveness (does not prove fresh signing)'],
                  ['GET /v1/feeds', 'List configured feeds (BTC/USD, ETH/USD)'],
                  ['GET /v1/feeds/{id}', 'Feed snapshot (operator nodes only)'],
                  ['GET /v1/attestations/{id}/latest', 'Latest stored signed attestation'],
                  ['GET /v1/attestations/{id}/{round}', 'Specific historical round for debugging'],
                  ['GET /v1/operator-set', 'Public operator-set metadata; pin trusted keys independently'],
                  ['GET /v1/status', 'Operator node and quorum status'],
                ].map(([ep, desc]) => (
                  <tr key={ep}>
                    <td className="py-[0.786rem] px-[1rem] text-[#D6A66A] whitespace-nowrap">{ep}</td>
                    <td className="py-[0.786rem] px-[1rem] text-[#F4F0E9]/70 font-inter">{desc}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}


      {tab === 'usecases' && (
        <div className="grid grid-cols-1 md:grid-cols-2 gap-[1rem]">
          {[
            ['Custom Aztec contract', 'Import vdi_verifier from Git and build your own consumer. Keep VDI signature/payload verification reusable while writing application policy yourself.'],
            ['Private lending & collateral', 'Use a verified price inside private execution to enforce collateral ratios, credit limits or borrowing conditions without publishing the price in contract state.'],
            ['Private trading rules', 'Implement limit orders, stop-loss, take-profit and settlement conditions based on a signed market observation.'],
            ['Vaults & portfolio logic', 'Check price thresholds or rebalance conditions in a private vault strategy.'],
            ['App-side preflight', 'Use checkAttestation() to decode and sanity-check payload/API consistency and freshness before PXE simulation. This is not signature verification.'],
            ['Independent certificate monitoring', 'Use a Go verifier or Explorer backend to cryptographically verify certificates against an independently pinned operator set before indexing them.'],
            ['External data feeds', 'Add a provider adapter and feed policy to Oracle, then consume the normalized attestation from a custom Aztec contract.'],
            ['Payments & FX conditions', 'Apply a signed exchange rate or asset price to private payment calculations; implement limits and settlement policy in your own contract.'],
          ].map(([title, desc]) => (
            <article key={title} className="rounded-xl border border-white/10 bg-[#292929]/55 p-[1rem] space-y-[0.382rem]">
              <h3 className="font-sora phi-text-h3 text-[#D6A66A]">{title}</h3>
              <p className="phi-text-sm text-[#F4F0E9]/70">{desc}</p>
            </article>
          ))}
          <div className="md:col-span-2 rounded-lg border border-[#D6A66A]/25 bg-[#D6A66A]/8 p-[1rem] phi-text-sm text-[#F4F0E9]/65">
            These are integration patterns, not prebuilt financial products. The repository includes the verifier, Oracle, SDK and reference Consumer; each use case still needs its own business logic, risk controls and security review. Open Docs → API Reference for separate TypeScript and Noir references.
          </div>
        </div>
      )}

      {tab === 'decoder' && (
        <div className="space-y-[1.618rem]">
          <div className="rounded-lg border border-[#D6A66A]/30 bg-[#D6A66A]/10 px-[1rem] py-[0.618rem] phi-text-sm text-[#D6A66A]">
            Non-cryptographic preflight: validates payload structure and decodes fields only. It does not check Poseidon2 digest or Schnorr signatures. Canonical source of truth is{' '}
            <span className="font-mono">spec/vectors.json</span>.
          </div>

          <div className="space-y-[0.618rem]">
            <div className="flex flex-wrap items-center justify-between gap-[0.618rem]">
              <label className="phi-text-sm font-medium text-[#F4F0E9]/75">
                Payload Hex (must be exactly 107 bytes / 214 hex chars)
              </label>
              <div className="flex gap-[1rem] phi-text-sm">
                <button
                  type="button"
                  onClick={() => {
                    setHexInput(SAMPLE_ETH_USD_PAYLOAD_HEX);
                    setDecodeResult(decodeAttestationV1Payload(SAMPLE_ETH_USD_PAYLOAD_HEX));
                  }}
                  className="text-[#D6A66A] hover:underline"
                >
                  Load eth_usd_basic sample
                </button>
                <button
                  type="button"
                  onClick={() => {
                    const bad = '0x564449';
                    setHexInput(bad);
                    setDecodeResult(decodeAttestationV1Payload(bad));
                  }}
                  className="text-[#F4F0E9]/55 hover:text-[#F4F0E9]"
                >
                  Test invalid length
                </button>
              </div>
            </div>
            <textarea
              value={hexInput}
              onChange={(e) => setHexInput(e.target.value)}
              rows={3}
              className="w-full rounded-md border border-white/10 bg-[#1B1B1B] p-[0.786rem] font-mono phi-text-sm text-[#F4F0E9] focus:outline-none focus:border-[#D6A66A]/60"
            />
            <button
              type="button"
              onClick={() => setDecodeResult(decodeAttestationV1Payload(hexInput))}
              className="rounded-md bg-[#D6A66A] text-[#151515] px-[1rem] py-[0.618rem] phi-text-sm font-semibold hover:bg-[#D6A66A]/90 transition-colors"
            >
              Decode 107-Byte Payload
            </button>
            <div className="rounded-lg border border-white/10 bg-[#1B1B1B] p-[1rem] space-y-[0.618rem]">
              <div className="flex flex-wrap items-end gap-[0.786rem]">
                <label className="phi-text-sm text-[#F4F0E9]/65">Maximum observation age (seconds)
                  <input value={maxAgeSeconds} onChange={(e) => setMaxAgeSeconds(e.target.value)} inputMode="numeric"
                    className="mt-[0.382rem] block w-36 rounded border border-white/10 bg-[#292929] px-[0.618rem] py-[0.382rem] font-mono text-[#F4F0E9]" />
                </label>
                <button type="button" onClick={() => {
                  const decoded = decodeAttestationV1Payload(hexInput);
                  setDecodeResult(decoded);
                  if (!decoded.ok || !decoded.fields) {
                    setPreflightResult({ ok: false, checks: ['Payload structure/domain/field rules failed'], errors: decoded.errors });
                    return;
                  }
                  const now = Math.floor(Date.now() / 1000);
                  const age = now - decoded.fields.observedAt;
                  const maxAge = Number(maxAgeSeconds);
                  const checks = [
                    '107-byte length, domain, version and field rules passed',
                    decoded.fields.validUntil > now ? 'valid_until is in the future' : 'attestation is expired',
                    Number.isFinite(maxAge) && maxAge >= 0 && age <= maxAge ? `observation age ${age}s is within ${maxAge}s` : 'observation age exceeds max age or max-age input is invalid',
                  ];
                  const errors = checks.filter((item) => item.includes('expired') || item.includes('exceeds'));
                  setPreflightResult({ ok: errors.length === 0, checks, errors });
                }} className="rounded-md border border-[#D6A66A]/40 bg-[#D6A66A]/10 px-[1rem] py-[0.618rem] phi-text-sm font-semibold text-[#D6A66A] hover:bg-[#D6A66A]/15">
                  Run Preflight (No Signature Check)
                </button>
              </div>
              <p className="phi-text-micro text-[#F4F0E9]/45">This checks payload structure and local freshness only. It does not verify Poseidon2, Schnorr signatures, signer quorum, or trusted operator keys.</p>
              {preflightResult && <div className={`rounded-md p-[0.786rem] phi-text-sm ${preflightResult.ok ? 'border border-[#B7D7C0]/25 bg-[#B7D7C0]/10 text-[#B7D7C0]' : 'border border-red-500/25 bg-red-500/10 text-red-300'}`}>
                <div className="font-semibold mb-[0.382rem]">{preflightResult.ok ? 'Preflight passed -  NOT cryptographically verified' : 'Preflight failed'}</div>
                {preflightResult.checks.map((check) => <div key={check}>• {check}</div>)}
                {preflightResult.errors?.map((error) => <div key={error}>• {error}</div>)}
              </div>}
            </div>
          </div>

          {decodeResult && (
            <div className="rounded-lg border border-white/10 bg-[#292929]/50 p-[1rem] space-y-[1rem]">
              {decodeResult.ok && (
                <div className="flex items-center gap-[0.786rem] rounded-md border border-[#B7D7C0]/25 bg-[#B7D7C0]/10 px-[0.786rem] py-[0.618rem]">
                  <img
                    src="./images/mascot_thumbsup.jpeg"
                    alt="VDI Mascot Thumbs Up"
                    className="w-9 h-9 rounded-md object-cover border border-[#B7D7C0]/30 shrink-0"
                  />
                  <div className="phi-text-sm">
                    <div className="font-medium text-[#B7D7C0]">107 bytes valid</div>
                    <div className="text-[#F4F0E9]/60 font-mono phi-text-micro">
                      Canonical Attestation v1 layout &amp; encoder rules passed
                    </div>
                  </div>
                </div>
              )}

              {decodeResult.errors.length > 0 && (
                <div className="rounded border border-red-500/30 bg-red-500/10 p-[0.786rem] phi-text-sm text-red-400 space-y-[0.236rem]">
                  {decodeResult.errors.map((err) => (
                    <div key={err}>• {err}</div>
                  ))}
                </div>
              )}

              {decodeResult.fields && (
                <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-[0.786rem] phi-text-sm font-mono">
                  {Object.entries({
                    'Domain (0..15)': `${decodeResult.fields.domainAscii} (${decodeResult.fields.domainHex.slice(0, 12)}…)`,
                    'Version (16)': decodeResult.fields.version,
                    'feed_id (17..48)': truncateMiddle(decodeResult.fields.feedId, 12, 8),
                    'value u128 (49..64)': decodeResult.fields.valueRaw,
                    'decimals u8 (65)': decodeResult.fields.decimals,
                    'observed_at (66..73)': decodeResult.fields.observedAt,
                    'issued_at (74..81)': decodeResult.fields.issuedAt,
                    'valid_until (82..89)': decodeResult.fields.validUntil,
                    'round_id (90..97)': decodeResult.fields.roundId,
                    'source_count (98)': decodeResult.fields.sourceCount,
                    'spread_bps (99..102)': decodeResult.fields.spreadBps,
                    'operator_set_id (103..106)': decodeResult.fields.operatorSetId,
                  }).map(([k, v]) => (
                    <div key={k} className="rounded border border-white/5 bg-[#1B1B1B] p-[0.618rem]">
                      <span className="text-[#F4F0E9]/45 block mb-[0.236rem]">{k}</span>
                      <span className="text-[#F4F0E9]/90 break-all">{String(v)}</span>
                    </div>
                  ))}
                </div>
              )}
            </div>
          )}
        </div>
      )}

      {tab === 'verifier' && (
        <div className="space-y-[1.618rem]">
          <div className="rounded-lg border border-white/10 bg-[#292929]/60 p-[1rem] phi-text-sm text-[#F4F0E9]/75 space-y-[0.382rem]">
            <p className="font-medium text-[#D6A66A]">
              Non-cryptographic UI preview -  canonical verification runs inside Noir.
            </p>
            <p className="font-mono phi-text-micro text-[#F4F0E9]/65">
              R = s·G + e·P &nbsp;|&nbsp; e = Poseidon2([DST, R.x, P.x, P.y, message], 5)
            </p>
            <p className="font-mono phi-text-micro text-[#F4F0E9]/50 break-all">
              DST = {POSEIDON2_DST}
            </p>
          </div>

          <div className="space-y-[0.618rem]">
            <label className="phi-text-sm text-[#F4F0E9]/70">Signature Scalar (s) Hex</label>
            <input
              type="text"
              value={sigInput}
              onChange={(e) => setSigInput(e.target.value)}
              className="w-full rounded-md border border-white/10 bg-[#1B1B1B] px-[0.786rem] py-[0.618rem] font-mono phi-text-sm text-[#F4F0E9]"
            />
            <button
              type="button"
              onClick={() =>
                setVerifyMsg(
                  sigInput && !sigInput.startsWith('0x0000') && sigInput.length >= 64
                    ? { ok: true, text: 'Format check passed (not cryptographic verification). Use vdi_verifier in Noir or the Go verifier to validate signatures against trusted keys.' }
                    : { ok: false, text: 'Rejected: scalar must be non-zero 32-byte hex.' }
                )
              }
              className="rounded-md bg-[#D6A66A] text-[#151515] px-[1rem] py-[0.618rem] phi-text-sm font-semibold hover:bg-[#D6A66A]/90"
            >
              Demo: Check Signature Scalar Format
            </button>
          </div>

          {verifyMsg && (
            <div
              className={`rounded-lg border p-[1rem] phi-text-sm flex items-center gap-[0.786rem] ${
                verifyMsg.ok
                  ? 'border-[#B7D7C0]/30 bg-[#B7D7C0]/10 text-[#B7D7C0]'
                  : 'border-red-500/30 bg-red-500/10 text-red-400'
              }`}
            >
              {verifyMsg.ok && (
                <img
                  src="./images/mascot_thumbsup.jpeg"
                  alt="VDI Mascot Thumbs Up"
                  className="w-9 h-9 rounded-md object-cover border border-[#B7D7C0]/30 shrink-0"
                />
              )}
              <span>{verifyMsg.text}</span>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
