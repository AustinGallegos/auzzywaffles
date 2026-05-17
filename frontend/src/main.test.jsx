import { render, screen, cleanup, waitFor } from "@testing-library/react";
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";

const rootRenderSpy = vi.hoisted(() => ({
  createRoot: vi.fn(),
  render: vi.fn(),
}));

vi.mock("react-dom/client", () => ({
  createRoot: (el) => {
    rootRenderSpy.createRoot(el);
    return {
      render: (ui) => {
        rootRenderSpy.render(ui);
      },
    };
  },
}));

vi.mock("./SportsHome.jsx", () => ({
  default: () => <div>sports-home</div>,
}));
vi.mock("./CreditsPage.jsx", () => ({
  default: () => <div>credits-page</div>,
}));
vi.mock("./OverlayPage.jsx", () => ({
  default: () => <div>overlay-page</div>,
}));
vi.mock("./OverlayStandingsPage.jsx", () => ({
  default: () => <div>overlay-standings-page</div>,
}));
vi.mock("./components/CheckoutSuccess.jsx", () => ({
  default: () => <div>checkout-success</div>,
}));
vi.mock("./TwitchAuthPage.jsx", () => ({
  default: () => <div>twitch-auth-page</div>,
}));

async function bootAppAt(pathname) {
  vi.resetModules();
  cleanup();
  rootRenderSpy.createRoot.mockClear();
  rootRenderSpy.render.mockClear();

  window.history.pushState({}, "", pathname);

  document.body.innerHTML = '<div id="root"></div>';
  await import("./main.jsx");

  const renderedTree = rootRenderSpy.render.mock.calls[0][0];
  render(renderedTree);
}

describe("main route wiring", () => {
  beforeEach(() => {
    window.history.pushState({}, "", "/");
    document.body.innerHTML = "";
  });

  afterEach(() => {
    cleanup();
  });

  it("renders login route at /login", async () => {
    await bootAppAt("/login");
    expect(await screen.findByText("twitch-auth-page")).toBeInTheDocument();
  });

  it("renders overlay route at /overlay", async () => {
    await bootAppAt("/overlay");
    expect(await screen.findByText("overlay-page")).toBeInTheDocument();
  });

  it("renders credits route at /credits", async () => {
    await bootAppAt("/credits");
    expect(await screen.findByText("credits-page")).toBeInTheDocument();
  });

  it("renders checkout success route at /credits/success", async () => {
    await bootAppAt("/credits/success");
    expect(await screen.findByText("checkout-success")).toBeInTheDocument();
  });

  it("renders standings overlay route at /overlay/standings", async () => {
    await bootAppAt("/overlay/standings");
    expect(await screen.findByText("overlay-standings-page")).toBeInTheDocument();
  });

  it("falls back unknown routes to home", async () => {
    await bootAppAt("/unknown-path");

    await waitFor(() => {
      expect(screen.getByText("sports-home")).toBeInTheDocument();
      expect(window.location.pathname).toBe("/");
    });
  });
});
