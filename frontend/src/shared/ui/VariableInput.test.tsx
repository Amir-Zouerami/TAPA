import { useState } from 'react';
import { it, expect, describe, beforeEach } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';

import type { WorkspaceSnapshot } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { VariableInput } from './VariableInput';

function Harness({ initial = '' }: { initial?: string }) {
  const [value, setValue] = useState(initial);

  return (
    <VariableInput
      value={value}
      onValueChange={setValue}
      aria-label="field"
      collectionId="c1"
    />
  );
}

/** Types `text` as the user would: set the value and the caret together. */
function type(input: HTMLInputElement, text: string) {
  fireEvent.change(input, {
    target: {
      value: text,
      selectionStart: text.length,
      selectionEnd: text.length,
    },
  });
}

describe('VariableInput', () => {
  beforeEach(() => {
    useWorkspaceStore.setState({
      activeEnvId: 'dev',
      snapshot: {
        environments: [
          {
            id: 'dev',
            name: 'dev',
            variables: [
              { id: '1', key: 'baseUrl', value: 'x', enabled: true },
              { id: '2', key: 'token', value: 'y', enabled: true },
            ],
            updatedAt: '',
          },
        ],
        collections: [
          {
            id: 'c1',
            name: 'C',
            variables: [{ id: '3', key: 'apiKey', value: 'z', enabled: true }],
          },
        ],
      } as unknown as WorkspaceSnapshot,
    });
  });

  it('offers variables after typing {{ and inserts the chosen one with Enter', () => {
    render(<Harness />);

    const input = screen.getByLabelText<HTMLInputElement>('field');

    type(input, '{{ba');

    const options = screen.getAllByRole('option');

    expect(options.map((o) => o.textContent)).toEqual([
      expect.stringContaining('baseUrl'),
    ]);

    fireEvent.keyDown(input, { key: 'Enter' });

    expect(input.value).toBe('{{baseUrl}}');
    expect(screen.queryByRole('listbox')).toBeNull();
  });

  it('lists collection variables and built-ins, and moves with the arrow keys', () => {
    render(<Harness />);

    const input = screen.getByLabelText<HTMLInputElement>('field');

    type(input, 'https://{{');

    const names = screen.getAllByRole('option').map((o) => o.textContent);

    expect(names.some((n) => n.includes('apiKey'))).toBe(true);
    expect(names.some((n) => n.includes('$uuid'))).toBe(true);

    fireEvent.keyDown(input, { key: 'ArrowDown' });

    expect(
      screen.getAllByRole('option')[1]?.getAttribute('aria-selected'),
    ).toBe('true');
  });

  it('closes on Escape and leaves ordinary typing alone', () => {
    render(<Harness />);

    const input = screen.getByLabelText<HTMLInputElement>('field');

    type(input, '{{t');
    expect(screen.getByRole('listbox')).toBeTruthy();

    fireEvent.keyDown(input, { key: 'Escape' });
    expect(screen.queryByRole('listbox')).toBeNull();

    type(input, 'plain text');
    expect(screen.queryByRole('listbox')).toBeNull();
    expect(input.value).toBe('plain text');
  });

  it('inserts on mouse selection too', () => {
    render(<Harness />);

    const input = screen.getByLabelText<HTMLInputElement>('field');

    type(input, '{{to');
    fireEvent.mouseDown(screen.getByRole('option', { name: /token/ }));

    expect(input.value).toBe('{{token}}');
  });
});
