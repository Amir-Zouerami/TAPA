import { Clipboard } from '@wailsio/runtime';

/**
 * Writes text to the system clipboard and returns whether the operation succeeded
 * so UI handlers only display confirmation toasts when the copy actually succeeded.
 * Falls back to the Wails clipboard when the WebView has no (or a blocked)
 * `navigator.clipboard`, as happens in non-secure contexts on some WebKitGTK builds.
 */
export async function copyTextToClipboard(text: string): Promise<boolean> {
  if (typeof navigator.clipboard === 'object') {
    try {
      await navigator.clipboard.writeText(text);

      return true;
    } catch {
      // Fall through to the native clipboard below.
    }
  }

  try {
    await Clipboard.SetText(text);

    return true;
  } catch {
    return false;
  }
}

/**
 * Reads text from the system clipboard, or returns an empty string when that is not possible.
 * Prefers the Wails clipboard, which needs no permission; falls back to `navigator.clipboard`.
 */
export async function readTextFromClipboard(): Promise<string> {
  try {
    return await Clipboard.Text();
  } catch {
    // Fall through to the browser clipboard below.
  }

  if (typeof navigator.clipboard === 'object') {
    try {
      return await navigator.clipboard.readText();
    } catch {
      return '';
    }
  }

  return '';
}
