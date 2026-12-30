import type { RequestExample, ExecutionResult } from '@/shared/types/domain';

/**
 * A name for a new example: "200 OK", or "404 Not Found (2)" when that name is
 * already taken by an example of the same request.
 */
export function suggestExampleName(
  res: Pick<ExecutionResult, 'statusCode' | 'statusText'>,
  taken: readonly string[],
): string {
  const text = res.statusText.replace(/^\d+\s*/, '').trim();
  const base = `${String(res.statusCode)} ${text || 'Example'}`;

  if (!taken.includes(base)) return base;

  for (let n = 2; ; n += 1) {
    const candidate = `${base} (${String(n)})`;
    if (!taken.includes(candidate)) return candidate;
  }
}

/**
 * The whole exchange as it stood when the user saved it: the response (status,
 * headers, cookies, body, size, time) and the request as it went over the wire.
 * The wire audit is already free of credentials; export and sync scrub again.
 */
export function buildExampleSnapshot(
  res: ExecutionResult,
  requestId: string,
  name: string,
): RequestExample {
  return {
    id: '',
    requestId,
    name: name.trim(),
    statusCode: res.statusCode,
    statusText: res.statusText,
    protocol: res.protocol,
    contentType: res.contentType,
    headers: res.headers,
    cookies: res.cookies,
    body: res.body,
    sizeBytes: res.sizeBytes,
    durationMs: res.timing.totalMs,
    request: {
      method: res.wireAudit.method,
      url: res.wireAudit.url,
      headers: res.wireAudit.headers,
      body: res.wireAudit.bodyPreview ?? '',
    },
    createdAt: new Date().toISOString(),
  };
}
