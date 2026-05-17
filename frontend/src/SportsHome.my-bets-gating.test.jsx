import { act } from "@testing-library/react";
import { describe, it, expect, beforeEach, afterEach, vi } from "vitest";

import {
  resetApiMock,
  mockGetImplementation,
} from "./test/apiMock.js";
import SportsHome from "./SportsHome";
import { API_BASE_URL } from "./config";
import { getEventSourceInstances, installMockEventSource, resetMockEventSource } from "./test/eventSource.js";
import { renderWithProviders } from "./test/renderWithProviders.jsx";

const useMyBetsMock = vi.hoisted(() => vi.fn(() => []));

vi.mock("./hooks/useMyBets.js", () => ({
  default: useMyBetsMock,
}));

const renderHome = () =>
  renderWithProviders(<SportsHome />, {
    authState: { loggedIn: true, balance: 200 },
  });

describe("SportsHome mybets gating", () => {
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
        return Promise.resolve({ data: { balance: 200 } });
      }
      return Promise.resolve({ data: {} });
    });

    installMockEventSource();
  });

  afterEach(() => {
    resetApiMock();
    resetMockEventSource();
  });

  it("passes previous event to useMyBets in snapshot mode", () => {
    renderHome();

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

    const latestCall = useMyBetsMock.mock.calls.at(-1);
    expect(latestCall[1]).toMatchObject({ id: 8, sport: "nfl" });
    expect(latestCall[2]).toBe("nfl");
    expect(latestCall[4]).toBe("previous");
  });

  it("passes active event to useMyBets when featured event is active", () => {
    renderHome();

    act(() => {
      getFeaturedSource().onmessage({
        data: JSON.stringify({
          eventType: "active",
          event: {
            id: 7,
            sport: "nfl",
            event: "Alpha vs Beta",
            description: "Live now",
            endTime: Date.now() + 60_000,
            sideA: "Alpha",
            sideB: "Beta",
            pools: [
              { side: "Alpha", amount: 100 },
              { side: "Beta", amount: 200 },
            ],
          },
        }),
      });
    });

    const latestCall = useMyBetsMock.mock.calls.at(-1);
    expect(latestCall[1]).toMatchObject({ id: 7, sport: "nfl" });
    expect(latestCall[2]).toBe("nfl");
    expect(latestCall[4]).toBe("active");
  });
});
