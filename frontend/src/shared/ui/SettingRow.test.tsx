import { it, expect, describe } from 'vitest';
import { render, screen } from '@testing-library/react';

import { SettingRow } from './SettingRow';

describe('SettingRow', () => {
  it('renders label, control, and optional hint', () => {
    render(
      <SettingRow label="Timeout" hint="Milliseconds">
        <input aria-label="Timeout" defaultValue="30000" />
      </SettingRow>,
    );

    expect(screen.getByText('Timeout').className).toContain('text-[12.5px]');
    expect(screen.getByText('Milliseconds').className).toContain('text-subtle');
    expect(screen.getByLabelText('Timeout')).toBeTruthy();
  });
});
