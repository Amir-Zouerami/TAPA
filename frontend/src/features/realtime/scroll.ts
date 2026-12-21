/**
 * True when a scroll container is within `threshold` px of its bottom, i.e.
 * the user is following the tail rather than reading older rows.
 */
export function isNearBottom(
  scrollTop: number,
  clientHeight: number,
  scrollHeight: number,
  threshold = 48,
): boolean {
  return scrollHeight - (scrollTop + clientHeight) <= threshold;
}
