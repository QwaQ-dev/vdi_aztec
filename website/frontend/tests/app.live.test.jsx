import React from 'react';
import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, screen, waitFor, fireEvent, within, cleanup } from '@testing-library/react';
import App from '../src/App.jsx';

afterEach(cleanup);

const wait = (fn) => waitFor(fn, { timeout: 20000, interval: 200 });
const nav = (label) => fireEvent.click(screen.getAllByRole('button', { name: label })[0]);

describe('Explorer against a live 3-of-5 network', () => {
  it('shows live data on every page, searches on the server and refreshes for real', async () => {
    const calls = [];
    const realFetch = globalThis.fetch;
    globalThis.fetch = (u, o) => { calls.push(String(u)); return realFetch(u, o); };

    render(<App />);

    // header + banner switch from demo to live only once real data has arrived
    await wait(() => expect(screen.getAllByText(/^LIVE ·/).length).toBeGreaterThanOrEqual(2)); // banner + overview badge
    await wait(() => expect(screen.getAllByText('Healthy').length).toBeGreaterThan(0));
    expect(screen.queryByText(/DEMO DATA/)).toBeNull();
    expect(screen.getByText('5 / 5')).toBeTruthy();
    expect(screen.getByText('3-of-5')).toBeTruthy();

    // Operators
    nav('Operators');
    await wait(() => expect(screen.getAllByText(/^op-\d$/).length).toBe(5));
    expect(screen.getAllByText('Reachable').length).toBeGreaterThanOrEqual(5);
    expect(screen.getByText(/independent operators observe prices on their own/)).toBeTruthy();
    fireEvent.click(screen.getAllByText('op-3')[0]);
    await wait(() => expect(screen.getByText('Telemetry History')).toBeTruthy());
    await wait(() => expect(screen.getByText('Time (UTC)')).toBeTruthy()); // real heartbeats, not the placeholder
    expect(screen.queryByText(/No historical uptime or signing metrics are fabricated/)).toBeNull();

    // Feeds: formatted live values, three feeds
    nav('Feeds');
    await wait(() => expect(screen.getByText('BTC/USD')).toBeTruthy());
    expect(screen.getByText('ETH/USD')).toBeTruthy();
    expect(screen.getByText('SOL/USD')).toBeTruthy();
    expect(screen.getAllByText(/^\d{1,3}(,\d{3})*\.\d{8}$/).length).toBe(3);
    fireEvent.click(screen.getByText('ETH/USD'));
    await wait(() => expect(screen.getByText('Latest Value')).toBeTruthy());
    expect(screen.getByText(/Verified against the operator set: 3 of 3 operators signed round/)).toBeTruthy();
    expect(screen.queryByText('Demo Value')).toBeNull();

    // Attestations: list, detail with quorum signatures (round ids repeat across feeds)
    nav('Attestations');
    await wait(() => expect(screen.getAllByText('BTC/USD').length).toBeGreaterThan(1));
    const rows = screen.getAllByRole('row');
    expect(rows.length).toBeGreaterThan(3);
    fireEvent.click(rows[1]);
    await wait(() => expect(screen.getByText(/Quorum Signatures -  3 of 3 required/)).toBeTruthy());
    expect(screen.getAllByText(/^s: 0x[0-9a-f]{64}/).length).toBe(3);
    expect(screen.getByText(/operator_set_id = 100/)).toBeTruthy();
    fireEvent.click(screen.getByText('Back to Attestations'));

    // search goes to the server (debounced), not a local filter over a first page
    const box = await screen.findByPlaceholderText(/Search round ID/);
    calls.length = 0;
    fireEvent.change(box, { target: { value: 'eth' } });
    await wait(() => expect(calls.some((c) => c.includes('/api/v1/attestations?') && c.includes('q=eth'))).toBe(true));
    await wait(() => {
      const body = within(screen.getAllByRole('table')[0]);
      expect(body.queryByText('BTC/USD')).toBeNull();
      expect(body.getAllByText('ETH/USD').length).toBeGreaterThan(0);
    });

    // the header button really polls: overview?refresh=1
    calls.length = 0;
    fireEvent.click(screen.getByTitle('Refresh from the Explorer API'));
    await wait(() => expect(calls.some((c) => c.includes('/api/v1/overview?refresh=1'))).toBe(true));

    globalThis.fetch = realFetch;
  });
});
