import { useEffect } from 'react';

import { errorMessage } from '@/shared/lib/errors';
import { isEditableTarget } from '@/shared/lib/keybindings';
import { readTextFromClipboard } from '@/shared/lib/clipboard';
import { STARTER_COLLECTION_ID } from '@/shared/lib/collections';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { looksLikeCurl } from './curlPaste';

/**
 * Ctrl/Cmd+V on the workbench with a cURL command on the clipboard opens it in a new tab.
 * Pasting into a field, an editor or a dialog stays an ordinary paste (the URL bar has its own
 * cURL handling that fills the current request).
 */
export function useCurlPasteTab() {
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (
        e.key.toLowerCase() !== 'v' ||
        !(e.ctrlKey || e.metaKey) ||
        e.altKey ||
        e.shiftKey ||
        e.repeat ||
        e.defaultPrevented
      ) {
        return;
      }

      const target = e.target instanceof HTMLElement ? e.target : null;

      if (
        isEditableTarget(e.target) ||
        target?.closest('.monaco-editor') ||
        document.querySelector('dialog[open], [role="dialog"]') ||
        document.body.dataset.recordingShortcut
      ) {
        return;
      }

      void (async () => {
        const pasted = await readTextFromClipboard();

        if (!looksLikeCurl(pasted)) return;

        const {
          transport,
          snapshot,
          tabs,
          activeTabId,
          openRequestTab,
          showToast,
        } = useWorkspaceStore.getState();

        if (!transport) return;

        try {
          const req = await transport.importCurl(pasted);
          const current = tabs.find((t) => t.id === activeTabId);

          req.collectionId =
            current?.request.collectionId ??
            snapshot?.collections[0]?.id ??
            STARTER_COLLECTION_ID;
          openRequestTab(req);
          showToast('Opened the cURL command in a new tab', 'success');
        } catch (err) {
          showToast(
            errorMessage(err, 'Could not read that cURL command'),
            'error',
          );
        }
      })();
    };

    window.addEventListener('keydown', onKeyDown);

    return () => {
      window.removeEventListener('keydown', onKeyDown);
    };
  }, []);
}
