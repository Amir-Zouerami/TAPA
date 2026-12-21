import { it, expect, describe } from 'vitest';

import {
  parseDotEnv,
  mergeDotEnv,
  isKeychainRow,
  splitKeychainRows,
  replaceKeychainRow,
  KEYCHAIN_PLACEHOLDER,
} from './envLogic';

const secret = {
  id: 's1',
  key: 'API_KEY',
  value: KEYCHAIN_PLACEHOLDER,
  enabled: true,
  isSecret: true,
};
const plain = { id: 'p1', key: 'HOST', value: 'x', enabled: true };

describe('keychain rows', () => {
  it('detects and splits placeholder rows', () => {
    expect(isKeychainRow(secret)).toBe(true);
    expect(isKeychainRow(plain)).toBe(false);
    expect(splitKeychainRows([secret, plain])).toEqual({
      keychain: [secret],
      editable: [plain],
    });
  });

  it('replace clears the placeholder instead of appending', () => {
    const [row] = replaceKeychainRow([secret], 's1');

    expect(row?.value).toBe('');
    expect(row?.isSecret).toBe(true);
  });
});

describe('dotenv', () => {
  it('parses comments, export and quotes', () => {
    expect(
      parseDotEnv('# c\nexport A=1\nB="two words"\nC=\'x\'\nbad\n=no'),
    ).toEqual([
      { key: 'A', value: '1' },
      { key: 'B', value: 'two words' },
      { key: 'C', value: 'x' },
    ]);
  });

  it('merges by key and appends unknown keys', () => {
    const merged = mergeDotEnv(
      [plain],
      [
        { key: 'HOST', value: 'y' },
        { key: 'NEW', value: 'z' },
      ],
      () => 'n1',
    );

    expect(merged).toHaveLength(2);
    expect(merged[0]?.value).toBe('y');
    expect(merged[1]?.id).toBe('n1');
  });
});
