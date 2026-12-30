import { it, expect, describe } from 'vitest';
import { render, screen } from '@testing-library/react';

import { Kbd } from './Kbd';

describe('Kbd', () => {
  it('renders the default keycap class and merges layout classes', () => {
    render(<Kbd className="ml-auto">Ctrl K</Kbd>);
    const el = screen.getByText('Ctrl K');

    expect(el.tagName).toBe('KBD');
    expect(el.className).toBe('cl-kbd ml-auto');
  });

  it('preserves exact inverse font sizes', () => {
    render(
      <>
        <Kbd variant="inverse">Enter</Kbd>
        <Kbd variant="inverseCompact">Ctrl</Kbd>
      </>,
    );

    expect(screen.getByText('Enter').className).toContain('text-[10.5px]');
    expect(screen.getByText('Ctrl').className).toContain('text-[10px]');
  });
});
