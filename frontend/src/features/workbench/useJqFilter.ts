import { useEffect, useEffectEvent } from 'react';

import { errorMessage } from '@/shared/lib/errors';
import type { ExecutionResult } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { useInspectorUi, useInspectorTabUi } from './inspectorUiStore';

/**
 * jq filtering for the response body. Small bodies are filtered from the inline copy; a truncated
 * body is filtered by the backend against the complete payload it still holds for that execution,
 * so large JSON documents work without shipping megabytes across the bridge.
 */
export function useJqFilter(tabId: string, result: ExecutionResult) {
  const transport = useWorkspaceStore((s) => s.transport);
  const ui = useInspectorTabUi(tabId);
  const patch = useInspectorUi((s) => s.patch);
  const current = ui.jq?.executedAt === result.executedAt ? ui.jq : null;

  const runFilter = (expr: string): Promise<string> => {
    if (!transport) return Promise.reject(new Error('Transport unavailable'));

    if (result.bodyTruncated) {
      return transport.filterResponseJsonByExecution(result.executedAt, expr);
    }

    return transport.filterResponseJson(result.body, expr);
  };

  const run = async () => {
    const executedAt = result.executedAt;

    if (!ui.jqExpr.trim()) {
      patch(tabId, { jq: { executedAt, body: null, err: null }, jqRan: false });

      return;
    }

    try {
      const body = await runFilter(ui.jqExpr);

      patch(tabId, { jq: { executedAt, body, err: null }, jqRan: true });
    } catch (err) {
      patch(tabId, {
        jq: {
          executedAt,
          body: null,
          err: errorMessage(err, 'Invalid jq query'),
        },
        jqRan: true,
      });
    }
  };

  // A new response arrives for a request that already has a filter: apply the filter to it,
  // so re-sending keeps the filtered view instead of dropping back to the whole body.
  const applyToNewResponse = useEffectEvent(() => {
    if (
      !ui.jqRan ||
      ui.jqExpr.trim() === '' ||
      ui.jq?.executedAt === result.executedAt
    ) {
      return;
    }

    void run();
  });
  useEffect(() => {
    applyToNewResponse();
  }, [result.executedAt]);

  const reset = () => {
    patch(tabId, {
      jqExpr: '',
      jq: { executedAt: result.executedAt, body: null, err: null },
      jqRan: false,
    });
  };

  return {
    expr: ui.jqExpr,
    setExpr: (jqExpr: string) => {
      patch(tabId, { jqExpr });
    },
    /** A filter is set but has not produced its answer for this response yet. */
    pending: ui.jqRan && ui.jqExpr.trim() !== '' && current === null,
    filteredBody: current?.body ?? null,
    error: current?.err ?? null,
    run,
    reset,
  };
}
