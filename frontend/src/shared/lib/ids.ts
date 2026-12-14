/**
 * Generates a collision-resistant identifier with a readable prefix
 * (`req-`, `exec-`, `kv-`...). Uses 16 hex characters (64 bits) rather than a
 * truncated 32-bit slice because these ids are persisted and upserted by key.
 */
export function newId(prefix: string): string {
  const entropy = crypto.randomUUID().replaceAll('-', '').slice(0, 16);

  return `${prefix}-${entropy}`;
}
