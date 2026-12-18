import { MIN_CURL_PASTE_LENGTH } from './constants';

/** True when pasted text looks like a complete cURL command worth importing. */
export function looksLikeCurl(pasted: string): boolean {
  return (
    pasted.trim().toLowerCase().startsWith('curl ') &&
    pasted.length > MIN_CURL_PASTE_LENGTH
  );
}
