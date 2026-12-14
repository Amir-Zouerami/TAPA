/** Extracts a user-presentable message from an unknown thrown value, with a fallback for empty ones. */
export function errorMessage(
  err: unknown,
  fallback = 'Unexpected error',
): string {
  return err instanceof Error && err.message ? err.message : fallback;
}
