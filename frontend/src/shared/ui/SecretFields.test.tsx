import { it, vi, expect, describe } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';

import { isKeychainValue, KEYCHAIN_PLACEHOLDER } from '@/shared/lib/secrets';

import { SecretInput } from './SecretInput';
import { KeyValueTable } from './KeyValueTable';

describe('keychain placeholder handling', () => {
  it('recognises only the exact placeholder', () => {
    expect(isKeychainValue(KEYCHAIN_PLACEHOLDER)).toBe(true);
    expect(isKeychainValue(`${KEYCHAIN_PLACEHOLDER}x`)).toBe(false);
    expect(isKeychainValue('')).toBe(false);
    expect(isKeychainValue(undefined)).toBe(false);
  });

  it('SecretInput locks a stored credential and only offers Replace', () => {
    const onChange = vi.fn();
    render(
      <SecretInput
        value={KEYCHAIN_PLACEHOLDER}
        onChange={onChange}
        ariaLabel="Bearer token"
      />,
    );

    // No text box exists, so keystrokes can never append to the placeholder.
    expect(screen.queryByLabelText('Bearer token')).toBeNull();
    expect(screen.getByText('Stored in keychain')).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: /replace stored/i }));
    expect(onChange).toHaveBeenCalledWith('');
  });

  it('SecretInput stays an ordinary masked field for a new value', () => {
    const onChange = vi.fn();
    render(
      <SecretInput value="" onChange={onChange} ariaLabel="Bearer token" />,
    );

    fireEvent.change(screen.getByLabelText('Bearer token'), {
      target: { value: 'abc' },
    });
    expect(onChange).toHaveBeenCalledWith('abc');
  });

  it('KeyValueTable locks keychain-backed secret rows', () => {
    const onChange = vi.fn();
    render(
      <KeyValueTable
        rows={[
          {
            id: 'r1',
            key: 'X-Api-Key',
            value: KEYCHAIN_PLACEHOLDER,
            enabled: true,
            isSecret: true,
          },
        ]}
        onChange={onChange}
        allowSecretToggle
      />,
    );

    expect(screen.getByText('Stored in keychain')).toBeTruthy();

    fireEvent.click(
      screen.getByRole('button', {
        name: /replace stored value of X-Api-Key/i,
      }),
    );
    expect(onChange).toHaveBeenCalledWith([
      expect.objectContaining({ id: 'r1', value: '', isSecret: true }),
    ]);
  });
});
