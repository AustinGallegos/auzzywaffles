import { render, screen, fireEvent, act } from '@testing-library/react';
import { useEffect } from 'react';
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { MemoryRouter, useLocation } from 'react-router-dom';

import api, { resetApiMock, mockGetOnce, mockPostOnce, mockPostErrorOnce } from '../test/apiMock.js';
import GetCreditsButton from './GetCreditsButton';
import BalanceDisplay from './BalanceDisplay';
import { renderWithProviders } from '../test/renderWithProviders.jsx';

function LocationTracker({ onChange }) {
  const location = useLocation();
  useEffect(() => {
    onChange?.(location);
  }, [location, onChange]);
  return null;
}

beforeEach(() => {
  localStorage.clear();
  vi.useFakeTimers();
  vi.setSystemTime(new Date('2024-01-01T00:00:00Z'));
});

afterEach(() => {
  vi.clearAllTimers();
  vi.useRealTimers();
  vi.clearAllMocks();
  resetApiMock();
  localStorage.clear();
});

async function findButton(name, { enabled = true } = {}) {
  for (let i = 0; i < 120; i++) {
    const button = screen.queryByRole('button', { name });
    if (button && (!enabled || !button.disabled)) return button;
    await vi.advanceTimersByTimeAsync(50);
  }
  throw new Error(`Button ${name} not found`);
}

describe('GetCreditsButton', () => {
  it('does not render when logged out', () => {
    renderWithProviders(<GetCreditsButton />);
    expect(screen.queryByRole('button', { name: /get free credits/i })).toBeNull();
    expect(screen.queryByRole('button', { name: /buy credits/i })).toBeNull();
  });

  it('claims first stream reward and updates to cooldown state', async () => {
    mockGetOnce({ data: { isLive: true, canClaim: true, nextAmount: 1000 } });
    mockPostOnce({
      data: {
        balance: 1100,
        awarded: 1000,
        isLive: true,
        canClaim: false,
        nextAmount: 250,
        next: '2024-01-01T00:15:00Z',
      },
    });

    renderWithProviders(
      <>
        <GetCreditsButton />
        <BalanceDisplay />
      </>,
      { initialEntries: ['/profile'], authState: { loggedIn: true, balance: 100 } },
    );

    const button = await findButton(/get free credits \(1,000\)/i);

    await act(async () => {
      fireEvent.click(button);
    });
    expect(button).toHaveTextContent('Depositing credits…');

    await act(async () => {
      await vi.advanceTimersByTimeAsync(3000);
    });

    expect(api.post).toHaveBeenCalledWith('/reward');
    expect(button).toBeDisabled();
    expect(button.textContent).toMatch(/Next reward in \d{2}:\d{2}/);
    expect(screen.getByText('🧇1,100')).toBeInTheDocument();
  });

  it('re-enables automatically when cooldown expires', async () => {
    mockGetOnce({
      data: {
        isLive: true,
        canClaim: false,
        nextAmount: 250,
        next: '2024-01-01T00:00:05Z',
      },
    });
    mockGetOnce({ data: { isLive: true, canClaim: true, nextAmount: 250 } });

    renderWithProviders(<GetCreditsButton />, {
      initialEntries: ['/profile'],
      authState: { loggedIn: true, balance: 100 },
    });

    const cooldownButton = await findButton(/next reward in/i, { enabled: false });
    expect(cooldownButton).toBeDisabled();

    await act(async () => {
      await vi.advanceTimersByTimeAsync(5000);
    });

    const enabledButton = await findButton(/get free credits \(250\)/i);
    expect(enabledButton).not.toBeDisabled();
  });

  it('navigates to /credits when Buy Credits is clicked', async () => {
    mockGetOnce({ data: { isLive: true, canClaim: true, nextAmount: 1000 } });
    const locationSpy = vi.fn();

    renderWithProviders(
      <>
        <LocationTracker onChange={locationSpy} />
        <GetCreditsButton />
      </>,
      { initialEntries: ['/profile'], authState: { loggedIn: true, balance: 100 } },
    );

    await findButton(/get free credits \(1,000\)/i);
    await act(async () => {
      fireEvent.click(screen.getByRole('button', { name: /Purchase/i }));
    });

    expect(locationSpy).toHaveBeenLastCalledWith(
      expect.objectContaining({
        pathname: '/credits',
        state: expect.objectContaining({ from: '/profile' }),
      })
    );
  });

  it('does not update balance on api error', async () => {
    mockGetOnce({ data: { isLive: true, canClaim: true, nextAmount: 1000 } });
    mockPostErrorOnce(new Error('Network error'));
    mockGetOnce({ data: { isLive: true, canClaim: true, nextAmount: 1000 } });
    const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

    renderWithProviders(
      <>
        <GetCreditsButton />
        <BalanceDisplay />
      </>,
      { initialEntries: ['/profile'], authState: { loggedIn: true, balance: 100 } },
    );

    const button = await findButton(/get free credits \(1,000\)/i);
    await act(async () => {
      fireEvent.click(button);
      await vi.advanceTimersByTimeAsync(3000);
    });

    expect(api.post).toHaveBeenCalledWith('/reward');
    expect(screen.getByText('🧇100')).toBeInTheDocument();
    expect(consoleErrorSpy).toHaveBeenCalled();
    consoleErrorSpy.mockRestore();
  });

  it('disables free credits when stream is offline', async () => {
    mockGetOnce({ data: { isLive: false, canClaim: false, nextAmount: 250 } });

    renderWithProviders(<GetCreditsButton />, {
      initialEntries: ['/profile'],
      authState: { loggedIn: true, balance: 100 },
    });

    const button = await findButton(/available only while stream is live/i, { enabled: false });
    expect(button).toBeDisabled();
    expect(api.post).not.toHaveBeenCalled();
  });
});
