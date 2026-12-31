import React from 'react';
import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, screen, waitFor, fireEvent, within, cleanup } from '@testing-library/react';
import App from '../src/App.jsx';

afterEach(() => { vi.restoreAllMocks(); cleanup(); });

const wait = (fn) => waitFor(fn, { timeout: 20000, interval: 200 });
const nav = (label) => fireEvent.click(screen.getAllByRole('button', { name: label })[0]);

describe('Explorer against a live 3-of-5 network', () => {
  it('shows live data on every page, filters recent certificates and refreshes for real', async () => {
    const calls = [];
    const realFetch = globalThis.fetch;
    vi.spyOn(globalThis, "fetch").mockImplementation((u, o) => { calls.push(String(u)); return realFetch(u, o); });

    render(<App />);

    await wait(() => expect(screen.getByText("LIVE · MEASURED")).toBeTruthy());
    expect(screen.queryByText(/DEMO DATA/)).toBeNull();
    expect(screen.getByText('5 / 5')).toBeTruthy();
    nav('Operators');
    expect(screen.getAllByText(/^op-\d$/)).toHaveLength(5);
    fireEvent.click(screen.getByText('op-3'));
    await wait(() => expect(calls.some(url => url.endsWith('/api/v2/operators/op-3'))).toBe(true));
    nav('Feeds');
    fireEvent.click(await screen.findByText('BTC/USD'));
    expect(await screen.findByText('V2 attestation digest')).toBeTruthy();
    nav('Attestations');
    const rows = await screen.findAllByRole('row');
    expect(rows.length).toBeGreaterThan(1);
    fireEvent.click(rows[1]);
    expect(await screen.findByText('Typed Attestation V2 Data')).toBeTruthy();
    expect(screen.getByText('Certificate (base64)')).toBeTruthy();
    fireEvent.click(screen.getByText('Back to Attestations'));
    const box = await screen.findByPlaceholderText(/Search round ID/);
    fireEvent.change(box, { target: { value: 'eth' } });
    await wait(() => {
      const table = within(screen.getByRole('table'));
      expect(table.queryByText('BTC/USD')).toBeNull();
      expect(table.getAllByText('ETH/USD').length).toBeGreaterThan(0);
    });
    // the header button really polls: overview?refresh=1
    calls.length = 0;
    fireEvent.click(screen.getByTitle('Refresh from the Explorer API'));
    await wait(() => expect(calls.some((c) => c.includes('/api/v2/overview?refresh=1'))).toBe(true));


  });
});
