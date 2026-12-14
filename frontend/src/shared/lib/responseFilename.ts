import type { ExecutionResult } from '@/shared/types/domain';

const EXTENSIONS: readonly (readonly [string, string])[] = [
  ['application/json', 'json'],
  ['+json', 'json'],
  ['application/xml', 'xml'],
  ['text/xml', 'xml'],
  ['+xml', 'xml'],
  ['text/html', 'html'],
  ['text/css', 'css'],
  ['text/csv', 'csv'],
  ['text/plain', 'txt'],
  ['javascript', 'js'],
  ['application/pdf', 'pdf'],
  ['application/zip', 'zip'],
  ['application/gzip', 'gz'],
  ['image/png', 'png'],
  ['image/jpeg', 'jpg'],
  ['image/gif', 'gif'],
  ['image/webp', 'webp'],
  ['image/svg+xml', 'svg'],
  ['yaml', 'yaml'],
];

/** `filename` from a Content-Disposition value (RFC 6266, incl. the `filename*=` form), if any. */
function dispositionFilename(value: string): string | null {
  const star = /filename\*\s*=\s*[^']*'[^']*'([^;]+)/i.exec(value);

  if (star?.[1]) {
    try {
      return decodeURIComponent(star[1].trim());
    } catch {
      // Fall through to the plain form.
    }
  }

  const plain = /filename\s*=\s*(?:"([^"]*)"|([^;]+))/i.exec(value);
  const name = (plain?.[1] ?? plain?.[2] ?? '').trim();

  return name === '' ? null : name;
}

function extensionFor(contentType: string): string {
  const type = contentType.split(';')[0]?.trim().toLowerCase() ?? '';
  const hit = EXTENSIONS.find(([needle]) => type.includes(needle));

  return hit?.[1] ?? 'bin';
}

/**
 * File name offered in the "Save as" dialog: the server's Content-Disposition
 * name, else the last path segment of the URL, else "response", with an
 * extension from the content type when the name has none. The backend sanitises
 * it again; this only has to be a sensible suggestion.
 */
export function suggestResponseFilename(
  result: Pick<ExecutionResult, 'headers' | 'contentType' | 'wireAudit'>,
): string {
  const disposition = result.headers.find(
    (h) => h.key.toLowerCase() === 'content-disposition',
  )?.value;
  const fromHeader = disposition ? dispositionFilename(disposition) : null;

  let name = fromHeader ?? '';

  if (name === '') {
    try {
      const segments = new URL(result.wireAudit.url).pathname
        .split('/')
        .filter(Boolean);

      name = decodeURIComponent(segments.at(-1) ?? '');
    } catch {
      name = '';
    }
  }

  if (name === '') name = 'response';

  return /\.[A-Za-z0-9]{1,8}$/.test(name)
    ? name
    : `${name}.${extensionFor(result.contentType)}`;
}
