import type { KeyValue } from '@/shared/types/domain';
import { KEYCHAIN_PLACEHOLDER } from '@/shared/lib/secrets';

export { KEYCHAIN_PLACEHOLDER } from '@/shared/lib/secrets';

/** How long a revealed secret stays visible before it is hidden again. */
export const REVEAL_TIMEOUT_MS = 10_000;

/**
 * True for a secret whose real value lives in the OS keychain and is only
 * represented by the placeholder in the editor.
 */
export function isKeychainRow(row: KeyValue): boolean {
  return Boolean(row.isSecret) && row.value === KEYCHAIN_PLACEHOLDER;
}

/**
 * Splits variables into keychain-backed rows (shown read-only) and ordinary
 * rows (editable in the table), so typing can never append to the placeholder.
 */
export function splitKeychainRows(variables: KeyValue[]): {
  keychain: KeyValue[];
  editable: KeyValue[];
} {
  return {
    keychain: variables.filter(isKeychainRow),
    editable: variables.filter((v) => !isKeychainRow(v)),
  };
}

/** Replacing a keychain secret turns it into an empty editable secret row. */
export function replaceKeychainRow(
  variables: KeyValue[],
  rowId: string,
): KeyValue[] {
  return variables.map((v) =>
    v.id === rowId && isKeychainRow(v) ? { ...v, value: '' } : v,
  );
}

/**
 * Parses `.env` text into key/value pairs. Understands comments, `export `
 * prefixes and single or double quoted values; malformed lines are skipped.
 */
export function parseDotEnv(raw: string): { key: string; value: string }[] {
  const pairs: { key: string; value: string }[] = [];

  for (const rawLine of raw.split(/\r?\n/)) {
    const line = rawLine.trim();

    if (line === '' || line.startsWith('#')) continue;

    const withoutExport = line.replace(/^export\s+/, '');
    const eq = withoutExport.indexOf('=');

    if (eq <= 0) continue;

    const key = withoutExport.slice(0, eq).trim();
    let value = withoutExport.slice(eq + 1).trim();
    const quote = value[0];

    if (
      value.length >= 2 &&
      (quote === '"' || quote === "'") &&
      value.endsWith(quote)
    ) {
      value = value.slice(1, -1);
    }

    pairs.push({ key, value });
  }

  return pairs;
}

/**
 * Applies parsed `.env` pairs to a draft: existing variables with the same
 * key are overwritten (and made editable), unknown keys are appended.
 */
export function mergeDotEnv(
  variables: KeyValue[],
  pairs: { key: string; value: string }[],
  newId: () => string,
): KeyValue[] {
  const next = [...variables];

  for (const { key, value } of pairs) {
    const index = next.findIndex((v) => v.key === key);
    const existing = next[index];

    if (existing) {
      next[index] = { ...existing, value, enabled: true };
    } else {
      next.push({ id: newId(), key, value, enabled: true });
    }
  }

  return next;
}

/** Extracts a user-facing message from an unknown thrown value. */
export function errorMessage(err: unknown, fallback: string): string {
  return err instanceof Error ? err.message : fallback;
}
