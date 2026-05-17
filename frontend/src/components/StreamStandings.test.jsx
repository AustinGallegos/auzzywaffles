import { render, screen, waitFor, fireEvent } from "@testing-library/react";
import { describe, it, expect, afterEach, vi, beforeEach } from "vitest";
import { act, StrictMode, useEffect } from "react";

import {
  mockGetOnce,
  mockGetImplementation,
  resetApiMock,
  default as api,
} from "../test/apiMock.js";
import StreamStandings from "./StreamStandings";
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

beforeEach(() => {
  vi.useRealTimers();
});

describe("StreamStandings", () => {
  it("renders current standings as a 3x3 grid", async () => {
    mockGetOnce({
      data: {
        mode: "current",
        title: "Current Standings",
        subtitle: "For Active Stream",
        leaders: [
          { username: "alice", profit: 1250 },
          { username: "bob", profit: 900 },
          { username: "carol", profit: -50 },
        ],
      },
    });

    render(
      <AuthProvider>
        <StreamStandings />
      </AuthProvider>
    );

    expect(await screen.findByText("Current Standings")).toBeInTheDocument();
    expect(screen.getByText("For Active Stream")).toBeInTheDocument();
    expect(screen.getByText("alice")).toBeInTheDocument();
    expect(screen.getByText("+🧇1,250")).toBeInTheDocument();
    expect(api.get).toHaveBeenCalledWith("/stream-standings");
  });

  it("shows logged in user rank and profit", async () => {
    mockGetOnce({
      data: {
        mode: "prior",
        title: "Previous Standings",
        subtitle: "From Previous Stream",
        leaders: [{ username: "alice", profit: 250 }],
        yourRank: 2,
        yourProfit: -100,
      },
    });

    render(
      <AuthProvider>
        <LoginWrapper>
          <StreamStandings />
        </LoginWrapper>
      </AuthProvider>
    );

    expect(await screen.findByText("Previous Standings")).toBeInTheDocument();
    expect(screen.getByText("Your Rank")).toBeInTheDocument();
    expect(screen.getByText("#2 · -🧇100")).toBeInTheDocument();
  });

  it("loads standings once and does not auto-poll", async () => {
    const intervalSpy = vi.spyOn(globalThis, "setInterval");
    mockGetOnce({
      data: {
        mode: "current",
        title: "Current Standings",
        subtitle: "For Active Stream",
        leaders: [{ username: "alice", profit: 250 }],
      },
    });

    render(
      <AuthProvider>
        <StreamStandings />
      </AuthProvider>
    );

    expect(await screen.findByText("Current Standings")).toBeInTheDocument();
    expect(api.get).toHaveBeenCalledTimes(1);
    expect(intervalSpy).not.toHaveBeenCalledWith(expect.any(Function), 15000);
    intervalSpy.mockRestore();
  });

  it("does not get stuck loading on initial render in StrictMode", async () => {
    mockGetOnce({
      data: {
        title: "Current Standings",
        subtitle: "For Active Stream",
        leaders: [{ username: "alice", profit: 250 }],
      },
    });
    mockGetOnce({
      data: {
        title: "Current Standings",
        subtitle: "For Active Stream",
        leaders: [{ username: "alice", profit: 250 }],
      },
    });

    render(
      <StrictMode>
        <AuthProvider>
          <StreamStandings />
        </AuthProvider>
      </StrictMode>
    );

    expect(await screen.findByText("Current Standings")).toBeInTheDocument();
    expect(screen.getByText("alice")).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: /refresh stream standings/i })
    ).toBeEnabled();
  });

  it("refreshes standings on button click and disables while loading", async () => {
    const requests = [];
    mockGetImplementation((_url) =>
      new Promise((resolve) => {
        requests.push({ resolve });
      })
    );

    render(
      <AuthProvider>
        <StreamStandings />
      </AuthProvider>
    );

    await waitFor(() => expect(requests.length).toBe(1));

    act(() => {
      requests[0].resolve({
        data: {
          title: "Current Standings",
          subtitle: "For Active Stream",
          leaders: [{ username: "alice", profit: 250 }],
        },
      });
    });

    expect(await screen.findByText("Current Standings")).toBeInTheDocument();
    const refreshButton = screen.getByRole("button", {
      name: /refresh stream standings/i,
    });
    expect(refreshButton).toBeEnabled();

    fireEvent.click(refreshButton);
    await waitFor(() => expect(requests.length).toBe(2));
    expect(api.get).toHaveBeenNthCalledWith(2, "/stream-standings");
    expect(refreshButton).toBeDisabled();

    act(() => {
      requests[1].resolve({
        data: {
          title: "Current Standings",
          subtitle: "For Active Stream",
          leaders: [{ username: "bob", profit: 500 }],
        },
      });
    });

    expect(await screen.findByText("bob")).toBeInTheDocument();
    expect(refreshButton).toBeEnabled();
  });
});
