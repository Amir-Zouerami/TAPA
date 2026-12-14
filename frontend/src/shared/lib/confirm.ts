import { Dialogs } from '@wailsio/runtime';

const CONFIRM_LABEL = 'Continue';
const CANCEL_LABEL = 'Cancel';

/**
 * Asks the user to approve a destructive action. Uses the native Wails question
 * dialog because `window.confirm` is silently auto-declined by some WebView hosts
 * (WebKitGTK without a UI delegate), which would make launch-link imports look
 * broken. A dialog failure counts as a decline, never as consent.
 */
export async function confirmDestructive(message: string): Promise<boolean> {
  try {
    const answer = await Dialogs.Question({
      Title: 'Please confirm',
      Message: message,
      Buttons: [
        { Label: CONFIRM_LABEL, IsDefault: true },
        { Label: CANCEL_LABEL, IsCancel: true },
      ],
    });

    return answer === CONFIRM_LABEL;
  } catch {
    return false;
  }
}
