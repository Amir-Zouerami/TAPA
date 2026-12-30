import { useState } from 'react';

import { errorMessage } from '@/shared/lib/errors';
import type { ExecutionResult } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { useExamplePromptStore } from './examplePromptStore';

/**
 * Save, delete and push actions for saved response examples. `busy` blocks
 * re-entry so a double click cannot create duplicates.
 */
export function useExamplesActions(requestId: string, collectionId: string) {
  const transport = useWorkspaceStore((s) => s.transport);
  const refreshSnapshot = useWorkspaceStore((s) => s.refreshSnapshot);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const [busy, setBusy] = useState(false);

  const guarded = async (
    action: () => Promise<void>,
    successText: string,
    successTone: 'success' | 'info',
    failureText: string,
  ) => {
    if (!transport || busy) return;

    setBusy(true);

    try {
      await action();
      showToast(successText, successTone);
    } catch (err) {
      showToast(errorMessage(err, failureText), 'error');
    } finally {
      setBusy(false);
    }
  };

  /** Starts saving: after the binary/truncated warning, asks the user to name the example. */
  const saveExample = (res: ExecutionResult) => {
    if (res.isBinary || res.bodyTruncated) {
      const what = res.isBinary ? 'binary placeholder' : 'truncated body';

      if (!window.confirm(`Only the ${what} can be saved. Save anyway?`)) {
        return;
      }
    }

    useExamplePromptStore.getState().ask({ result: res, requestId });
  };

  const deleteExample = (exampleId: string) =>
    guarded(
      async () => {
        await transport?.deleteExample(exampleId);
        await refreshSnapshot();
      },
      'Deleted saved example',
      'info',
      'Failed to delete example',
    );

  const pushExample = (exampleId: string) =>
    guarded(
      async () => {
        await transport?.pushSchematicaExample(
          collectionId,
          requestId,
          exampleId,
        );
      },
      'Pushed scrubbed example to Schematica',
      'success',
      'Schematica push failed',
    );

  return { busy, saveExample, deleteExample, pushExample };
}
