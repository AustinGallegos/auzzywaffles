import { renderHook, act } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

import { resetApiMock, mockGetImplementation, mockGetError } from '../test/apiMock.js';
import { getLastEventSource, installMockEventSource, resetMockEventSource } from '../test/eventSource.js';
import useMyBets from './useMyBets';
import { API_BASE_URL } from '../config';

beforeEach(() => {
  installMockEventSource();
});

afterEach(() => {
  vi.clearAllMocks();
  resetApiMock();
  resetMockEventSource();
});

describe('useMyBets', () => {
  const event = { id: 1 };
  const sport = 'nfl';
  const activeType = 'active';
  const previousType = 'previous';

  it('streams bets, updates balance, and cleans up', async () => {
    const dispatch = vi.fn();
    mockGetImplementation((url) => {
      if (url === '/session') {
        return Promise.resolve({ data: { balance: 100 } });
      }
      return Promise.reject(new Error('unexpected url'));
    });

    const { result, rerender, unmount } = renderHook(
      ({ loggedIn }) => useMyBets(loggedIn, event, sport, dispatch, activeType),
      { initialProps: { loggedIn: true } }
    );

    expect(globalThis.EventSource).toHaveBeenCalledWith(
      `${API_BASE_URL}/mybets?eventID=1&sport=nfl`,
      { withCredentials: true }
    );

    const source = getLastEventSource();

    await act(async () => {
      source.onmessage({ data: JSON.stringify({ bets: [{ id: 1 }] }) });
      await Promise.resolve();
    });

    expect(result.current).toEqual([{ id: 1 }]);
    expect(dispatch).toHaveBeenCalledWith({ type: 'UPDATE_BALANCE', balance: 100 });

    await act(async () => {
      rerender({ loggedIn: false });
    });

    expect(result.current).toEqual([]);
    expect(source.close).toHaveBeenCalled();

    unmount();
  });

  it('handles empty bet payloads', async () => {
    const dispatch = vi.fn();
    mockGetImplementation((url) => {
      if (url === '/session') {
        return Promise.resolve({ data: { balance: 50 } });
      }
      return Promise.reject(new Error('unexpected url'));
    });

    const { result } = renderHook(() => useMyBets(true, event, sport, dispatch, activeType));
    const source = getLastEventSource();

    await act(async () => {
      source.onmessage({ data: JSON.stringify({}) });
      await Promise.resolve();
    });

    expect(result.current).toEqual([]);
    expect(dispatch).toHaveBeenCalledWith({ type: 'UPDATE_BALANCE', balance: 50 });
  });

  it('logs errors from the api and the source', async () => {
    const dispatch = vi.fn();
    const err = new Error('fail');
    mockGetError(err);
    const spy = vi.spyOn(console, 'error').mockImplementation(() => {});

    renderHook(() => useMyBets(true, event, sport, dispatch, activeType));
    const source = getLastEventSource();

    await act(async () => {
      source.onmessage({ data: JSON.stringify({ bets: [] }) });
      await Promise.resolve();
    });

    expect(spy).toHaveBeenCalledWith(err);
    expect(dispatch).not.toHaveBeenCalled();

    act(() => {
      source.onerror(new Error('sse fail'));
    });

    expect(spy).toHaveBeenCalled();
    expect(source.close).not.toHaveBeenCalled();

    spy.mockRestore();
  });

  it('does nothing when not logged in', () => {
    renderHook(() => useMyBets(false, event, sport, vi.fn(), activeType));
    expect(globalThis.EventSource).not.toHaveBeenCalled();
  });

  it('does nothing when event is not provided', () => {
    renderHook(() => useMyBets(true, null, sport, vi.fn(), activeType));
    expect(globalThis.EventSource).not.toHaveBeenCalled();
  });

  it('loads previous event snapshot once and closes without session refresh', async () => {
    const dispatch = vi.fn();
    const getSpy = vi.fn();
    mockGetImplementation(getSpy);

    const { result } = renderHook(() =>
      useMyBets(true, event, sport, dispatch, previousType)
    );
    const source = getLastEventSource();

    await act(async () => {
      source.onmessage({ data: JSON.stringify({ bets: [{ id: 11, side: 'A' }] }) });
      await Promise.resolve();
    });

    expect(result.current).toEqual([{ id: 11, side: 'A' }]);
    expect(source.close).toHaveBeenCalledTimes(1);
    expect(getSpy).not.toHaveBeenCalledWith('/session');
    expect(dispatch).not.toHaveBeenCalled();
  });
});
