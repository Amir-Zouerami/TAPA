import type {
  KeyValue,
  HttpRequest,
  MultipartField,
} from '@/shared/types/domain';

import { REDACTED, isSensitiveName } from './sensitive';

const MAX_JSON_DEPTH = 64;

/** A value that is only a `{{variable}}` reference holds no credential of its own. */
const TEMPLATE_ONLY = /^\s*\{\{[^{}]+\}\}\s*$/;

const URL_USERINFO = /^([a-zA-Z][a-zA-Z0-9+.-]*:\/\/[^/@?#:]*):([^/@?#]*)@/;

function isCredentialValue(value: string): boolean {
  return value !== '' && !TEMPLATE_ONLY.test(value);
}

function decodeQuery(text: string): string {
  try {
    return decodeURIComponent(text.replace(/\+/g, ' '));
  } catch {
    return text;
  }
}

function scrubQueryString(query: string, mark: string): string {
  return query
    .split('&')
    .map((pair) => {
      const eq = pair.indexOf('=');
      if (eq === -1) return pair;

      const name = pair.slice(0, eq);
      const value = pair.slice(eq + 1);

      return isCredentialValue(value) && isSensitiveName(decodeQuery(name))
        ? `${name}=${mark}`
        : pair;
    })
    .join('&');
}

/**
 * Redacts a password embedded in the URL and the values of sensitively named query parameters.
 * The text is edited in place rather than re-encoded, so `{{variables}}` survive untouched.
 */
export function scrubUrl(raw: string, mark = REDACTED): string {
  const withoutPassword = raw.replace(
    URL_USERINFO,
    (match: string, head: string, password: string) =>
      TEMPLATE_ONLY.test(password) ? match : `${head}:${mark}@`,
  );

  const q = withoutPassword.indexOf('?');
  if (q === -1) return withoutPassword;

  const hash = withoutPassword.indexOf('#', q);
  const query = withoutPassword.slice(q + 1, hash === -1 ? undefined : hash);
  const fragment = hash === -1 ? '' : withoutPassword.slice(hash);

  return `${withoutPassword.slice(0, q + 1)}${scrubQueryString(query, mark)}${fragment}`;
}

function scrubJsonValue(value: unknown, depth: number, mark: string): unknown {
  if (depth > MAX_JSON_DEPTH) return value;

  if (Array.isArray(value)) {
    return value.map((item) => scrubJsonValue(item, depth + 1, mark));
  }

  if (typeof value === 'object' && value !== null) {
    const out: Record<string, unknown> = {};

    for (const [key, child] of Object.entries(value)) {
      out[key] =
        typeof child === 'string' &&
        isSensitiveName(key) &&
        isCredentialValue(child)
          ? mark
          : scrubJsonValue(child, depth + 1, mark);
    }

    return out;
  }

  return value;
}

/** Redacts sensitive string values in JSON text; text that is not valid JSON is returned as is. */
export function scrubJsonText(text: string, mark = REDACTED): string {
  if (text.trim() === '') return text;

  try {
    return JSON.stringify(scrubJsonValue(JSON.parse(text), 0, mark), null, 2);
  } catch {
    return text;
  }
}

function scrubBody(
  body: string,
  format: HttpRequest['bodyFormat'],
  mark: string,
): string {
  switch (format) {
    case 'json':
    case 'graphql':
      return scrubJsonText(body, mark);
    case 'x-www-form-urlencoded':
      return scrubQueryString(body, mark);
    case 'raw':
      return scrubJsonText(body, mark);
    default:
      return body;
  }
}

function scrubProxyUrl(
  raw: string | undefined,
  mark: string,
): string | undefined {
  return raw?.replace(URL_USERINFO, `$1:${mark}@`);
}

function scrubRows(rows: KeyValue[], mark: string): KeyValue[] {
  return rows.map((row) =>
    (row.isSecret === true || isSensitiveName(row.key)) &&
    isCredentialValue(row.value)
      ? { ...row, value: mark }
      : row,
  );
}

function scrubFormFields(
  fields: MultipartField[],
  mark: string,
): MultipartField[] {
  return fields.map((field) =>
    field.fieldType !== 'file' &&
    isSensitiveName(field.key) &&
    isCredentialValue(field.value)
      ? { ...field, value: mark }
      : field,
  );
}

/**
 * Returns a copy of the request with every credential removed: auth secrets, secret-flagged and
 * sensitively named rows, URL passwords and sensitive query values, sensitive keys in JSON / form
 * bodies and GraphQL variables, and proxy credentials. `mark` is what replaces a removed value:
 * use the redaction marker for display and an empty string for drafts that will be edited again.
 */
export function scrubRequest(
  request: HttpRequest,
  mark = REDACTED,
): HttpRequest {
  return {
    ...request,
    url: scrubUrl(request.url, mark),
    headers: scrubRows(request.headers, mark),
    queryParams: scrubRows(request.queryParams, mark),
    pathParams: scrubRows(request.pathParams, mark),
    cookies: scrubRows(request.cookies, mark),
    body: scrubBody(request.body, request.bodyFormat, mark),
    graphQL: {
      ...request.graphQL,
      variables: scrubJsonText(request.graphQL.variables, mark),
    },
    formData: scrubFormFields(request.formData, mark),
    proxyUrl: scrubProxyUrl(request.proxyUrl, mark),
  };
}
