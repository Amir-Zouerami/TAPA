import { it, expect, describe } from 'vitest';
import { render, screen } from '@testing-library/react';

import { SectionCard } from './SectionCard';

describe('SectionCard', () => {
  it('supports default, padded, and flat variants', () => {
    render(
      <>
        <SectionCard>Default</SectionCard>
        <SectionCard as="section" variant="padded">
          Padded
        </SectionCard>
        <SectionCard as="section" variant="flat">
          Flat
        </SectionCard>
      </>,
    );

    expect(screen.getByText('Default').className).toBe(
      'rounded-lg border border-line bg-surface',
    );
    expect(screen.getByText('Padded').tagName).toBe('SECTION');
    expect(screen.getByText('Padded').className).toBe(
      'rounded-lg border border-line bg-surface p-4',
    );
    expect(screen.getByText('Flat').className).toBe('py-3');
  });
});
