import { useRef, useState } from 'react';

import { errorMessage } from '@/shared/lib/errors';
import type { HttpRequest } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

/**
 * Drives the code-snippet dialog. Each generation request carries a sequence
 * number so a slow response for a previous target never overwrites a newer one.
 */
export function useCodegen() {
  const transport = useWorkspaceStore((s) => s.transport);
  const activeEnvId = useWorkspaceStore((s) => s.activeEnvId);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const [open, setOpen] = useState(false);
  const [target, setTarget] = useState('curl');
  const [snippet, setSnippet] = useState('');
  const seqRef = useRef(0);

  const generate = async (request: HttpRequest, nextTarget: string) => {
    if (!transport) return;

    const seq = ++seqRef.current;

    setTarget(nextTarget);
    setSnippet('');
    setOpen(true);

    try {
      const code = await transport.generateCode(
        nextTarget,
        request,
        activeEnvId,
      );

      if (seqRef.current === seq) setSnippet(code);
    } catch (err) {
      if (seqRef.current === seq) {
        showToast(errorMessage(err, 'Failed to generate snippet'), 'error');
      }
    }
  };

  const close = () => {
    setOpen(false);
  };

  return { open, target, snippet, generate, close };
}
