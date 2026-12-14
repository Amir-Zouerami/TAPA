/**
 * Escapes one object key or array index into a JSON-Pointer segment so that
 * `{"a.b": 1}` and `{"a": {"b": 1}}` can never share a node key.
 */
export function pointerSegment(segment: string): string {
  return segment.replaceAll('~', '~0').replaceAll('/', '~1');
}

const IDENTIFIER = /^[A-Za-z_$][\w$]*$/;

/**
 * Human-readable JSONPath-style accessor for copying (`$.a[0]["b.c"]`).
 */
export function displaySegment(
  parent: string,
  key: string,
  isIndex: boolean,
): string {
  if (isIndex) return `${parent}[${key}]`;

  return IDENTIFIER.test(key)
    ? `${parent}.${key}`
    : `${parent}[${JSON.stringify(key)}]`;
}
