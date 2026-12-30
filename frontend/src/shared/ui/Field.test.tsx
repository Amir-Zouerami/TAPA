import { it, expect, describe } from 'vitest';
import { render, screen } from '@testing-library/react';

import { FieldHint, FieldError, FieldLabel } from './Field';

describe('Field helpers', () => {
  it('renders settings and heading label variants', () => {
    render(
      <>
        <FieldLabel htmlFor="a">Name</FieldLabel>
        <FieldLabel variant="heading" htmlFor="b">
          Headers
        </FieldLabel>
        <FieldHint>Shown on the sidebar.</FieldHint>
        <FieldError>Required.</FieldError>
      </>,
    );

    expect(screen.getByText('Name').className).toContain('text-[12.5px]');
    expect(screen.getByText('Headers').className).toContain('uppercase');
    expect(screen.getByText('Shown on the sidebar.').className).toContain('text-subtle');
    expect(screen.getByRole('alert').textContent).toBe('Required.');
  });
});
