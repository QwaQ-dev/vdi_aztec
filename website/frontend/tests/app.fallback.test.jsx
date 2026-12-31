import { OverviewPage } from '../src/pages/OverviewPage.jsx';
import React from 'react';
import { describe, it, expect, afterEach } from 'vitest';
import { render, screen, waitFor, fireEvent, cleanup } from '@testing-library/react';
import App from '../src/App.jsx';

afterEach(cleanup);

// Run with VITE_API_URL pointing at a dead port: the app must say so and keep working on its demo data.
describe('Explorer with the backend unreachable', () => {
  it('never pretends to be live', async () => {
    render(<App />);
    await waitFor(() => expect(screen.getAllByText(/DEMO DATA · API UNREACHABLE/).length).toBeGreaterThan(0), { timeout: 15000 });
    expect(screen.queryByText(/^LIVE ·/)).toBeNull();
    expect(screen.getByText('Unknown / Demo')).toBeTruthy();
    fireEvent.click(screen.getAllByRole('button', { name: 'Feeds' })[0]);
    expect(screen.queryByText('Demo Value')).toBeNull(); // list page, no detail yet
    expect(screen.getByText('BTC/USD')).toBeTruthy(); // fallback feeds still render
  });
});

describe('V2 documentation', () => {
  afterEach(() => window.history.replaceState(null, '', '/'));

  it('opens a shared guide offline and renders copyable code', async () => {
    window.history.replaceState(null, '', '/#/docs/guides/offline');
    render(<App />);
    expect(await screen.findByRole('heading', { name: 'Try V2 offline' })).toBeTruthy();
    expect(document.querySelector('article pre code').textContent).toContain('npm run build');
    expect(screen.getAllByTitle('Copy to clipboard').length).toBeGreaterThan(0);
    const link = screen.getByRole('link', { name: 'a local BTC/USD read' });
    expect(link.getAttribute('href')).toBe('#/docs/guides/integration');
    fireEvent.click(link);
    expect(await screen.findByRole('heading', { name: 'Node.js to Aztec' })).toBeTruthy();
    fireEvent.change(screen.getByLabelText('Search documentation'), { target: { value: 'drand' } });
    expect(screen.getByRole('link', { name: 'Feed schemas' })).toBeTruthy();
  });
});

it('previews two feeds but counts the complete registry', () => {
  const feeds = ['BTC/USD', 'ETH/USD', 'ZEC/USD'].map(name => ({ id: name, name }));
  render(<OverviewPage lastRefreshed="" data={{ live: true, overview: {}, operators: [], feeds }} />);
  expect(screen.getAllByRole('heading', { name: /\/USD$/ })).toHaveLength(2);
  expect(screen.getByText(/3 configured feeds/)).toBeTruthy();
  expect(screen.getByRole('button', { name: 'View all feeds' })).toBeTruthy();
});
