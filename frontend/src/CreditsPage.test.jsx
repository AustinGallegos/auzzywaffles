import { render, screen, fireEvent } from "@testing-library/react";
import { describe, it, expect, vi } from "vitest";
import { MemoryRouter, useLocation } from "react-router-dom";

vi.mock("./components/BuyCreditsPage.jsx", () => ({
  default: ({ onBack }) => (
    <button type="button" onClick={onBack}>
      Back
    </button>
  ),
}));

import CreditsPage from "./CreditsPage.jsx";

function LocationDisplay() {
  const location = useLocation();
  return <output data-testid="location">{location.pathname}</output>;
}

describe("CreditsPage", () => {
  it("navigates to the provided origin when returning from the credits page", () => {
    render(
      <MemoryRouter initialEntries={[{ pathname: "/credits", state: { from: "/return-here" } }]}>
        <CreditsPage />
        <LocationDisplay />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole("button", { name: /back/i }));

    expect(screen.getByTestId("location")).toHaveTextContent("/return-here");
  });

  it("falls back to the home page when no origin is provided", () => {
    render(
      <MemoryRouter initialEntries={["/credits"]}>
        <CreditsPage />
        <LocationDisplay />
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole("button", { name: /back/i }));

    expect(screen.getByTestId("location")).toHaveTextContent("/");
  });
});
