import { screen, fireEvent, waitFor, act } from "@testing-library/react";
import { describe, it, beforeEach, afterEach, expect, vi } from "vitest";

import {
  resetApiMock,
  mockGetImplementation,
  mockPostOnce,
} from "./test/apiMock.js";
import api from "./test/apiMock.js";
import SportsHome from "./SportsHome";
import { API_BASE_URL } from "./config";
import {
  clearStreamReconnecting,
  setStreamReconnecting,
} from "./utils/liveStreams";
import { getEventSourceInstances, installMockEventSource, resetMockEventSource } from "./test/eventSource.js";
import { renderWithProviders } from "./test/renderWithProviders.jsx";

const betsState = vi.hoisted(() => ({ bets: [] }));

vi.mock("./hooks/useMyBets.js", () => ({
  default: () => betsState.bets,
}));

const renderHome = ({ loggedIn = false, balance = 200 } = {}) =>
  renderWithProviders(<SportsHome />, {
    authState: loggedIn ? { loggedIn: true, balance } : null,
  });

beforeEach(() => {
  betsState.bets = [];
  vi.useRealTimers();

  mockGetImplementation((url) => {
    if (url === "/top-balances") {
      return Promise.resolve({ data: { leaders: [] } });
    }
    if (url === "/top-wins") {
      return Promise.resolve({ data: { leaders: [] } });
    }
    if (url === "/session") {
      return Promise.resolve({ data: { balance: 175 } });
    }
    return Promise.resolve({ data: {} });
  });

  installMockEventSource();
});

afterEach(() => {
  vi.useRealTimers();
  resetApiMock();
  resetMockEventSource();
  document.body.style.overflow = "";
  clearStreamReconnecting("featured-event");
  clearStreamReconnecting("mybets");
  clearStreamReconnecting("notifications");
});

