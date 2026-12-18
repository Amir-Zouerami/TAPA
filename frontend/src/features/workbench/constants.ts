import type { BodyFormat, HTTPMethod } from '@/shared/types/domain';

export const HTTP_METHODS: HTTPMethod[] = [
  'GET',
  'QUERY',
  'POST',
  'PUT',
  'PATCH',
  'DELETE',
  'OPTIONS',
  'HEAD',
];

export const BODY_FORMATS: BodyFormat[] = [
  'none',
  'json',
  'xml',
  'raw',
  'graphql',
  'x-www-form-urlencoded',
  'form-data',
  'binary',
];

export const CODEGEN_TARGETS = [
  { id: 'curl', label: 'cURL', lang: 'bash' },
  { id: 'fetch', label: 'fetch (JS)', lang: 'javascript' },
  { id: 'axios', label: 'Axios', lang: 'javascript' },
  { id: 'go', label: 'Go (net/http)', lang: 'go' },
  { id: 'csharp', label: 'C# (HttpClient)', lang: 'csharp' },
  { id: 'python', label: 'Python (requests)', lang: 'python' },
  { id: 'rust', label: 'Rust (reqwest)', lang: 'rust' },
] as const;

/** Shortest text that can still be a complete `curl ...` command. */
export const MIN_CURL_PASTE_LENGTH = 12;

export const MIN_TIMEOUT_MS = 100;

/** Upper bound for a per-request timeout (one hour). */
export const MAX_TIMEOUT_MS = 3_600_000;

/** Upper bound for followed redirects. */
export const MAX_REDIRECTS = 50;

/** Go truncates inline response bodies at this size; mirrored here for copy. */
export const INLINE_BODY_LIMIT_LABEL = '2 MB';

/** Beyond this the pretty-printer is skipped to keep the UI responsive. */
export const PRETTY_JSON_MAX_CHARS = 256 * 1024;

/** Raw view switches to a virtualized list past these thresholds. */
export const RAW_VIRTUALIZE_MIN_LINES = 300;
export const RAW_VIRTUALIZE_MIN_CHARS = 32768;
export const RAW_VIRTUALIZE_OVERSCAN = 20;
export const RAW_ROW_MIN_PX = 18;
export const RAW_ROW_LINE_HEIGHT = 1.45;

/** How long a revealed variable value stays visible. */
export const REVEAL_TIMEOUT_MS = 10_000;
