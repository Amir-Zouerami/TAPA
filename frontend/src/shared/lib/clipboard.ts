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
