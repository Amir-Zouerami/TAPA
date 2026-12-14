/**
 * The type of `Tapa.response.json()` for the request being edited. The editor reads it from here:
 * the script editors live in a lazily loaded chunk, so the active request announces its type
 * through this small module instead of importing the editor.
 */
export const DEFAULT_RESPONSE_BODY_TYPE = 'type TapaResponseBody = any;';

let current = DEFAULT_RESPONSE_BODY_TYPE;
const listeners = new Set<(text: string) => void>();

export function setResponseBodyType(text: string | null): void {
  const next = text ?? DEFAULT_RESPONSE_BODY_TYPE;

  if (next === current) return;

  current = next;
  listeners.forEach((fn) => {
    fn(next);
  });
}

export function getResponseBodyType(): string {
  return current;
}

/** Calls `fn` on every change; returns the way to stop listening. */
export function subscribeResponseBodyType(fn: (text: string) => void): () => void {
  listeners.add(fn);

  return () => {
    listeners.delete(fn);
  };
}
