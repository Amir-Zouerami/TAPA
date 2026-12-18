import { useState } from 'react';

import { errorMessage } from '@/shared/lib/errors';
import type { ResolvedVariable } from '@/shared/types/domain';
import type { OpenTab } from '@/shared/stores/useWorkspaceStore';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

/**
 * Resolves the {{variables}} in the active tab's URL. Results are tagged with
 * the originating tab so a slow lookup never shows up on a different tab.
 */
export function useVariableInspection(activeTab: OpenTab | null) {
  const transport = useWorkspaceStore((s) => s.transport);
  const activeEnvId = useWorkspaceStore((s) => s.activeEnvId);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const [state, setState] = useState<{
    tabId: string;
    vars: ResolvedVariable[];
  } | null>(null);
  const vars = activeTab && state?.tabId === activeTab.id ? state.vars : null;

  const inspect = async () => {
    if (!transport || !activeTab) return;

    const originTabId = activeTab.id;

    try {
      const resolved = await transport.inspectTemplateVariables(
        activeTab.request.url,
        activeTab.request.collectionId,
        activeEnvId,
      );

      setState({ tabId: originTabId, vars: resolved });
    } catch (err) {
      showToast(errorMessage(err, 'Failed to inspect variables'), 'error');
    }
  };

  const dismiss = () => {
    setState(null);
  };

  return { vars, inspect, dismiss };
}
