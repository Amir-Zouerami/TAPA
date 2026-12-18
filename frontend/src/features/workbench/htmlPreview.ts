/**
 * Policy for the sandboxed HTML preview: inline styles and data: images only,
 * so previewing an untrusted response cannot trigger requests to remote hosts.
 */
const PREVIEW_CSP =
  "default-src 'none'; style-src 'unsafe-inline'; img-src data:";

/** Prepends a restrictive CSP meta tag to a response body shown in the preview. */
export function withPreviewCsp(html: string): string {
  return `<meta http-equiv="Content-Security-Policy" content="${PREVIEW_CSP}">${html}`;
}
