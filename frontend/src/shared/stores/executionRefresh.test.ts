import { it, vi, expect, describe, beforeEach } from 'vitest';

import type { ExecutionResult } from '@/shared/types/domain';
import type { WorkspaceTransport } from '@/shared/ports/transport';
import { normalizeHttpRequest } from '@/shared/lib/requestNormalize';

import { useWorkspaceStore } from './useWorkspaceStore';

function resultWith(envUpdates?: Record<string, string>): ExecutionResult {
  return {
    statusCode: 200,
    scriptOutput: { consoleLogs: [], assertions: [], envUpdates },
  } as unknown as ExecutionResult;
}

function setup(result: ExecutionResult | Error) {
  const transport = {
    executeRequest: vi.fn(() =>
      result instanceof Error
        ? Promise.reject(result)
        : Promise.resolve(result),
    ),
    listHistory: vi.fn(() => Promise.resolve([])),
    getWorkspaceSnapshot: vi.fn(() =>
      Promise.reject(new Error('unexpected full refresh')),
    ),
  } as unknown as WorkspaceTransport;

  const request = normalizeHttpRequest(
    {
      id: 'r1',
      collectionId: 'c1',
      name: 'n',
      method: 'GET',
      url: 'https://x.test',
    },
    undefined,
  );

  useWorkspaceStore.setState({
    transport,
    snapshot: undefined,
    activeEnvId: '',
    activeTabId: 'r1',
    tabs: [
      {
        id: 'r1',
        request,
        dirty: false,
        pinned: false,
        isNew: false,
        orphaned: false,
        result: null,
        executingId: null,
        error: null,
      },
    ],
  });

  return transport as unknown as {
    listHistory: ReturnType<typeof vi.fn>;
    getWorkspaceSnapshot: ReturnType<typeof vi.fn>;
  };
}

describe('refresh after a send', () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  it('reloads only the history when nothing else changed', async () => {
    const t = setup(resultWith());
    await useWorkspaceStore.getState().executeActiveRequest();

    expect(t.listHistory).toHaveBeenCalledTimes(1);
    expect(t.getWorkspaceSnapshot).not.toHaveBeenCalled();
  });

  it('reloads the whole workspace when a script changed the environment', async () => {
    const t = setup(resultWith({ token: 'abc' }));
    t.getWorkspaceSnapshot.mockRejectedValueOnce(
      new Error('full refresh requested'),
    );

    await useWorkspaceStore.getState().executeActiveRequest();

    expect(t.getWorkspaceSnapshot).toHaveBeenCalled();
    expect(t.listHistory).not.toHaveBeenCalled();
  });

  it('still refreshes history after a failed send, which is recorded too', async () => {
    const t = setup(new Error('connection refused'));
    await useWorkspaceStore.getState().executeActiveRequest();

    expect(useWorkspaceStore.getState().tabs[0]?.error).toBe(
      'connection refused',
    );
    expect(t.listHistory).toHaveBeenCalledTimes(1);
  });
});
