import {
  render,
  screen,
  waitFor,
  fireEvent,
} from "@testing-library/react";
import { describe, it, expect, afterEach, vi } from "vitest";
import { act } from "react";
import { useEffect } from "react";

import api, {
  resetApiMock,
  mockGetOnce,
  mockGetErrorOnce,
  mockGetImplementation,
} from "../test/apiMock.js";
import TopWins from "./TopWins";
import { AuthProvider, useAuthDispatch } from "../context/AuthContext.jsx";

function LoginWrapper({ children }) {
  const dispatch = useAuthDispatch();
  useEffect(() => {
    dispatch({
      type: "LOGIN_SUCCESS",
      username: "alice",
      csrfToken: "tok",
      balance: 100,
    });
  }, [dispatch]);
  return children;
}

afterEach(() => {
  resetApiMock();
});

describe("TopWins", () => {
  it("renders leaderboard without rank when logged out", async () => {
    mockGetOnce({
      data: {
        leaders: [
          { username: "alice", wins: 12 },
          { username: "bob", wins: 10 },
        ],
      },
    });

    render(
      <AuthProvider>
        <TopWins />
      </AuthProvider>
    );

    expect(await screen.findByText("Top Wins")).toBeInTheDocument();
    expect(screen.getByText("alice")).toBeInTheDocument();
    expect(screen.getByText("12 Wins")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /refresh top wins/i })).toBeInTheDocument();
    expect(screen.queryByText("Your Rank")).toBeNull();
    expect(api.get).toHaveBeenCalledWith("/top-wins", {
      params: { page: 0, limit: 10 },
    });
  });

  it("shows your rank when provided and logged in", async () => {
    mockGetOnce({
      data: {
        leaders: [{ username: "alice", wins: 12 }],
        yourRank: 3,
        yourWins: 25,
      },
    });

    render(
      <AuthProvider>
        <LoginWrapper>
          <TopWins />
        </LoginWrapper>
      </AuthProvider>
    );

    expect(await screen.findByText("Top Wins")).toBeInTheDocument();
    expect(screen.getByText("Your Rank")).toBeInTheDocument();
    expect(screen.getByText("#3 · 25 Wins")).toBeInTheDocument();
  });

  it("does not show your rank if not provided", async () => {
    mockGetOnce({
      data: {
        leaders: [{ username: "alice", wins: 12 }],
      },
    });

    render(
      <AuthProvider>
        <LoginWrapper>
          <TopWins />
        </LoginWrapper>
      </AuthProvider>
    );

    expect(await screen.findByText("Top Wins")).toBeInTheDocument();
    expect(screen.queryByText("Your Rank")).toBeNull();
  });

  it("returns null when no leaders", async () => {
    mockGetOnce({ data: { leaders: [] } });
    render(
      <AuthProvider>
        <TopWins />
      </AuthProvider>
    );

    await waitFor(() => expect(api.get).toHaveBeenCalled());
    expect(screen.queryByText("Top Wins")).toBeNull();
  });

  it("shows error message on fetch failure", async () => {
    const consoleSpy = vi.spyOn(console, "error").mockImplementation(() => {});
    mockGetErrorOnce(new Error("fail"));

    render(
      <AuthProvider>
        <TopWins />
      </AuthProvider>
    );

    expect(await screen.findByText("Top Wins")).toBeInTheDocument();
    expect(screen.getByText("Unable to load top wins.")).toBeInTheDocument();
    consoleSpy.mockRestore();
  });

  it("refreshes the current page and disables refresh while loading", async () => {
    const requests = [];
    mockGetImplementation((_url, options) =>
      new Promise((resolve) => {
        requests.push({ resolve, options });
      })
    );

    render(
      <AuthProvider>
        <TopWins />
      </AuthProvider>
    );

    await waitFor(() => expect(requests.length).toBe(1));

    act(() => {
      requests[0].resolve({
        data: {
          leaders: [{ username: "alice", wins: 12 }],
        },
      });
    });

    expect(await screen.findByText("Top Wins")).toBeInTheDocument();

    const refreshButton = screen.getByRole("button", { name: /refresh top wins/i });
    expect(refreshButton).toBeEnabled();

    fireEvent.click(refreshButton);
    await waitFor(() => expect(requests.length).toBe(2));

    expect(api.get).toHaveBeenNthCalledWith(2, "/top-wins", {
      params: { page: 0, limit: 10 },
    });
    expect(refreshButton).toBeDisabled();

    act(() => {
      requests[1].resolve({
        data: {
          leaders: [{ username: "bob", wins: 9 }],
        },
      });
    });

    expect(await screen.findByText("bob")).toBeInTheDocument();
    expect(refreshButton).toBeEnabled();
  });

  it("keeps ranks aligned while loading next page", async () => {
    const requests = [];
    mockGetImplementation((_url, options) =>
      new Promise((resolve) => {
        requests.push({ resolve, options });
      })
    );

    render(
      <AuthProvider>
        <TopWins />
      </AuthProvider>
    );

    await waitFor(() => expect(requests.length).toBe(1));
    expect(requests[0].options).toEqual({ params: { page: 0, limit: 10 } });

    act(() => {
      requests[0].resolve({
        data: {
          leaders: [
            { username: "alice", wins: 12 },
            { username: "bob", wins: 10 },
          ],
          hasMore: true,
        },
      });
    });

    expect(await screen.findByText("Top Wins")).toBeInTheDocument();
    expect(screen.getByText("alice")).toBeInTheDocument();
    expect(screen.getByText("#1")).toBeInTheDocument();

    const nextButton = await screen.findByRole("button", { name: /next page/i });
    fireEvent.click(nextButton);

    await waitFor(() => expect(requests.length).toBe(2));
    expect(api.get).toHaveBeenNthCalledWith(2, "/top-wins", {
      params: { page: 1, limit: 10 },
    });

    expect(screen.getByText("#1")).toBeInTheDocument();
    expect(screen.queryByText("#11")).toBeNull();
    expect(screen.getByText("alice")).toBeInTheDocument();

    act(() => {
      requests[1].resolve({
        data: {
          leaders: [
            { username: "carol", wins: 8 },
            { username: "dave", wins: 7 },
          ],
          hasMore: false,
        },
      });
    });

    await waitFor(() => expect(screen.getByText("#11")).toBeInTheDocument());
    expect(screen.getByText("carol")).toBeInTheDocument();
  });
});
