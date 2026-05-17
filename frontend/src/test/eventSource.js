import { vi } from "vitest";

const originalEventSource = globalThis.EventSource;
let sources = [];

export class MockEventSource {
  constructor(url, opts) {
    this.url = url;
    this.opts = opts;
    this.onopen = null;
    this.onmessage = null;
    this.onerror = null;
    this.close = vi.fn();
    this.listeners = new Map();
    this.addEventListener = vi.fn((event, handler) => {
      this.listeners.set(event, handler);
    });
    this.removeEventListener = vi.fn((event) => {
      this.listeners.delete(event);
    });
  }
}

export const installMockEventSource = () => {
  sources = [];
  globalThis.EventSource = vi.fn(function EventSource(url, opts) {
    const instance = new MockEventSource(url, opts);
    sources.push(instance);
    return instance;
  });
  return globalThis.EventSource;
};

export const resetMockEventSource = () => {
  globalThis.EventSource = originalEventSource;
  sources = [];
};

export const getEventSourceInstances = () => sources;

export const getLastEventSource = () => sources.at(-1);
