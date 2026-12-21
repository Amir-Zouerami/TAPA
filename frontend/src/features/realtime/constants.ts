/**
 * Tunables for the realtime feature: poll cadences, numeric limits and
 * default ports. Kept in one place so panels and tests agree on them.
 */

export const STREAM_POLL_MS = 350;
export const MOCK_POLL_MS = 1000;
export const PROXY_POLL_MS = 900;

/** Consecutive poll failures tolerated before a poller gives up. */
export const MAX_POLL_FAILURES = 3;

export const DEFAULT_MOCK_PORT = 4010;
export const DEFAULT_PROXY_PORT = 8888;
export const MAX_PORT = 65535;

export const GRPC_TIMEOUT_MS = 15000;

export const LOAD_MAX_VIRTUAL_USERS = 200;
export const LOAD_MAX_DURATION_SEC = 300;
export const LOAD_MAX_ITERATIONS = 50000;

/** Id of the collection the backend seeds on first launch. */
export const STARTER_COLLECTION_ID = 'col-starter';

/** Placeholder written over credential header values when scrubbing. */
export const REDACTED_VALUE = '{{redacted}}';
