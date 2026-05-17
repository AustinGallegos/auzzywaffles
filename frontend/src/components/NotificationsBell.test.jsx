import { render, screen, fireEvent, within } from "@testing-library/react";
import { beforeEach, afterEach, describe, expect, it, vi } from "vitest";
import { MemoryRouter } from "react-router-dom";

import api, { resetApiMock } from "../test/apiMock.js";
import NotificationsBell from "./NotificationsBell.jsx";

vi.mock("../hooks/useNotifications.js", () => ({
  default: vi.fn(),
}));

import useNotifications from "../hooks/useNotifications.js";

const baseNotification = {
  event_id: 44,
  bet_ids: [9],
  result: "win",
  net_amount: 1200,
  seen: false,
  created_at: "2024-01-01T00:00:00.000Z",
  updated_at: "2024-01-01T00:10:00.000Z",
  side: "East",
  event: {
    name: "Grand Final",
    sport: "nba",
    end_time: "2024-01-01T02:00:00.000Z",
    side_a: "East",
    side_b: "West",
  },
};

const setup = (props = { loggedIn: true }) =>
  render(
    <MemoryRouter initialEntries={["/"]}>
      <NotificationsBell {...props} />
    </MemoryRouter>,
  );

beforeEach(() => {
  useNotifications.mockReturnValue({
    items: [baseNotification],
    hasUnread: true,
    error: null,
  });
});

afterEach(() => {
  resetApiMock();
  useNotifications.mockReset();
});

describe("NotificationsBell", () => {
  it("shows notifications when opened", () => {
    setup();

    const toggle = screen.getByRole("button", { name: /notifications/i });
    fireEvent.click(toggle);

    const dropdown = screen.getByRole("dialog", { name: /notifications list/i });
    expect(within(dropdown).getByText("Grand Final")).toBeInTheDocument();
    expect(within(dropdown).getByText("Win · +🧇1200")).toBeInTheDocument();
  });

  it("supports loss, refund, and default result labels", () => {
    useNotifications.mockReturnValue({
      items: [
        { ...baseNotification, event_id: 1, result: "loss", net_amount: 500, updated_at: "a" },
        { ...baseNotification, event_id: 2, result: "refund", net_amount: 250, updated_at: "b" },
        { ...baseNotification, event_id: 3, result: "other", net_amount: 0, updated_at: "c" },
      ],
      hasUnread: true,
      error: null,
    });

    setup();
    fireEvent.click(screen.getByRole("button", { name: /notifications/i }));

    expect(screen.getByText("Loss · -🧇500")).toBeInTheDocument();
    expect(screen.getByText("Draw · 🧇250")).toBeInTheDocument();
    expect(screen.getByText("Update")).toBeInTheDocument();
  });

  it("dismisses notifications with bet ids", async () => {
    api.post.mockResolvedValue({});
    setup();

    fireEvent.click(screen.getByRole("button", { name: /notifications/i }));

    const dropdown = screen.getByRole("dialog", { name: /notifications list/i });
    const dismissButton = within(dropdown).getByRole("button", { name: /dismiss notification/i });
    fireEvent.click(dismissButton);

    expect(api.post).toHaveBeenCalledWith("/notifications/44/dismiss", { bet_ids: [9] });
  });

  it("does not call dismiss api when notification has no bet ids", () => {
    useNotifications.mockReturnValue({
      items: [{ ...baseNotification, bet_ids: [], updated_at: "z" }],
      hasUnread: true,
      error: null,
    });
    setup();

    fireEvent.click(screen.getByRole("button", { name: /notifications/i }));
    fireEvent.click(screen.getByRole("button", { name: /dismiss notification/i }));

    expect(api.post).not.toHaveBeenCalled();
  });

  it("closes dropdown on escape and outside click", () => {
    setup();

    fireEvent.click(screen.getByRole("button", { name: /notifications/i }));
    expect(screen.getByRole("dialog", { name: /notifications list/i })).toBeInTheDocument();

    fireEvent.keyDown(document, { key: "Escape" });
    expect(screen.queryByRole("dialog", { name: /notifications list/i })).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: /notifications/i }));
    expect(screen.getByRole("dialog", { name: /notifications list/i })).toBeInTheDocument();

    fireEvent.mouseDown(document.body);
    expect(screen.queryByRole("dialog", { name: /notifications list/i })).toBeNull();
  });

  it("shows an error message when the hook reports an error", () => {
    useNotifications.mockReturnValue({ items: [], hasUnread: false, error: new Error("boom") });
    setup();

    fireEvent.click(screen.getByRole("button", { name: /notifications/i }));
    expect(screen.getByText(/failed to load notifications/i)).toBeInTheDocument();
  });
});
