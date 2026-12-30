import { it, expect, describe } from 'vitest';
import { render, screen } from '@testing-library/react';

import { Toolbar } from './Toolbar';

describe('Toolbar', () => {
  it('renders a toolbar landmark with caller classes', () => {
    render(
      <Toolbar ariaLabel="Response actions" className="flex items-center gap-1">
        <button type="button">Copy</button>
      </Toolbar>,
    );

    const bar = screen.getByRole('toolbar', { name: 'Response actions' });

    expect(bar.className).toBe('flex items-center gap-1');
  });
});