describe("SportsHome", () => {
  const getFeaturedSource = () =>
    getEventSourceInstances().find((instance) => instance.url === `${API_BASE_URL}/featured-event`);
  const enableSpotifyFakeTimers = () => {
    vi.useFakeTimers();
  };
  const waitForSpotifyDebounce = async () => {
    await act(async () => {
      vi.advanceTimersByTime(320);
      await Promise.resolve();
      await Promise.resolve();
    });
    vi.useRealTimers();
    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });
  };
  const clickSongOption = async (name) => {
    await waitFor(() =>
      expect(screen.getByRole("button", { name })).toBeInTheDocument(),
    );
    fireEvent.click(screen.getByRole("button", { name }));
  };
  const enableSongSearch = () => {
    act(() => {
      getFeaturedSource().onmessage({
        data: JSON.stringify({
          isLive: true,
          eventType: "active",
          songSearchEnabled: true,
          event: {
            id: 1,
            sport: "nfl",
            event: "Alpha vs Beta",
            description: "Live now",
            endTime: Date.now() + 60_000,
            sideA: "Alpha",
            sideB: "Beta",
            pools: [
              { side: "Alpha", amount: 100 },
              { side: "Beta", amount: 100 },
            ],
          },
        }),
      });
    });
  };

  it("subscribes to featured-event SSE endpoint and cleans up on unmount", () => {
    const { unmount } = renderHome();

    expect(globalThis.EventSource).toHaveBeenCalledTimes(1);
    const [url, options] = globalThis.EventSource.mock.calls[0];
    expect(url).toBe(`${API_BASE_URL}/featured-event`);
    expect(options).toEqual({ withCredentials: true });

    unmount();
    expect(getFeaturedSource().close).toHaveBeenCalled();
  });

  it("renders active event and places a bet when logged in", async () => {
    mockPostOnce({ data: { ok: true } });

    renderHome({ loggedIn: true });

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

    expect(await screen.findByRole("heading", { name: "Alpha vs Beta" })).toBeInTheDocument();
    const betButton = screen.getByRole("button", { name: /predict alpha/i });

    fireEvent.change(screen.getByLabelText(/wager amount/i), {
      target: { value: "15" },
    });
    fireEvent.click(betButton);

    await waitFor(() => {
      expect(screen.getByText(/wager placed on alpha for 🧇15/i)).toBeInTheDocument();
    });
  });

  it("shows auth message when trying to bet while logged out", async () => {
    renderHome({ loggedIn: false });

    act(() => {
      getFeaturedSource().onmessage({
        data: JSON.stringify({
          eventType: "active",
          event: {
            id: 9,
            event: "A vs B",
            endTime: Date.now() + 60_000,
            sideA: "A",
            sideB: "B",
            pools: [],
          },
        }),
      });
    });

    fireEvent.click(await screen.findByRole("button", { name: /predict a/i }));
    expect(screen.getByText(/log in to start playing/i)).toBeInTheDocument();
  });

  it("shows validation message for invalid bet amount", async () => {
    renderHome({ loggedIn: true });

    act(() => {
      getFeaturedSource().onmessage({
        data: JSON.stringify({
          eventType: "active",
          event: {
            id: 9,
            event: "A vs B",
            endTime: Date.now() + 60_000,
            sideA: "A",
            sideB: "B",
            pools: [],
          },
        }),
      });
    });

    fireEvent.change(await screen.findByLabelText(/wager amount/i), {
      target: { value: "0" },
    });
    fireEvent.click(screen.getByRole("button", { name: /predict a/i }));

    expect(
      screen.getByText(/please enter a valid whole dollar amount greater than 0/i),
    ).toBeInTheDocument();
  });

  it("shows live hero copy when stream is live even if event is previous", async () => {
    renderHome({ loggedIn: true });

    act(() => {
      getFeaturedSource().onmessage({
        data: JSON.stringify({
          isLive: true,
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

    expect(await screen.findByRole("heading", { name: /auzzywaffles is live/i })).toBeInTheDocument();
    expect(
      screen.getByText(/participate below and become one of the stream's top wafflers/i),
    ).toBeInTheDocument();
  });

  it("shows offline hero copy when stream is not live even if event is active", async () => {
    renderHome({ loggedIn: true });

    act(() => {
      getFeaturedSource().onmessage({
        data: JSON.stringify({
          isLive: false,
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

    expect(await screen.findByRole("heading", { name: /auzzywaffles is offline/i })).toBeInTheDocument();
    expect(
      screen.getByText(/tune in next time to become one of the stream's top wafflers/i),
    ).toBeInTheDocument();
  });

  it("shows login-gated song search message when logged out", () => {
    renderHome({ loggedIn: false });
    enableSongSearch();

    expect(
      screen.getByText(/log in with twitch to search and pick songs for the stream/i),
    ).toBeInTheDocument();
    expect(screen.queryByLabelText(/search songs or artists/i)).not.toBeInTheDocument();
  });

  it("does not search spotify for fewer than 2 characters", async () => {
    renderHome({ loggedIn: true });
    enableSongSearch();

    const input = await screen.findByLabelText(/search songs or artists/i);
    expect(screen.queryByRole("button", { name: /clear song search/i })).not.toBeInTheDocument();
    fireEvent.change(input, { target: { value: "t" } });
    expect(screen.getByRole("button", { name: /clear song search/i })).toBeInTheDocument();

    expect(screen.queryByText(/searching spotify/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/no song matches yet/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/could not load songs right now/i)).not.toBeInTheDocument();
  });

  it("searches spotify and lets the user select a result", async () => {
    let spotifySearchCalls = 0;
    const spotifyQueries = [];
    let resolveSearch;
    mockGetImplementation((url, config) => {
      if (url === "/spotify/search") {
        spotifySearchCalls += 1;
        spotifyQueries.push(config?.params?.q);
        if (config?.params?.q === "taylor") {
          expect(config?.params).toEqual({ q: "taylor", limit: 10 });
          return new Promise((resolve) => {
            resolveSearch = resolve;
          });
        }
        return Promise.resolve({ data: { items: [] } });
      }
      if (url === "/top-balances") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/top-wins") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/session") {
        return Promise.resolve({ data: { balance: 175 } });
      }
      return Promise.resolve({ data: {} });
    });

    renderHome({ loggedIn: true });
    enableSongSearch();

    const input = await screen.findByLabelText(/search songs or artists/i);
    enableSpotifyFakeTimers();
    fireEvent.change(input, { target: { value: "taylor" } });

    await waitForSpotifyDebounce();

    expect(await screen.findByText(/searching spotify/i)).toBeInTheDocument();

    await act(async () => {
      resolveSearch({
        data: {
          items: [
            {
              spotifyTrackId: "track-1",
              name: "Cruel Summer",
              artists: ["Taylor Swift"],
              albumName: "Lover",
              imageUrl: "https://image.example/cover.jpg",
              externalUrl: "https://open.spotify.com/track/track-1",
            },
          ],
        },
      });
      await Promise.resolve();
    });

    await waitFor(() =>
      expect(screen.getByRole("button", { name: /cruel summer/i })).toBeInTheDocument(),
    );
    const option = screen.getByRole("button", { name: /cruel summer/i });
    expect(screen.getByText(/taylor swift · lover/i)).toBeInTheDocument();

    fireEvent.click(option);

    expect(screen.getByText(/selected track/i)).toBeInTheDocument();
    expect(screen.getByText(/cruel summer/i)).toBeInTheDocument();
    expect(screen.getByText(/by taylor swift/i)).toBeInTheDocument();
    expect(screen.getByLabelText(/quantity/i)).toHaveValue(1);
    expect(screen.getByRole("link", { name: /view on spotify/i })).toHaveAttribute(
      "href",
      "https://open.spotify.com/track/track-1",
    );
    expect(
      screen.getByRole("button", { name: /submit track .*🧇50/i }),
    ).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /cruel summer/i })).not.toBeInTheDocument();
    expect(spotifySearchCalls).toBe(1);

    await Promise.resolve();
    expect(spotifySearchCalls).toBe(1);
    expect(spotifyQueries).toEqual(["taylor"]);

    enableSpotifyFakeTimers();
    fireEvent.change(input, { target: { value: "style" } });
    await waitForSpotifyDebounce();
    expect(spotifySearchCalls).toBe(2);
    expect(spotifyQueries).toEqual(["taylor", "style"]);
  });

  it("submits the selected song request and shows success", async () => {
    let selectedPayload = null;
    mockGetImplementation((url) => {
      if (url === "/spotify/search") {
        return Promise.resolve({
          data: {
            items: [
              {
                spotifyTrackId: "track-1",
                name: "Cruel Summer",
                artists: ["Taylor Swift"],
                albumName: "Lover",
                imageUrl: "https://image.example/cover.jpg",
                externalUrl: "https://open.spotify.com/track/track-1",
              },
            ],
          },
        });
      }
      if (url === "/top-balances") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/top-wins") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/session") {
        return Promise.resolve({ data: { balance: 175 } });
      }
      return Promise.resolve({ data: {} });
    });
    api.post.mockImplementation((url, payload) => {
      if (url === "/song-requests") {
        selectedPayload = payload;
        return Promise.resolve({ data: { message: "Song request submitted", balance: 50 } });
      }
      return Promise.resolve({ data: {} });
    });

    renderHome({ loggedIn: true });
    enableSongSearch();

    const input = await screen.findByLabelText(/search songs or artists/i);
    enableSpotifyFakeTimers();
    fireEvent.change(input, { target: { value: "taylor" } });
    await waitForSpotifyDebounce();
    await clickSongOption(/cruel summer/i);
    fireEvent.change(screen.getByLabelText(/quantity/i), {
      target: { value: "3" },
    });

    fireEvent.click(screen.getByRole("button", { name: /submit track/i }));

    expect(await screen.findByText(/song request submitted/i)).toBeInTheDocument();
    expect(screen.getByText("🧇50")).toBeInTheDocument();
    expect(selectedPayload).toEqual({
      spotifyTrackId: "track-1",
      name: "Cruel Summer",
      artists: ["Taylor Swift"],
      albumName: "Lover",
      imageUrl: "https://image.example/cover.jpg",
      externalUrl: "https://open.spotify.com/track/track-1",
      quantity: 3,
    });
  });

  it("disables the submit button while song request submission is in flight", async () => {
    let resolveSubmit;
    mockGetImplementation((url) => {
      if (url === "/spotify/search") {
        return Promise.resolve({
          data: {
            items: [
              {
                spotifyTrackId: "track-1",
                name: "Cruel Summer",
                artists: ["Taylor Swift"],
                albumName: "Lover",
                imageUrl: null,
                externalUrl: "https://open.spotify.com/track/track-1",
              },
            ],
          },
        });
      }
      if (url === "/top-balances") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/top-wins") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/session") {
        return Promise.resolve({ data: { balance: 175 } });
      }
      return Promise.resolve({ data: {} });
    });
    api.post.mockImplementation((url) => {
      if (url === "/song-requests") {
        return new Promise((resolve) => {
          resolveSubmit = resolve;
        });
      }
      return Promise.resolve({ data: {} });
    });

    renderHome({ loggedIn: true });
    enableSongSearch();

    const input = await screen.findByLabelText(/search songs or artists/i);
    enableSpotifyFakeTimers();
    fireEvent.change(input, { target: { value: "taylor" } });
    await waitForSpotifyDebounce();
    await clickSongOption(/cruel summer/i);
    fireEvent.change(screen.getByLabelText(/quantity/i), {
      target: { value: "2" },
    });

    const submitButton = screen.getByRole("button", { name: /submit track .*🧇100/i });
    fireEvent.click(submitButton);

    expect(screen.getByRole("button", { name: /submitting/i })).toBeDisabled();

    await act(async () => {
      resolveSubmit({ data: { message: "Song request submitted", balance: 75 } });
      await Promise.resolve();
    });

    expect(
      screen.getByRole("button", { name: /submit track .*🧇100/i }),
    ).toBeDisabled();
    expect(
      screen.getByText(/you need 🧇100 in your stockpile to submit this request/i),
    ).toBeInTheDocument();
  });

  it("shows inline error when song request submission fails", async () => {
    const consoleSpy = vi.spyOn(console, "error").mockImplementation(() => {});
    mockGetImplementation((url) => {
      if (url === "/spotify/search") {
        return Promise.resolve({
          data: {
            items: [
              {
                spotifyTrackId: "track-1",
                name: "Cruel Summer",
                artists: ["Taylor Swift"],
                albumName: "Lover",
                imageUrl: null,
                externalUrl: "https://open.spotify.com/track/track-1",
              },
            ],
          },
        });
      }
      if (url === "/top-balances") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/top-wins") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/session") {
        return Promise.resolve({ data: { balance: 175 } });
      }
      return Promise.resolve({ data: {} });
    });
    api.post.mockImplementation((url) => {
      if (url === "/song-requests") {
        return Promise.reject({ response: { data: { error: "Queue is closed" } } });
      }
      return Promise.resolve({ data: {} });
    });

    renderHome({ loggedIn: true });
    enableSongSearch();

    const input = await screen.findByLabelText(/search songs or artists/i);
    enableSpotifyFakeTimers();
    fireEvent.change(input, { target: { value: "taylor" } });
    await waitForSpotifyDebounce();
    await clickSongOption(/cruel summer/i);
    fireEvent.change(screen.getByLabelText(/quantity/i), {
      target: { value: "2" },
    });
    fireEvent.click(screen.getByRole("button", { name: /submit track .*🧇100/i }));

    expect(await screen.findByText(/queue is closed/i)).toBeInTheDocument();
    consoleSpy.mockRestore();
  });

  it("disables song request submit when stockpile is below the cost", async () => {
    mockGetImplementation((url) => {
      if (url === "/spotify/search") {
        return Promise.resolve({
          data: {
            items: [
              {
                spotifyTrackId: "track-1",
                name: "Cruel Summer",
                artists: ["Taylor Swift"],
                albumName: "Lover",
                imageUrl: null,
                externalUrl: "https://open.spotify.com/track/track-1",
              },
            ],
          },
        });
      }
      if (url === "/top-balances") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/top-wins") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/session") {
        return Promise.resolve({ data: { balance: 40 } });
      }
      return Promise.resolve({ data: {} });
    });

    renderHome({ loggedIn: true, balance: 40 });
    enableSongSearch();

    const input = await screen.findByLabelText(/search songs or artists/i);
    enableSpotifyFakeTimers();
    fireEvent.change(input, { target: { value: "taylor" } });
    await waitForSpotifyDebounce();
    await clickSongOption(/cruel summer/i);
    fireEvent.change(screen.getByLabelText(/quantity/i), {
      target: { value: "2" },
    });

    expect(screen.getByRole("button", { name: /submit track .*🧇100/i })).toBeDisabled();
    expect(
      screen.getByText(/you need 🧇100 in your stockpile to submit this request/i),
    ).toBeInTheDocument();
  });

  it("shows insufficient balance error returned by the backend", async () => {
    const consoleSpy = vi.spyOn(console, "error").mockImplementation(() => {});
    mockGetImplementation((url) => {
      if (url === "/spotify/search") {
        return Promise.resolve({
          data: {
            items: [
              {
                spotifyTrackId: "track-1",
                name: "Cruel Summer",
                artists: ["Taylor Swift"],
                albumName: "Lover",
                imageUrl: null,
                externalUrl: "https://open.spotify.com/track/track-1",
              },
            ],
          },
        });
      }
      if (url === "/top-balances") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/top-wins") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/session") {
        return Promise.resolve({ data: { balance: 175 } });
      }
      return Promise.resolve({ data: {} });
    });
    api.post.mockImplementation((url) => {
      if (url === "/song-requests") {
        return Promise.reject({ response: { data: { error: "Insufficient balance" } } });
      }
      return Promise.resolve({ data: {} });
    });

    renderHome({ loggedIn: true });
    enableSongSearch();

    const input = await screen.findByLabelText(/search songs or artists/i);
    enableSpotifyFakeTimers();
    fireEvent.change(input, { target: { value: "taylor" } });
    await waitForSpotifyDebounce();
    await clickSongOption(/cruel summer/i);
    fireEvent.click(screen.getByRole("button", { name: /submit track .*🧇50/i }));

    expect(await screen.findByText(/insufficient balance/i)).toBeInTheDocument();
    consoleSpy.mockRestore();
  });

  it("updates the submit price when quantity changes", async () => {
    mockGetImplementation((url) => {
      if (url === "/spotify/search") {
        return Promise.resolve({
          data: {
            items: [
              {
                spotifyTrackId: "track-1",
                name: "Cruel Summer",
                artists: ["Taylor Swift"],
                albumName: "Lover",
                imageUrl: null,
                externalUrl: "https://open.spotify.com/track/track-1",
              },
            ],
          },
        });
      }
      if (url === "/top-balances") return Promise.resolve({ data: { leaders: [] } });
      if (url === "/top-wins") return Promise.resolve({ data: { leaders: [] } });
      if (url === "/session") return Promise.resolve({ data: { balance: 175 } });
      return Promise.resolve({ data: {} });
    });

    renderHome({ loggedIn: true });
    enableSongSearch();

    const input = await screen.findByLabelText(/search songs or artists/i);
    enableSpotifyFakeTimers();
    fireEvent.change(input, { target: { value: "taylor" } });
    await waitForSpotifyDebounce();
    await clickSongOption(/cruel summer/i);

    const quantityInput = screen.getByLabelText(/quantity/i);
    fireEvent.change(quantityInput, { target: { value: "4" } });

    expect(screen.getByRole("button", { name: /submit track .*🧇200/i })).toBeInTheDocument();
  });

  it("disables submit for invalid quantity", async () => {
    mockGetImplementation((url) => {
      if (url === "/spotify/search") {
        return Promise.resolve({
          data: {
            items: [
              {
                spotifyTrackId: "track-1",
                name: "Cruel Summer",
                artists: ["Taylor Swift"],
                albumName: "Lover",
                imageUrl: null,
                externalUrl: "https://open.spotify.com/track/track-1",
              },
            ],
          },
        });
      }
      if (url === "/top-balances") return Promise.resolve({ data: { leaders: [] } });
      if (url === "/top-wins") return Promise.resolve({ data: { leaders: [] } });
      if (url === "/session") return Promise.resolve({ data: { balance: 175 } });
      return Promise.resolve({ data: {} });
    });

    renderHome({ loggedIn: true });
    enableSongSearch();

    const input = await screen.findByLabelText(/search songs or artists/i);
    enableSpotifyFakeTimers();
    fireEvent.change(input, { target: { value: "taylor" } });
    await waitForSpotifyDebounce();
    await clickSongOption(/cruel summer/i);

    fireEvent.change(screen.getByLabelText(/quantity/i), { target: { value: "0" } });

    expect(screen.getByRole("button", { name: /submit track .*🧇50/i })).toBeDisabled();
    expect(screen.getByText(/quantity must be a positive whole number/i)).toBeInTheDocument();
  });

  it("shows empty song search state when spotify returns no matches", async () => {
    mockGetImplementation((url) => {
      if (url === "/spotify/search") {
        return Promise.resolve({ data: { items: [] } });
      }
      if (url === "/top-balances") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/top-wins") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/session") {
        return Promise.resolve({ data: { balance: 175 } });
      }
      return Promise.resolve({ data: {} });
    });

    renderHome({ loggedIn: true });
    enableSongSearch();

    const input = await screen.findByLabelText(/search songs or artists/i);
    enableSpotifyFakeTimers();
    fireEvent.change(input, { target: { value: "zzzz" } });

    await waitForSpotifyDebounce();

    expect(await screen.findByText(/no song matches yet/i)).toBeInTheDocument();
  });

  it("shows inline song search errors", async () => {
    const consoleSpy = vi.spyOn(console, "error").mockImplementation(() => {});
    mockGetImplementation((url) => {
      if (url === "/spotify/search") {
        return Promise.reject({ response: { data: { error: "Spotify timeout" } } });
      }
      if (url === "/top-balances") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/top-wins") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/session") {
        return Promise.resolve({ data: { balance: 175 } });
      }
      return Promise.resolve({ data: {} });
    });

    renderHome({ loggedIn: true });
    enableSongSearch();

    const input = await screen.findByLabelText(/search songs or artists/i);
    enableSpotifyFakeTimers();
    fireEvent.change(input, { target: { value: "taylor" } });

    await waitForSpotifyDebounce();

    expect(await screen.findByText(/spotify timeout/i)).toBeInTheDocument();
    consoleSpy.mockRestore();
  });

  it("clears song results when the user clears the input", async () => {
    mockGetImplementation((url) => {
      if (url === "/spotify/search") {
        return Promise.resolve({
          data: {
            items: [
              {
                spotifyTrackId: "track-1",
                name: "Cruel Summer",
                artists: ["Taylor Swift"],
                albumName: "Lover",
                imageUrl: null,
                externalUrl: "https://open.spotify.com/track/track-1",
              },
            ],
          },
        });
      }
      if (url === "/top-balances") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/top-wins") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/session") {
        return Promise.resolve({ data: { balance: 175 } });
      }
      return Promise.resolve({ data: {} });
    });

    renderHome({ loggedIn: true });
    enableSongSearch();

    const input = await screen.findByLabelText(/search songs or artists/i);
    enableSpotifyFakeTimers();
    fireEvent.change(input, { target: { value: "taylor" } });

    await waitForSpotifyDebounce();

    expect(await screen.findByText(/cruel summer/i)).toBeInTheDocument();

    fireEvent.change(input, { target: { value: "" } });

    expect(screen.queryByText(/cruel summer/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/no song matches yet/i)).not.toBeInTheDocument();
  });

  it("clears the search field and results with the clear button", async () => {
    mockGetImplementation((url) => {
      if (url === "/spotify/search") {
        return Promise.resolve({
          data: {
            items: [
              {
                spotifyTrackId: "track-1",
                name: "Cruel Summer",
                artists: ["Taylor Swift"],
                albumName: "Lover",
                imageUrl: null,
                externalUrl: "https://open.spotify.com/track/track-1",
              },
            ],
          },
        });
      }
      if (url === "/top-balances") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/top-wins") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/session") {
        return Promise.resolve({ data: { balance: 175 } });
      }
      return Promise.resolve({ data: {} });
    });

    renderHome({ loggedIn: true });
    enableSongSearch();

    const input = await screen.findByLabelText(/search songs or artists/i);
    enableSpotifyFakeTimers();
    fireEvent.change(input, { target: { value: "taylor" } });

    await waitForSpotifyDebounce();

    expect(await screen.findByText(/cruel summer/i)).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: /clear song search/i }));

    expect(input).toHaveValue("");
    expect(screen.queryByText(/cruel summer/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/no song matches yet/i)).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /clear song search/i })).not.toBeInTheDocument();
  });

  it("clears the selected song with the clear button", async () => {
    mockGetImplementation((url) => {
      if (url === "/spotify/search") {
        return Promise.resolve({
          data: {
            items: [
              {
                spotifyTrackId: "track-1",
                name: "Cruel Summer",
                artists: ["Taylor Swift"],
                albumName: "Lover",
                imageUrl: null,
                externalUrl: "https://open.spotify.com/track/track-1",
              },
            ],
          },
        });
      }
      if (url === "/top-balances") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/top-wins") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/session") {
        return Promise.resolve({ data: { balance: 175 } });
      }
      return Promise.resolve({ data: {} });
    });

    renderHome({ loggedIn: true });
    enableSongSearch();

    const input = await screen.findByLabelText(/search songs or artists/i);
    enableSpotifyFakeTimers();
    fireEvent.change(input, { target: { value: "taylor" } });
    await waitForSpotifyDebounce();
    await clickSongOption(/cruel summer/i);

    expect(screen.getByText(/selected track/i)).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: /clear song search/i }));

    expect(screen.queryByText(/selected track/i)).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /submit track .*🧇50/i })).not.toBeInTheDocument();
  });

  it("ignores stale spotify search responses", async () => {
    let firstResolve;
    let secondResolve;

    mockGetImplementation((url, config) => {
      if (url === "/spotify/search") {
        if (config?.params?.q === "tay") {
          return new Promise((resolve) => {
            firstResolve = resolve;
          });
        }
        if (config?.params?.q === "taylor") {
          return new Promise((resolve) => {
            secondResolve = resolve;
          });
        }
      }
      if (url === "/top-balances") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/top-wins") {
        return Promise.resolve({ data: { leaders: [] } });
      }
      if (url === "/session") {
        return Promise.resolve({ data: { balance: 175 } });
      }
      return Promise.resolve({ data: {} });
    });

    renderHome({ loggedIn: true });
    enableSongSearch();

    const input = await screen.findByLabelText(/search songs or artists/i);

    enableSpotifyFakeTimers();
    fireEvent.change(input, { target: { value: "tay" } });
    await waitForSpotifyDebounce();

    enableSpotifyFakeTimers();
    fireEvent.change(input, { target: { value: "taylor" } });
    await waitForSpotifyDebounce();

    await act(async () => {
      secondResolve({
        data: {
          items: [
            {
              spotifyTrackId: "track-2",
              name: "Style",
              artists: ["Taylor Swift"],
              albumName: "1989",
              imageUrl: null,
              externalUrl: "https://open.spotify.com/track/track-2",
            },
          ],
        },
      });
      await Promise.resolve();
    });

    expect(await screen.findByText(/style/i)).toBeInTheDocument();

    await act(async () => {
      firstResolve({
        data: {
          items: [
            {
              spotifyTrackId: "track-1",
              name: "Old Result",
              artists: ["Someone Else"],
              albumName: "Old Album",
              imageUrl: null,
              externalUrl: "https://open.spotify.com/track/track-1",
            },
          ],
        },
      });
      await Promise.resolve();
    });

    expect(screen.queryByText(/old result/i)).not.toBeInTheDocument();
    expect(screen.getByText(/style/i)).toBeInTheDocument();
  });

  it("hides song search when featured-event disables it", async () => {
    renderHome({ loggedIn: true });
    enableSongSearch();

    expect(await screen.findByLabelText(/search songs or artists/i)).toBeInTheDocument();

    act(() => {
      getFeaturedSource().onmessage({
        data: JSON.stringify({
          isLive: true,
          eventType: "active",
          songSearchEnabled: false,
          event: {
            id: 1,
            sport: "nfl",
            event: "Alpha vs Beta",
            description: "Live now",
            endTime: Date.now() + 60_000,
            sideA: "Alpha",
            sideB: "Beta",
            pools: [],
          },
        }),
      });
    });

    expect(screen.queryByLabelText(/search songs or artists/i)).not.toBeInTheDocument();
  });

  it("renders previous event winner and position summaries", async () => {
    betsState.bets = [
      { side: "Alpha", amount: 10, payout: 20, odds: 100 },
      { side: "Beta", amount: 5, payout: 0, odds: -110 },
    ];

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
            winner: "Alpha",
            pools: [
              { side: "Alpha", amount: 100 },
              { side: "Beta", amount: 100 },
            ],
          },
        }),
      });
    });

    expect(await screen.findByText(/winner:/i)).toBeInTheDocument();
    expect(screen.getByText("Winner")).toBeInTheDocument();
    expect(screen.getByText(/net return: \+🧇5/i)).toBeInTheDocument();
  });

  it("shows parse/source SSE failures", async () => {
    const errorSpy = vi.spyOn(console, "error").mockImplementation(() => {});
    renderHome();

    act(() => {
      getFeaturedSource().onmessage({ data: "not-json" });
    });
    expect(await screen.findByText(/could not load events right now/i)).toBeInTheDocument();

    act(() => {
      getFeaturedSource().onerror(new Error("sse failed"));
    });
    expect(screen.getAllByText(/reconnecting to live updates/i).length).toBeGreaterThan(0);

    errorSpy.mockRestore();
  });

  it("shows reconnect banner when featured stream errors during previous event", async () => {
    const errorSpy = vi.spyOn(console, "error").mockImplementation(() => {});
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
            winner: "Alpha",
            pools: [
              { side: "Alpha", amount: 100 },
              { side: "Beta", amount: 100 },
            ],
          },
        }),
      });
    });

    expect(await screen.findByText(/winner:/i)).toBeInTheDocument();

    act(() => {
      getFeaturedSource().onerror(new Error("featured disconnected"));
    });

    expect(screen.getAllByText(/reconnecting to live updates/i).length).toBeGreaterThan(0);
    errorSpy.mockRestore();
  });

  it("shows reconnect banner when mybets reconnects during active event", async () => {
    renderHome({ loggedIn: true });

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

    expect(await screen.findByRole("heading", { name: "Alpha vs Beta" })).toBeInTheDocument();
    expect(screen.queryByText(/reconnecting to live updates/i)).not.toBeInTheDocument();

    act(() => {
      setStreamReconnecting("mybets", true);
    });

    expect(screen.getAllByText(/reconnecting to live updates/i).length).toBeGreaterThan(0);
  });

  it("does not show reconnect banner for notifications reconnect only", async () => {
    renderHome({ loggedIn: true });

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

    expect(await screen.findByRole("heading", { name: "Alpha vs Beta" })).toBeInTheDocument();

    act(() => {
      setStreamReconnecting("notifications", true);
    });

    expect(screen.queryByText(/reconnecting to live updates/i)).not.toBeInTheDocument();
  });

  it("opens and closes modals via escape and outside click with body overflow reset", async () => {
    renderHome();

    fireEvent.click(screen.getByRole("button", { name: "How to Win" }));
    const heading = await screen.findByRole("heading", { name: "How to Win" });
    expect(heading).toBeInTheDocument();
    expect(document.body.style.overflow).toBe("hidden");
    const content = heading.closest(".howToWinModal__content");
    expect(content).not.toBeNull();
    expect(content).toHaveClass("howToWinModal__content");
    expect(screen.getByRole("button", { name: "Start Winning" })).toBeInTheDocument();

    fireEvent.keyDown(document, { key: "Escape" });
    await waitFor(() => {
      expect(screen.queryByRole("heading", { name: "How to Win" })).toBeNull();
    });
    expect(document.body.style.overflow).toBe("");

    fireEvent.click(screen.getByRole("button", { name: "How to Win" }));
    expect(await screen.findByRole("heading", { name: "How to Win" })).toBeInTheDocument();

    fireEvent.click(screen.getByRole("dialog", { name: "How to Win" }));
    await waitFor(() => {
      expect(screen.queryByRole("heading", { name: "How to Win" })).toBeNull();
    });
    expect(document.body.style.overflow).toBe("");
  });
});
