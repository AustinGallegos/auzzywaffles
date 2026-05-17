import { renderHook, act } from "@testing-library/react";
import { beforeEach, afterEach, describe, expect, it, vi } from "vitest";

import { getLastEventSource, installMockEventSource, resetMockEventSource } from "../test/eventSource.js";
import useNotifications from "./useNotifications";
import { API_BASE_URL } from "../config";

beforeEach(() => {
  installMockEventSource();
});

afterEach(() => {
  vi.clearAllMocks();
  resetMockEventSource();
});

describe("useNotifications", () => {
  const notificationPayload = {
    event_id: 7,
    bet_id: 3,
    result: "win",
    net_amount: 1500,
    seen: false,
    created_at: "2024-01-01T00:00:00.000Z",
    updated_at: "2024-01-01T00:05:00.000Z",
    event: {
      name: "Championship",
      sport: "nfl",
      end_time: "2024-01-01T02:00:00.000Z",
      side_a: "Alpha",
      side_b: "Beta",
    },
  };

  it("subscribes to notifications and parses payloads", async () => {
    const { result, unmount } = renderHook(() => useNotifications(true));
    const source = getLastEventSource();

    expect(globalThis.EventSource).toHaveBeenCalledWith(
      `${API_BASE_URL}/notifications`,
      { withCredentials: true }
    );

    await act(async () => {
      source.onmessage({
        data: JSON.stringify({ notifications: [notificationPayload] }),
      });
      await Promise.resolve();
    });

    expect(result.current.items).toEqual([notificationPayload]);
    expect(result.current.hasUnread).toBe(true);
    expect(result.current.error).toBeNull();

    unmount();
    expect(source.close).toHaveBeenCalled();
  });

  it("handles empty notifications and logout", async () => {
    const { result, rerender } = renderHook(({ loggedIn }) => useNotifications(loggedIn), {
      initialProps: { loggedIn: true },
    });
    const source = getLastEventSource();

    await act(async () => {
      source.onmessage({ data: JSON.stringify({ notifications: [] }) });
      await Promise.resolve();
    });

    expect(result.current.items).toEqual([]);
    expect(result.current.hasUnread).toBe(false);

    await act(async () => {
      rerender({ loggedIn: false });
    });

    expect(result.current.items).toEqual([]);
    expect(result.current.hasUnread).toBe(false);
    expect(result.current.error).toBeNull();
  });

  it("does not subscribe when logged out", () => {
    renderHook(() => useNotifications(false));
    expect(globalThis.EventSource).not.toHaveBeenCalled();
  });

  it("captures parsing and source errors", async () => {
    const consoleSpy = vi.spyOn(console, "error").mockImplementation(() => {});
    const { result } = renderHook(() => useNotifications(true));
    const source = getLastEventSource();

    await act(async () => {
      source.onmessage({ data: "not json" });
      await Promise.resolve();
    });

    expect(consoleSpy).toHaveBeenCalled();
    expect(result.current.error).toBeInstanceOf(Error);

    act(() => {
      source.onerror(new Error("boom"));
    });

    expect(consoleSpy).toHaveBeenCalled();
    expect(result.current.error).toBeInstanceOf(Error);
    expect(source.close).not.toHaveBeenCalled();

    consoleSpy.mockRestore();
  });

  it("handles server shutdown events and removes the listener on cleanup", async () => {
    const { result, unmount } = renderHook(() => useNotifications(true));
    const source = getLastEventSource();
    const shutdownHandler = source.listeners.get("server_shutdown");

    expect(source.addEventListener).toHaveBeenCalledWith("server_shutdown", expect.any(Function));

    act(() => {
      shutdownHandler();
    });

    expect(result.current.error).toBeInstanceOf(Error);
    expect(result.current.error?.message).toBe("Server is restarting");

    unmount();

    expect(source.removeEventListener).toHaveBeenCalledWith("server_shutdown", shutdownHandler);
    expect(source.close).toHaveBeenCalled();
  });
});
