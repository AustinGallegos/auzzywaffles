import { render, screen, waitFor, fireEvent } from "@testing-library/react";
import { describe, it, expect, afterEach, vi } from "vitest";
import { act } from "react";
import { useEffect } from "react";
import api, {
  resetApiMock,
  mockGetOnce,
  mockGetErrorOnce,
  mockGetImplementation,
} from "../test/apiMock.js";
import TopBalances from "./TopBalances";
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

describe("TopBalances", () => {
  it("renders leaderboard without rank when logged out", async () => {
    mockGetOnce({
      data: {
        leaders: [
          { username: "alice", balance: 100 },
          { username: "bob", balance: 80 },
        ],
      },
    });
    render(
      <AuthProvider>
        <TopBalances />
      </AuthProvider>
    );
    expect(await screen.findByText("Top Stockpiles")).toBeInTheDocument();
    expect(screen.getByText("alice")).toBeInTheDocument();
    expect(screen.getByText("🧇100")).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: /refresh top stockpiles/i })
    ).toBeInTheDocument();
    expect(screen.queryByText("Your Rank")).toBeNull();
    expect(api.get).toHaveBeenCalledWith("/top-balances", {
      params: { page: 0, limit: 10 },
    });
  });

  it("shows your rank when provided and logged in", async () => {
    mockGetOnce({
      data: {
        leaders: [{ username: "alice", balance: 100 }],
        yourRank: 3,
        yourBalance: 500,
      },
    });
    render(
      <AuthProvider>
        <LoginWrapper>
          <TopBalances />
        </LoginWrapper>
      </AuthProvider>
    );
    expect(await screen.findByText("Top Stockpiles")).toBeInTheDocument();
    expect(screen.getByText("Your Rank")).toBeInTheDocument();
    expect(screen.getByText('#3 · 🧇500')).toBeInTheDocument();
  });

  it("does not show your rank if not provided", async () => {
    mockGetOnce({
      data: {
        leaders: [{ username: "alice", balance: 100 }],
      },
    });
    render(
      <AuthProvider>
        <LoginWrapper>
          <TopBalances />
        </LoginWrapper>
      </AuthProvider>
    );
    expect(await screen.findByText("Top Stockpiles")).toBeInTheDocument();
    expect(screen.queryByText("Your Rank")).toBeNull();
  });

  it("returns null when no leaders", async () => {
    mockGetOnce({ data: { leaders: [] } });
    render(
      <AuthProvider>
        <TopBalances />
      </AuthProvider>
    );
    await waitFor(() => expect(api.get).toHaveBeenCalled());
    expect(screen.queryByText("Top Stockpiles")).toBeNull();
  });

  it("formats negative balances with minus before waffle token", async () => {
    mockGetOnce({
      data: { leaders: [{ username: "alice", balance: -50 }] },
    });
    render(
      <AuthProvider>
        <TopBalances />
      </AuthProvider>
    );
    expect(await screen.findByText("Top Stockpiles")).toBeInTheDocument();
    expect(screen.getByText("-🧇50")).toBeInTheDocument();
  });

  it("shows error message on fetch failure", async () => {
    const consoleSpy = vi.spyOn(console, "error").mockImplementation(() => {});
    mockGetErrorOnce(new Error("fail"));

    render(
      <AuthProvider>
        <TopBalances />
      </AuthProvider>
    );

    expect(await screen.findByText("Top Stockpiles")).toBeInTheDocument();
    expect(screen.getByText("Unable to load top stockpiles.")).toBeInTheDocument();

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
        <TopBalances />
      </AuthProvider>
    );

    await waitFor(() => expect(requests.length).toBe(1));

    act(() => {
      requests[0].resolve({
        data: {
          leaders: [{ username: "alice", balance: 100 }],
        },
      });
    });

    expect(await screen.findByText("Top Stockpiles")).toBeInTheDocument();

    const refreshButton = screen.getByRole("button", {
      name: /refresh top stockpiles/i,
    });
    expect(refreshButton).toBeEnabled();

    fireEvent.click(refreshButton);
    await waitFor(() => expect(requests.length).toBe(2));

    expect(api.get).toHaveBeenNthCalledWith(2, "/top-balances", {
      params: { page: 0, limit: 10 },
    });
    expect(refreshButton).toBeDisabled();

    act(() => {
      requests[1].resolve({
        data: {
          leaders: [{ username: "bob", balance: 88 }],
        },
      });
    });

    expect(await screen.findByText("bob")).toBeInTheDocument();
    expect(refreshButton).toBeEnabled();
  });

  it("keeps ranks aligned with displayed data while loading next page", async () => {
    const requests = [];
    mockGetImplementation((_url, options) =>
      new Promise((resolve) => {
        requests.push({ resolve, options });
      })
    );

    render(
      <AuthProvider>
        <TopBalances />
      </AuthProvider>
    );

    await waitFor(() => expect(requests.length).toBe(1));
    expect(requests[0].options).toEqual({ params: { page: 0, limit: 10 } });

    act(() => {
      requests[0].resolve({
        data: {
          leaders: [
            { username: "alice", balance: 100 },
            { username: "bob", balance: 80 },
          ],
          hasMore: true,
        },
      });
    });

    expect(await screen.findByText("Top Stockpiles")).toBeInTheDocument();
    expect(screen.getByText("alice")).toBeInTheDocument();
    expect(screen.getByText("🧇100")).toBeInTheDocument();
    expect(screen.getByText("#1")).toBeInTheDocument();

    const nextButton = await screen.findByRole("button", { name: /next page/i });
    fireEvent.click(nextButton);

    await waitFor(() => expect(requests.length).toBe(2));
    expect(api.get).toHaveBeenNthCalledWith(2, "/top-balances", {
      params: { page: 1, limit: 10 },
    });

    // While the request is in-flight, the displayed ranks remain on the previous page
    expect(screen.getByText("#1")).toBeInTheDocument();
    expect(screen.queryByText("#11")).toBeNull();
    expect(screen.getByText("alice")).toBeInTheDocument();

    act(() => {
      requests[1].resolve({
        data: {
          leaders: [
            { username: "carol", balance: 60 },
            { username: "dave", balance: 55 },
          ],
          hasMore: false,
        },
      });
    });

    await waitFor(() => expect(screen.getByText("#11")).toBeInTheDocument());
    expect(screen.getByText("carol")).toBeInTheDocument();
    expect(screen.queryByText("alice")).toBeNull();
  });
});
