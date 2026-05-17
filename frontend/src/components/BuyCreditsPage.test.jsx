import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

const { authState, redirectToCheckout } = vi.hoisted(() => ({
  authState: { loggedIn: false },
  redirectToCheckout: vi.fn(),
}));

vi.mock('../context/AuthContext.jsx', () => ({
  useAuthState: () => authState,
}));

vi.mock('./HeaderAuthButtons.jsx', () => ({
  default: () => <div data-testid="header-auth-buttons" />,
}));

vi.mock('./Logo.jsx', () => ({
  default: () => <div data-testid="logo" />,
}));

vi.mock('../api.js', () => ({
  default: { post: vi.fn() },
}));

vi.mock('@stripe/stripe-js', () => ({
  loadStripe: () => Promise.resolve({ redirectToCheckout }),
}));

vi.mock('@stripe/react-stripe-js', () => ({
  Elements: ({ children }) => children,
}));

import api from '../api.js';
import BuyCreditsPage from './BuyCreditsPage';

beforeEach(() => {
  authState.loggedIn = false;
  api.post.mockReset();
  redirectToCheckout.mockReset();
});

afterEach(() => {
  vi.clearAllMocks();
});

describe('BuyCreditsPage', () => {
  it('renders the single purchase option', () => {
    render(<BuyCreditsPage />);
    expect(
      screen.getByRole('link', { name: /support@auzzywaffles\.com/i })
    ).toBeInTheDocument();
    expect(screen.getByText('Boost your Stockpile')).toBeInTheDocument();
    expect(screen.getByText("Can't wait for the next bonus? Jump back into the action with a refreshed stockpile.")).toBeInTheDocument();
    expect(screen.getByText('🧇1,000')).toBeInTheDocument();
    expect(screen.getByText('$0.99')).toBeInTheDocument();
    expect(screen.queryByText('3,000 credits')).not.toBeInTheDocument();
    expect(screen.queryByText('$1.99')).not.toBeInTheDocument();
    expect(screen.queryByText('10,000 credits')).not.toBeInTheDocument();
    expect(screen.queryByText('$4.99')).not.toBeInTheDocument();
    expect(screen.queryByText('25,000 credits')).not.toBeInTheDocument();
    expect(screen.queryByText('$9.99')).not.toBeInTheDocument();
    expect(screen.queryByText('100,000 credits')).not.toBeInTheDocument();
    expect(screen.queryByText('$19.99')).not.toBeInTheDocument();
    expect(screen.queryByText('1,000,000 credits')).not.toBeInTheDocument();
    expect(screen.queryByText('$99.99')).not.toBeInTheDocument();
  });

  it('calls onBack when Home is clicked', () => {
    const onBack = vi.fn();
    render(<BuyCreditsPage onBack={onBack} />);
    fireEvent.click(screen.getByRole('button', { name: /home/i }));
    expect(onBack).toHaveBeenCalled();
  });

  it('alerts when purchasing while logged out', () => {
    const alertSpy = vi.spyOn(window, 'alert').mockImplementation(() => {});

    render(<BuyCreditsPage />);
    fireEvent.click(screen.getByRole('button', { name: /purchase/i }));

    expect(alertSpy).toHaveBeenCalledWith('You must log in to purchase.');
    expect(api.post).not.toHaveBeenCalled();
    expect(redirectToCheckout).not.toHaveBeenCalled();

    alertSpy.mockRestore();
  });

  it('redirects to Stripe when sessionId is returned', async () => {
    authState.loggedIn = true;
    api.post.mockResolvedValueOnce({ data: { sessionId: 'sess_123' } });

    render(<BuyCreditsPage />);
    const button = screen.getByRole('button', { name: /purchase/i });
    fireEvent.click(button);

    await waitFor(() => {
      expect(api.post).toHaveBeenCalledWith('/create-checkout-session', { credits: 1000 });
      expect(redirectToCheckout).toHaveBeenCalledWith({ sessionId: 'sess_123' });
    });
  });

  it('navigates to provided url when returned from api', async () => {
    authState.loggedIn = true;
    api.post.mockResolvedValueOnce({ data: { url: 'https://example.com' } });

    const originalLocation = window.location;
    delete window.location;
    window.location = { href: '' };

    render(<BuyCreditsPage />);
    fireEvent.click(screen.getByRole('button', { name: /purchase/i }));

    await waitFor(() => {
      expect(window.location.href).toBe('https://example.com');
    });
    expect(redirectToCheckout).not.toHaveBeenCalled();

    window.location = originalLocation;
  });
});
