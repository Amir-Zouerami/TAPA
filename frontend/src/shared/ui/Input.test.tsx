import { createRef } from 'react';
import { it, expect, describe } from 'vitest';
import { render, screen } from '@testing-library/react';

import { Input } from './Input';

describe('Input', () => {
  it('renders field variant at 38px with optional mono and forwarded ref', () => {
    const ref = createRef<HTMLInputElement>();

    render(<Input ref={ref} mono aria-label="Base URL" defaultValue="https://a.test" />);
    const el = screen.getByLabelText('Base URL');

    expect(el.className).toContain('h-[38px]');
    expect(el.className).toContain('font-mono');
    expect(ref.current).toBe(el);
  });

  it('keeps workbench, compact, and control variants distinct', () => {
    render(
      <>
        <Input variant="workbench" aria-label="Workbench" />
        <Input variant="compact" aria-label="Compact" />
        <Input variant="control" aria-label="Control" />
      </>,
    );

    expect(screen.getByLabelText('Workbench').className).toContain('bg-sunken');
    expect(screen.getByLabelText('Compact').className).toContain('bg-canvas');
    expect(screen.getByLabelText('Control').className).toContain('bg-surface');
  });
});
