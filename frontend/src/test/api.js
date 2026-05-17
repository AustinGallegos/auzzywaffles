import { vi } from "vitest";

const get = vi.fn((url) => {
  if (url.startsWith("/profile") || url.startsWith("/session")) {
    return Promise.reject(new Error("not logged in"));
  }
  if (url.startsWith("/?sport=")) {
    return Promise.resolve({
      data: {
        id: 1,
        event: "Test Event",
        description: "desc",
        endTime: Date.now() + 60_000,
        sideA: "A",
        sideB: "B",
      },
    });
  }
  if (url.startsWith("/mybets")) {
    return Promise.resolve({ data: { bets: [] } });
  }
  return Promise.resolve({ data: {} });
});

const api = {
  get,
  post: vi.fn(),
  interceptors: {
    request: { use: vi.fn(() => 1), eject: vi.fn() },
    response: { use: vi.fn(), eject: vi.fn() },
  },
};

export default api;
