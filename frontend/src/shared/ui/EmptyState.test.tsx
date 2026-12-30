import { it, expect, describe } from 'vitest';
import { render, screen } from '@testing-library/react';

import { EmptyState } from './EmptyState';

describe('EmptyState', () => {
  it('renders prose as a paragraph with exact muted text classes', () => {
    render(
      <EmptyState variant="prose" className="mt-4">
        Nothing here.
      </EmptyState>,
    );
    const el = screen.getByText('Nothing here.');

    expect(el.tagName).toBe('P');
    expect(el.className).toBe('mt-4 text-[12.5px] text-muted');
  });

  it('renders centered stack variant as a div', () => {
    render(<EmptyState variant="centeredStack">Empty list</EmptyState>);
    const el = screen.getByText('Empty list');

    expect(el.tagName).toBe('DIV');
    expect(el.className).toContain('flex-col items-center');
  });
});
