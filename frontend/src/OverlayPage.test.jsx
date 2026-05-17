import { act, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import OverlayPage from "./OverlayPage.jsx";
import { API_BASE_URL } from "./config";
import { clearStreamReconnecting } from "./utils/liveStreams";
import { getEventSourceInstances, installMockEventSource, resetMockEventSource } from "./test/eventSource.js";
import { renderWithProviders } from "./test/renderWithProviders.jsx";

function renderOverlay() {
  return renderWithProviders(<OverlayPage />);
}

describe("OverlayPage", () => {
  const getFeaturedSource = () =>
    getEventSourceInstances().find((instance) => instance.url === `${API_BASE_URL}/featured-event`);

  beforeEach(() => {
    installMockEventSource();
  });

  afterEach(() => {
    resetMockEventSource();
    clearStreamReconnecting("featured-event");
    document.body.className = "";
  });

  it("renders active event details on a transparent overlay page", async () => {
    renderOverlay();

    expect(screen.getByTestId("overlay-page")).toBeInTheDocument();
    expect(document.body).toHaveClass("overlayPageBody");

    act(() => {
      getFeaturedSource().onmessage({
        data: JSON.stringify({
          eventType: "active",
          event: {
            id: 11,
            event: "Alpha vs Beta",
            description: "Championship",
            endTime: Date.now() + 90_000,
            sideA: "Alpha",
            sideB: "Beta",
            pools: [
              { side: "Alpha", amount: 120 },
              { side: "Beta", amount: 180 },
            ],
          },
        }),
      });
    });

    expect(await screen.findByRole("heading", { name: "Alpha vs Beta" })).toBeInTheDocument();
    expect(screen.getByText(/ends in/i)).toBeInTheDocument();
    expect(screen.getByText(/multiplier: x2.50/i)).toBeInTheDocument();
    expect(screen.getByText(/multiplier: x1.67/i)).toBeInTheDocument();
  });

  it("renders previous event winner details", async () => {
    renderOverlay();

    act(() => {
      getFeaturedSource().onmessage({
        data: JSON.stringify({
          eventType: "previous",
          event: {
            id: 12,
            event: "Alpha vs Beta",
            description: "Final",
            endTime: Date.now() - 5_000,
            sideA: "Alpha",
            sideB: "Beta",
            winner: "Beta",
            pools: [
              { side: "Alpha", amount: 150 },
              { side: "Beta", amount: 250 },
            ],
          },
        }),
      });
    });

    expect(await screen.findByText(/winner:/i)).toBeInTheDocument();
    expect(screen.getByText("Winning Side")).toBeInTheDocument();
  });

  it("renders no visible card when there is no featured event", () => {
    renderOverlay();

    act(() => {
      getFeaturedSource().onmessage({
        data: JSON.stringify({
          eventType: null,
          event: null,
        }),
      });
    });

    expect(screen.getByTestId("overlay-page")).toBeEmptyDOMElement();
  });

  it("hides the card on malformed stream payloads", () => {
    const consoleSpy = vi.spyOn(console, "error").mockImplementation(() => {});
    renderOverlay();

    act(() => {
      getFeaturedSource().onmessage({
        data: "{not-json",
      });
    });

    expect(screen.getByTestId("overlay-page")).toBeEmptyDOMElement();
    consoleSpy.mockRestore();
  });
});
