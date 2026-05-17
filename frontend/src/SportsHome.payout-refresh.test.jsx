import { act, waitFor } from "@testing-library/react";
import { describe, it, expect, beforeEach, afterEach, vi } from "vitest";

import {
  resetApiMock,
  mockGetImplementation,
  default as api,
} from "./test/apiMock.js";
import SportsHome from "./SportsHome";
import { API_BASE_URL } from "./config";
import { getEventSourceInstances, installMockEventSource, resetMockEventSource } from "./test/eventSource.js";
import { renderWithProviders } from "./test/renderWithProviders.jsx";

const useMyBetsMock = vi.hoisted(() => vi.fn(() => []));

vi.mock("./hooks/useMyBets.js", () => ({
  default: useMyBetsMock,
}));

const renderHome = ({ loggedIn = true } = {}) =>
  renderWithProviders(<SportsHome />, {
    authState: loggedIn ? { loggedIn: true, balance: 200 } : null,
  });

describe("SportsHome payout-triggered session refresh", () => {
  const getFeaturedSource = () =>
    getEventSourceInstances().find((instance) => instance.url === `${API_BASE_URL}/featured-event`);

  beforeEach(() => {
    useMyBetsMock.mockClear();

    mockGetImplementation((url) => {
      if (url === "/top-balances") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/top-wins") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/stream-standings") {
        return Promise.resolve({
          data: {
            mode: "current",
            title: "Current Standings",
            subtitle: "For Active Stream",
            leaders: [],
          },
        });
      }
      if (url === "/session") {
        return Promise.resolve({ data: { balance: 999 } });
      }
      return Promise.resolve({ data: {} });
    });

    installMockEventSource();
  });

  afterEach(() => {
    resetApiMock();
    resetMockEventSource();
  });

  it("refreshes /session once when winner transitions from TBD to resolved", async () => {
    renderHome({ loggedIn: true });

    act(() => {
      getFeaturedSource().onmessage({
        data: JSON.stringify({
          eventType: "previous",
          event: {
            id: 8,
            sport: "nfl",
            event: "Alpha vs Beta",
            description: "Final",
            endTime: Date.now() - 1_000,
            sideA: "Alpha",
            sideB: "Beta",
            winner: "TBD",
            pools: [
              { side: "Alpha", amount: 100 },
              { side: "Beta", amount: 100 },
            ],
          },
        }),
      });
    });

    act(() => {
      getFeaturedSource().onmessage({
        data: JSON.stringify({
          eventType: "previous",
          event: {
            id: 8,
            sport: "nfl",
            event: "Alpha vs Beta",
            description: "Final",
            endTime: Date.now() - 1_000,
            sideA: "Alpha",
            sideB: "Beta",
            winner: "Alpha",
            pools: [
              { side: "Alpha", amount: 100 },
              { side: "Beta", amount: 100 },
            ],
          },
        }),
      });
    });

    await waitFor(() => {
      const sessionCalls = api.get.mock.calls.filter(([url]) => url === "/session");
      // one call from payout transition refresh
      expect(sessionCalls.length).toBe(1);
    });

    // assert the payout transition triggered a single /session refresh
    const sessionCalls = api.get.mock.calls.filter(([url]) => url === "/session");
    expect(sessionCalls.length).toBe(1);

    // repeated same winner frame should not retrigger refresh
    act(() => {
      getFeaturedSource().onmessage({
        data: JSON.stringify({
          eventType: "previous",
          event: {
            id: 8,
            sport: "nfl",
            event: "Alpha vs Beta",
            description: "Final",
            endTime: Date.now() - 1_000,
            sideA: "Alpha",
            sideB: "Beta",
            winner: "Alpha",
            pools: [
              { side: "Alpha", amount: 100 },
              { side: "Beta", amount: 100 },
            ],
          },
        }),
      });
    });

    const sessionCallsAfterDuplicate = api.get.mock.calls.filter(([url]) => url === "/session");
    expect(sessionCallsAfterDuplicate.length).toBe(1);
  });

  it("does not refresh /session on payout transition while logged out", async () => {
    renderHome({ loggedIn: false });

    act(() => {
      getFeaturedSource().onmessage({
        data: JSON.stringify({
          eventType: "previous",
          event: {
            id: 9,
            sport: "nfl",
            event: "Gamma vs Delta",
            description: "Final",
            endTime: Date.now() - 1_000,
            sideA: "Gamma",
            sideB: "Delta",
            winner: "TBD",
            pools: [
              { side: "Gamma", amount: 100 },
              { side: "Delta", amount: 100 },
            ],
          },
        }),
      });
    });

    act(() => {
      getFeaturedSource().onmessage({
        data: JSON.stringify({
          eventType: "previous",
          event: {
            id: 9,
            sport: "nfl",
            event: "Gamma vs Delta",
            description: "Final",
            endTime: Date.now() - 1_000,
            sideA: "Gamma",
            sideB: "Delta",
            winner: "Gamma",
            pools: [
              { side: "Gamma", amount: 100 },
              { side: "Delta", amount: 100 },
            ],
          },
        }),
      });
    });

    const sessionCalls = api.get.mock.calls.filter(([url]) => url === "/session");
    expect(sessionCalls.length).toBe(0);
  });

  it("does not refresh /session when initial frame is already resolved", async () => {
    renderHome({ loggedIn: true });

    act(() => {
      getFeaturedSource().onmessage({
        data: JSON.stringify({
          eventType: "previous",
          event: {
            id: 10,
            sport: "nfl",
            event: "Epsilon vs Zeta",
            description: "Final",
            endTime: Date.now() - 1_000,
            sideA: "Epsilon",
            sideB: "Zeta",
            winner: "Epsilon",
            pools: [
              { side: "Epsilon", amount: 100 },
              { side: "Zeta", amount: 100 },
            ],
          },
        }),
      });
    });

    const sessionCalls = api.get.mock.calls.filter(([url]) => url === "/session");
    expect(sessionCalls.length).toBe(0);
  });
});
