import React from 'react';
import { describe, it, expect, afterEach } from 'vitest';
import { render, screen, waitFor, fireEvent, cleanup } from '@testing-library/react';
import App from '../src/App.js';

afterEach(cleanup);

// Run with VITE_API_URL pointing at a dead port: the app must say so and keep working on its demo data.
describe('Explorer with the backend unreachable', () => {
  it('never pretends to be live', async () => {
    render(<App />);
    await waitFor(() => expect(screen.getAllByText(/DEMO DATA · Explorer API unreachable/).length).toBeGreaterThan(0), { timeout: 15000 });
    expect(screen.queryByText(/^LIVE ·/)).toBeNull();
    expect(screen.getByText('Unknown / Demo')).toBeTruthy();
    fireEvent.click(screen.getAllByRole('button', { name: 'Feeds' })[0]);
    expect(await screen.findByText('Demo Value', {}, { timeout: 5000 }).catch(() => null)).toBeNull(); // list page, no detail yet
    expect(screen.getByText('BTC/USD')).toBeTruthy(); // fallback feeds still render
  });
});
