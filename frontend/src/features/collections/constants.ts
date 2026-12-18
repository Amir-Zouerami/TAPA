/** Id of the collection the app seeds on first launch. */
export const STARTER_COLLECTION_ID = 'col-starter';

/**
 * Reveals row actions on hover, keyboard focus and touch devices while keeping
 * them in the tab order (display:none would remove them from it).
 */
export const ROW_ACTION_REVEAL =
  'opacity-0 group-hover:opacity-100 group-focus-within:opacity-100 focus-visible:opacity-100 [@media(hover:none)]:opacity-100';

/** Shared look of the small icon buttons shown on tree rows. */
export const ROW_ACTION_BUTTON =
  'inline-flex rounded p-1 text-subtle hover:text-ink focus-visible:outline-2 focus-visible:outline-accent';

/** Methods that never change server state, so running them needs no warning. */
export const SAFE_METHODS: readonly string[] = [
  'GET',
  'QUERY',
  'HEAD',
  'OPTIONS',
];
