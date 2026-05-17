import { render, screen } from '@testing-library/react';
import { describe, it, expect } from 'vitest';

import SupportFooter from './SupportFooter.jsx';

describe('SupportFooter', () => {
  it('renders the support email link by default', () => {
    render(<SupportFooter />);

    const supportLink = screen.getByRole('link', { name: /support@auzzywaffles\.com/i });

    expect(supportLink).toBeInTheDocument();
    expect(supportLink).toHaveAttribute('href', 'mailto:support@auzzywaffles.com');
    expect(supportLink.closest('footer')).toHaveClass('supportFooter');
  });

  it('applies the dark tone modifier when requested', () => {
    render(<SupportFooter tone="dark" className="custom-class" />);

    const footer = screen.getByRole('contentinfo');

    expect(footer).toHaveClass('supportFooter');
    expect(footer).toHaveClass('supportFooter--dark');
    expect(footer).toHaveClass('custom-class');
    expect(
      screen.getByRole('link', { name: /support@auzzywaffles\.com/i })
    ).toHaveAttribute('href', 'mailto:support@auzzywaffles.com');
  });
});
