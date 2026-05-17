import { fireEvent, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  default as api,
  mockGetErrorOnce,
  mockGetImplementation,
  mockGetOnce,
  resetApiMock,
} from "./test/apiMock.js";
import OverlayStandingsPage from "./OverlayStandingsPage.jsx";
import { renderWithProviders } from "./test/renderWithProviders.jsx";

function renderOverlayStandings() {
  return renderWithProviders(<OverlayStandingsPage />);
}

describe("OverlayStandingsPage", () => {
  afterEach(() => {
    resetApiMock();
    document.body.className = "";
  });

  beforeEach(() => {
    vi.useRealTimers();
  });

  it("renders standings leaders on a transparent overlay page", async () => {
    mockGetOnce({
      data: {
        title: "Current Standings",
        subtitle: "For Active Stream",
        leaders: [
          { username: "alice", profit: 1000 },
          { username: "bob", profit: 750 },
        ],
      },
    });

    renderOverlayStandings();

    expect(screen.getByTestId("overlay-standings-page")).toBeInTheDocument();
    expect(document.body).toHaveClass("overlayPageBody");
    expect(await screen.findByText("Current Standings")).toBeInTheDocument();
    expect(screen.getByText("alice")).toBeInTheDocument();
    expect(screen.getByText("+🧇1,000")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /refresh stream standings/i })).toBeInTheDocument();
  });

  it("renders empty overlay state", async () => {
    mockGetOnce({
      data: {
        title: "Previous Standings",
        subtitle: "From Previous Stream",
        leaders: [],
      },
    });

    renderOverlayStandings();

    expect(await screen.findByText("No stream standings yet.")).toBeInTheDocument();
  });

  it("renders error overlay state", async () => {
    const consoleSpy = vi.spyOn(console, "error").mockImplementation(() => {});
    mockGetErrorOnce(new Error("boom"));

    renderOverlayStandings();

    expect(await screen.findByText("Unable to load stream standings.")).toBeInTheDocument();
    consoleSpy.mockRestore();
  });

  it("refreshes standings when the overlay button is clicked", async () => {
    const requests = [];
    mockGetImplementation(() =>
      new Promise((resolve) => {
        requests.push({ resolve });
      }),
    );

    renderOverlayStandings();

    await waitFor(() => expect(requests.length).toBe(1));

    requests[0].resolve({
      data: {
        title: "Current Standings",
        subtitle: "For Active Stream",
        leaders: [{ username: "alice", profit: 250 }],
      },
    });

    expect(await screen.findByText("alice")).toBeInTheDocument();

    const refreshButton = screen.getByRole("button", {
      name: /refresh stream standings/i,
    });

    fireEvent.click(refreshButton);

    await waitFor(() => expect(requests.length).toBe(2));
    expect(api.get).toHaveBeenNthCalledWith(2, "/stream-standings");
  });
});
