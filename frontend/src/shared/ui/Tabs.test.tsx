import { it, expect, describe } from 'vitest';
import { render, screen } from '@testing-library/react';

import { Tab, TabList } from './Tabs';

describe('Tabs primitives', () => {
  it('renders tablist and selected/unselected tab roles and styles', () => {
    render(
      <TabList aria-label="Editor tabs" variant="underline">
        <Tab selected>Params</Tab>
        <Tab selected={false}>Headers</Tab>
      </TabList>,
    );

    expect(screen.getByRole('tablist', { name: 'Editor tabs' })).toBeTruthy();
    expect(screen.getByRole('tab', { name: 'Params' }).getAttribute('aria-selected')).toBe('true');
    expect(screen.getByRole('tab', { name: 'Headers' }).getAttribute('aria-selected')).toBe('false');
  });
});
