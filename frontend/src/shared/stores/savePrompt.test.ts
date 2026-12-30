import { it, vi, expect, describe, beforeEach } from 'vitest';

import type { HttpRequest } from '@/shared/types/domain';
import type { WorkspaceTransport } from '@/shared/ports/transport';

import { useWorkspaceStore } from './useWorkspaceStore';

const request = (over: Partial<HttpRequest> = {}) =>
  ({
    id: 'r1',
    collectionId: 'c1',
    folderId: '',
    name: 'Untitled',
    ...over,
  }) as HttpRequest;

function setup(isNew: boolean) {
  const saveRequest = vi.fn((r: HttpRequest) => Promise.resolve(r));
  const transport = { saveRequest } as unknown as WorkspaceTransport;
  const tab = {
    id: 'r1',
    request: request(),
    dirty: true,
    pinned: false,
    isNew,
    orphaned: false,
    result: null,
    executingId: null,
    error: null,
  };

  useWorkspaceStore.setState({
    transport,
    snapshot: {
      collections: [
        { id: 'c1', name: 'One' },
        { id: 'c2', name: 'Two' },
      ],
      requests: [],
      folders: [],
      environments: [],
    } as never,
    tabs: [tab],
    activeTabId: 'r1',
    savePromptTabId: null,
    refreshSnapshot: () => Promise.resolve(),
    showToast: vi.fn(),
  });

  return saveRequest;
}

describe('saving a request that was never saved', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('asks where it goes instead of saving it', async () => {
    const saveRequest = setup(true);

    await useWorkspaceStore.getState().saveActiveRequest();

    expect(saveRequest).not.toHaveBeenCalled();
    expect(useWorkspaceStore.getState().savePromptTabId).toBe('r1');
  });

  it('files it where the user chose, under the name they typed', async () => {
    const saveRequest = setup(true);

    await useWorkspaceStore.getState().saveActiveRequest();
    await useWorkspaceStore.getState().saveNewRequestTo('c2', 'f9', ' Login ');

    expect(saveRequest).toHaveBeenCalledOnce();
    expect(saveRequest.mock.calls[0]?.[0]).toMatchObject({
      collectionId: 'c2',
      folderId: 'f9',
      name: 'Login',
    });
    expect(useWorkspaceStore.getState().savePromptTabId).toBeNull();
  });

  it('saves a request that already has a home without asking', async () => {
    const saveRequest = setup(false);

    await useWorkspaceStore.getState().saveActiveRequest();

    expect(saveRequest).toHaveBeenCalledOnce();
    expect(useWorkspaceStore.getState().savePromptTabId).toBeNull();
  });

  it('can be cancelled', async () => {
    const saveRequest = setup(true);

    await useWorkspaceStore.getState().saveActiveRequest();
    useWorkspaceStore.getState().closeSavePrompt();

    expect(useWorkspaceStore.getState().savePromptTabId).toBeNull();
    expect(saveRequest).not.toHaveBeenCalled();
  });
});
