import { it, expect, describe } from 'vitest';
import { render, screen } from '@testing-library/react';

import { Banner } from './Banner';

describe('Banner', () => {
  it('renders tone classes, role, and density variants', () => {
    render(
      <Banner tone="danger" density="padded" role="alert" className="font-mono">
        Boom
      </Banner>,
    );
    const el = screen.getByRole('alert');

    expect(el.className).toContain('bg-danger-soft');
    expect(el.className).toContain('p-3');
    expect(el.className).toContain('font-mono');
  });

  it('supports compact and panel densities', () => {
    render(
      <>
        <Banner tone="warn" density="compact">
          Warn
        </Banner>
        <Banner tone="info" density="panel">
          Info
        </Banner>
      </>,
    );

    expect(screen.getByText('Warn').className).toContain('px-2.5 py-1.5');
    expect(screen.getByText('Info').className).toContain('rounded-lg border p-4 text-xs');
  });
});
