import { renderHook, act, waitFor } from "@testing-library/react";
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";

const mocks = vi.hoisted(() => {
  const api = {
    get: vi.fn(),
    post: vi.fn(),
    interceptors: {
      request: {
        use: vi.fn(() => 77),
        eject: vi.fn(),
      },
      response: {
        use: vi.fn(),
        eject: vi.fn(),
      },
    },
  };

  return {
    api,
    getCookie: vi.fn(() => null),
  };
});

vi.mock("../api.js", () => ({
  default: mocks.api,
}));

vi.mock("../utils/cookies.js", () => ({
  getCookie: (...args) => mocks.getCookie(...args),
}));

import { AuthProvider, useAuthState, useAuthDispatch } from "./AuthContext.jsx";

describe("AuthContext", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mocks.getCookie.mockReturnValue(null);
    mocks.api.get.mockResolvedValue({ data: {} });
  });

  afterEach(() => {
    vi.clearAllMocks();
  });

  it("dispatches LOGIN_SUCCESS, UPDATE_BALANCE, and LOGOUT actions", () => {
    const { result } = renderHook(
      () => {
        const state = useAuthState();
        const dispatch = useAuthDispatch();
        return { state, dispatch };
      },
      { wrapper: AuthProvider },
    );

    act(() => {
      result.current.dispatch({
        type: "LOGIN_SUCCESS",
        username: "alice",
        csrfToken: "token",
        balance: 50,
      });
    });

    expect(result.current.state).toEqual({
      loggedIn: true,
      username: "alice",
      csrfToken: "token",
      balance: 50,
      isAdmin: false,
      isSessionChecked: true,
    });

    act(() => {
      result.current.dispatch({ type: "UPDATE_BALANCE", balance: 75 });
    });
    expect(result.current.state.balance).toBe(75);

    act(() => {
      result.current.dispatch({ type: "LOGOUT" });
    });

    expect(result.current.state).toEqual({
      loggedIn: false,
      username: null,
      csrfToken: null,
      balance: 0,
      isAdmin: false,
      isSessionChecked: true,
    });
  });

  it("checks session without calling /session when csrf cookie is missing", async () => {
    const { result } = renderHook(() => useAuthState(), { wrapper: AuthProvider });

    await waitFor(() => {
      expect(result.current.isSessionChecked).toBe(true);
    });

    expect(result.current.loggedIn).toBe(false);
    expect(mocks.api.get).not.toHaveBeenCalled();
  });

  it("hydrates logged-in state from /session when csrf cookie exists", async () => {
    mocks.getCookie.mockReturnValue("csrf-token");
    mocks.api.get.mockResolvedValueOnce({
      data: { username: "carol", balance: 123, isAdmin: true },
    });

    const { result } = renderHook(() => useAuthState(), { wrapper: AuthProvider });

    await waitFor(() => {
      expect(result.current.loggedIn).toBe(true);
    });

    expect(mocks.api.get).toHaveBeenCalledWith("/session");
    expect(result.current.username).toBe("carol");
    expect(result.current.balance).toBe(123);
    expect(result.current.isAdmin).toBe(true);
    expect(result.current.csrfToken).toBe("csrf-token");
  });

  it("marks session checked on 401/404 session response", async () => {
    mocks.getCookie.mockReturnValue("csrf-token");
    mocks.api.get.mockRejectedValueOnce({ response: { status: 401 } });

    const { result } = renderHook(() => useAuthState(), { wrapper: AuthProvider });

    await waitFor(() => {
      expect(result.current.isSessionChecked).toBe(true);
    });

    expect(result.current.loggedIn).toBe(false);
  });

  it("injects csrf token for mutating requests and ejects interceptor on unmount", () => {
    mocks.getCookie.mockReturnValue("cookie-token");

    const { unmount } = renderHook(() => useAuthState(), { wrapper: AuthProvider });

    expect(mocks.api.interceptors.request.use).toHaveBeenCalledTimes(1);
    const requestInterceptor = mocks.api.interceptors.request.use.mock.calls[0][0];

    const postConfig = requestInterceptor({ method: "post", headers: {} });
    expect(postConfig.headers["X-CSRF-Token"]).toBe("cookie-token");

    const setHeader = vi.fn();
    const deleteConfig = requestInterceptor({
      method: "delete",
      headers: { set: setHeader },
    });
    expect(setHeader).toHaveBeenCalledWith("X-CSRF-Token", "cookie-token");
    expect(deleteConfig.headers.set).toBe(setHeader);

    const getConfig = requestInterceptor({ method: "get", headers: {} });
    expect(getConfig.headers["X-CSRF-Token"]).toBeUndefined();

    unmount();
    expect(mocks.api.interceptors.request.eject).toHaveBeenCalledWith(77);
  });

  it("throws when useAuthState is called outside AuthProvider", () => {
    expect(() => renderHook(() => useAuthState())).toThrow(
      "useAuthState must be used within an AuthProvider",
    );
  });

  it("throws when useAuthDispatch is called outside AuthProvider", () => {
    expect(() => renderHook(() => useAuthDispatch())).toThrow(
      "useAuthDispatch must be used within an AuthProvider",
    );
  });
});
