import { it, expect, describe } from 'vitest';
import { render, screen } from '@testing-library/react';

import { Textarea } from './Textarea';

describe('Textarea', () => {
  it('preserves all four textarea variants', () => {
    render(
      <>
        <Textarea variant="integration" aria-label="Integration" />
        <Textarea variant="compact" aria-label="Compact" />
        <Textarea variant="workbench" aria-label="Workbench" />
        <Textarea variant="env" aria-label="Env" />
      </>,
    );

    expect(screen.getByLabelText('Integration').className).toContain('rounded-md');
    expect(screen.getByLabelText('Compact').className).toContain('px-2.5 py-1.5');
    expect(screen.getByLabelText('Workbench').className).toContain('bg-sunken');
    expect(screen.getByLabelText('Env').className).toContain('bg-surface');
  });
});
