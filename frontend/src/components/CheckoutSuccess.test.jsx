import { render, screen } from '@testing-library/react';
import { describe, it, expect, vi } from 'vitest';

vi.mock('./Logo.jsx', () => ({
  default: vi.fn(() => <div data-testid="logo" />),
}));

vi.mock('./HeaderAuthButtons.jsx', () => ({
  default: () => <div data-testid="header-auth-buttons" />,
}));

import CheckoutSuccess from './CheckoutSuccess.jsx';
import Logo from './Logo.jsx';

describe('CheckoutSuccess', () => {
  it('shows confirmation copy and renders the logo', () => {
    render(<CheckoutSuccess />);

    expect(
      screen.getByRole('link', { name: /support@auzzywaffles\.com/i })
    ).toBeInTheDocument();

    expect(
      screen.getByRole('heading', { level: 1, name: /purchase successful/i })
    ).toBeInTheDocument();
    expect(
      screen.getByText(
        'Thank you for your purchase! Your refreshed stockpile will be available shortly.'
      )
    ).toBeInTheDocument();
    expect(Logo).toHaveBeenCalledTimes(1);
  });
});
