import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import { describe, it, expect, vi, beforeEach } from "vitest";
import { MemoryRouter, useLocation } from "react-router-dom";

const authState = { loggedIn: false };

vi.mock("./context/AuthContext.jsx", () => ({
  useAuthState: () => authState,
}));

import TwitchAuthPage from "./TwitchAuthPage.jsx";
import { API_BASE_URL } from "./config";

beforeEach(() => {
  authState.loggedIn = false;
});

function LocationDisplay() {
  const location = useLocation();
  return <output data-testid="location">{location.pathname}</output>;
}

describe("TwitchAuthPage", () => {
  it("renders the login heading, actions, and brand image", () => {
    render(
      <MemoryRouter initialEntries={["/login"]}>
        <TwitchAuthPage />
        <LocationDisplay />
      </MemoryRouter>,
    );

    expect(screen.getByRole("heading", { name: /continue with twitch/i })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /continue with twitch/i })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /back/i })).toBeInTheDocument();
    expect(screen.getByAltText(/auzzywaffles/i)).toBeInTheDocument();
  });

  it("redirects home when already logged in", async () => {
    authState.loggedIn = true;

    render(
      <MemoryRouter initialEntries={["/login"]}>
        <TwitchAuthPage />
        <LocationDisplay />
      </MemoryRouter>,
    );

    await waitFor(() => {
      expect(screen.getByTestId("location")).toHaveTextContent("/");
    });
  });

  it("starts Twitch auth and supports back navigation", () => {
    const originalLocation = window.location;
    delete window.location;
    window.location = { href: "" };

    render(
      <MemoryRouter initialEntries={["/login"]}>
        <TwitchAuthPage />
        <LocationDisplay />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole("button", { name: /continue with twitch/i }));
    expect(window.location.href).toBe(`${API_BASE_URL}/auth/twitch/start`);

    fireEvent.click(screen.getByRole("button", { name: /back/i }));
    expect(screen.getByTestId("location")).toHaveTextContent("/");

    window.location = originalLocation;
  });
});
