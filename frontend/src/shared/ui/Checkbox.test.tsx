import { it, expect, describe } from 'vitest';
import { render, screen } from '@testing-library/react';

import { Checkbox } from './Checkbox';

describe('Checkbox', () => {
  it('supports default, sized, and native variants', () => {
    render(
      <>
        <Checkbox aria-label="Default" />
        <Checkbox variant="sized" aria-label="Sized" />
        <Checkbox variant="native" aria-label="Native" />
      </>,
    );

    expect(screen.getByLabelText('Default').className).toBe('accent-accent');
    expect(screen.getByLabelText('Sized').className).toBe('h-4 w-4 accent-accent');
    expect(screen.getByLabelText('Native').className).toBe('');
  });
});
