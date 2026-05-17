import { render, screen } from '@testing-library/react';
import { describe, it, expect } from 'vitest';
import BalanceDisplay from './BalanceDisplay';
import { renderWithProviders } from '../test/renderWithProviders.jsx';

describe('BalanceDisplay', () => {
  it('shows balance when logged in', () => {
    renderWithProviders(<BalanceDisplay />, {
      withRouter: false,
      authState: { loggedIn: true, balance: 75 },
    });
    expect(screen.getByText('Stockpile')).toBeInTheDocument();
    expect(screen.getByText('🧇75')).toBeInTheDocument();
  });

  it('hides when logged out', () => {
    renderWithProviders(<BalanceDisplay />, { withRouter: false });
    expect(screen.queryByText('Stockpile')).toBeNull();
  });
});
