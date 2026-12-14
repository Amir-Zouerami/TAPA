import type { ExecutionResult } from '@/shared/types/domain';

import { newTest, type BuilderTest } from './testBuilderTypes';

const MAX_AUTO_BODY_FIELDS = 3;

function jsTypeOf(val: unknown): string {
  if (val === null) return 'null';
  if (Array.isArray(val)) return 'array';
  return typeof val;
}

/**
 * Generates starter visual-builder tests from an observed HTTP response:
 * status code, Content-Type (when present), and up to 3 top-level JSON field type checks.
 */
export function generateTestsFromResponse(result: ExecutionResult): BuilderTest[] {
  const tests: BuilderTest[] = [];

  if (result.statusCode > 0) {
    tests.push(
      newTest({
        name: `Status is ${String(result.statusCode)}`,
        target: { kind: 'status' },
        operator: 'equals',
        value: String(result.statusCode),
      }),
    );
  }

  const contentType = result.headers.find(
    (h) => h.key.toLowerCase() === 'content-type' && h.value.trim() !== '',
  );
  if (contentType) {
    const media = contentType.value.split(';')[0]?.trim() ?? '';
    if (media) {
      tests.push(
        newTest({
          name: `Content-Type contains ${media}`,
          target: { kind: 'header', name: 'Content-Type' },
          operator: 'contains',
          value: media,
        }),
      );
    }
  }

  const body = result.body.trim();
  if (body.startsWith('{')) {
    try {
      const parsed: unknown = JSON.parse(body);
      if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
        const entries = Object.entries(parsed as Record<string, unknown>).slice(0, MAX_AUTO_BODY_FIELDS);
        for (const [key, val] of entries) {
          tests.push(
            newTest({
              name: `${key} is ${jsTypeOf(val)}`,
              target: { kind: 'body', path: key },
              operator: 'isType',
              value: jsTypeOf(val),
            }),
          );
        }
      }
    } catch {
      // Non-JSON body: skip field checks cleanly.
    }
  }

  return tests;
}
