import { describe, it, expect, afterEach, vi } from "vitest";
import { render, screen, fireEvent } from "@testing-library/react";
import { MemoryRouter, useLocation } from "react-router-dom";

let logoAssetMock;

vi.mock("../assets/auzzywaffles-logo.png", () => ({
  get default() {
    return logoAssetMock;
  },
}));

async function loadLogo() {
  vi.resetModules();
  const module = await import("./Logo.jsx");
  return module.default;
}

afterEach(() => {
  logoAssetMock = undefined;
});

function LocationDisplay() {
  const location = useLocation();
  return <output data-testid="location">{location.pathname}</output>;
}

describe("Logo", () => {
  it("renders the image logo and navigates home when clicked", async () => {
    logoAssetMock = "mock-logo-path.png";
    const Logo = await loadLogo();

    render(
      <MemoryRouter initialEntries={["/credits"]}>
        <Logo />
        <LocationDisplay />
      </MemoryRouter>,
    );

    const link = screen.getByRole("link", { name: /auzzywaffles home/i });
    const image = screen.getByRole("img", { name: /auzzywaffles logo/i });

    expect(image).toBeInTheDocument();
    expect(image.getAttribute("src")).toBe("mock-logo-path.png");

    fireEvent.click(link);

    expect(screen.getByTestId("location")).toHaveTextContent("/");
  });

  it("renders the text fallback when the logo asset is not a string", async () => {
    logoAssetMock = { src: "non-string-logo" };
    const Logo = await loadLogo();

    render(
      <MemoryRouter>
        <Logo />
        <LocationDisplay />
      </MemoryRouter>,
    );

    const link = screen.getByRole("link", { name: /auzzywaffles home/i });
    expect(link).toBeInTheDocument();
    expect(screen.queryByRole("img", { name: /auzzywaffles logo/i })).toBeNull();

    const fallbackText = screen.getByText("AuzzyWaffles");
    expect(fallbackText).toBeInTheDocument();
    expect(fallbackText).toHaveClass("appLogoText");

    expect(screen.getByTestId("location")).toHaveTextContent("/");
  });
});
