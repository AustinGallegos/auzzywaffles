import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import HeaderAuthButtons from './HeaderAuthButtons';
import api from '../api.js';
import { useAuthState, useAuthDispatch } from '../context/AuthContext.jsx';

vi.mock('../context/AuthContext.jsx', () => ({
  useAuthState: vi.fn(),
  useAuthDispatch: vi.fn(),
}));

vi.mock('./BalanceDisplay.jsx', () => ({
  default: () => <div data-testid="balance-display" />,
}));

vi.mock('./NotificationsBell.jsx', () => ({
  default: () => <div data-testid="notifications-bell" />,
}));

vi.mock('../api.js', () => ({
  default: {
    post: vi.fn(() => Promise.resolve()),
  },
}));

const mockNavigate = vi.fn();

vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual('react-router-dom');
  return {
    ...actual,
    useNavigate: () => mockNavigate,
  };
});

describe('HeaderAuthButtons', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockNavigate.mockClear();
    useAuthDispatch.mockReturnValue(vi.fn());
  });
  it('renders twitch login button when logged out', () => {
    useAuthState.mockReturnValue({ loggedIn: false });

    render(<HeaderAuthButtons />);

    const loginButton = screen.getByRole('button', { name: 'Continue with Twitch' });
    expect(loginButton).toBeInTheDocument();

    fireEvent.click(loginButton);
    expect(mockNavigate).toHaveBeenCalledWith('/login');
  });

  it('renders signed-in state and logs out when clicked', async () => {
    const mockDispatch = vi.fn();
    useAuthDispatch.mockReturnValue(mockDispatch);
    useAuthState.mockReturnValue({ loggedIn: true, username: 'Dana' });

    render(<HeaderAuthButtons />);

    expect(
      screen.getByText((_, element) => element?.textContent === 'Signed in as Dana'),
    ).toBeInTheDocument();
    expect(screen.getByTestId('balance-display')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Profile' })).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: 'Logout' }));

    await waitFor(() => {
      expect(api.post).toHaveBeenCalledWith('/logout');
      expect(mockDispatch).toHaveBeenCalledWith({ type: 'LOGOUT' });
      expect(mockNavigate).toHaveBeenCalledWith('/', { replace: true });
    });
  });

  it('uses provided onLogout handler when supplied', async () => {
    const onLogout = vi.fn(() => Promise.resolve());

    useAuthState.mockReturnValue({ loggedIn: true, username: 'Player' });
    useAuthDispatch.mockReturnValue(vi.fn());

    render(<HeaderAuthButtons onLogout={onLogout} />);

    fireEvent.click(screen.getByRole('button', { name: 'Logout' }));

    await waitFor(() => {
      expect(onLogout).toHaveBeenCalledTimes(1);
    });

    expect(api.post).not.toHaveBeenCalled();
  });

  it('shows logout error when logout request fails', async () => {
    useAuthState.mockReturnValue({ loggedIn: true, username: 'Dana' });
    useAuthDispatch.mockReturnValue(vi.fn());
    api.post.mockRejectedValueOnce({
      response: { data: { error: 'Logout failed' } },
    });

    const errorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

    render(<HeaderAuthButtons />);
    fireEvent.click(screen.getByRole('button', { name: 'Logout' }));

    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent('Logout failed');
    });

    expect(mockNavigate).not.toHaveBeenCalledWith('/', { replace: true });
    errorSpy.mockRestore();
  });
});
