import { cleanup, waitFor, renderHook } from '@testing-library/react';
import { it, vi, expect, describe, afterEach, beforeEach } from 'vitest';

import type { HttpRequest } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { useCurlPasteTab } from './useCurlPasteTab';

const clipboard = vi.hoisted(() => ({ text: '' }));

vi.mock('@/shared/lib/clipboard', () => ({
  readTextFromClipboard: () => Promise.resolve(clipboard.text),
  copyTextToClipboard: () => Promise.resolve(true),
}));

const CURL = `curl -X POST https://example.com/items -H 'Content-Type: application/json' -d '{"a":1}'`;

const imported = {
  id: 'req-new',
  name: 'x',
  method: 'POST',
  url: 'https://example.com/items',
} as unknown as HttpRequest;

function pressPaste(target: EventTarget = document.body) {
  target.dispatchEvent(
    new KeyboardEvent('keydown', { key: 'v', ctrlKey: true, bubbles: true }),
  );
}

describe('Ctrl+V with a cURL command on the workbench', () => {
  const openRequestTab = vi.fn();
  const showToast = vi.fn();
  const importCurl = vi.fn(() => Promise.resolve({ ...imported }));

  beforeEach(() => {
    openRequestTab.mockClear();
    showToast.mockClear();
    importCurl.mockClear();
    clipboard.text = CURL;
    useWorkspaceStore.setState({
      transport: { importCurl } as never,
      snapshot: { collections: [{ id: 'col-1' }] } as never,
      tabs: [],
      activeTabId: null,
      openRequestTab,
      showToast,
    });
  });

  afterEach(cleanup);

  it('opens the command in a new tab', async () => {
    renderHook(() => {
      useCurlPasteTab();
    });
    pressPaste();

    await waitFor(() => {
      expect(openRequestTab).toHaveBeenCalledTimes(1);
    });
    expect(importCurl).toHaveBeenCalledWith(CURL);
    expect(openRequestTab.mock.calls[0]?.[0]).toMatchObject({
      url: 'https://example.com/items',
      collectionId: 'col-1',
    });
  });

  it('leaves an ordinary paste alone', async () => {
    renderHook(() => {
      useCurlPasteTab();
    });
    clipboard.text = 'just some text';
    pressPaste();
    await Promise.resolve();

    expect(importCurl).not.toHaveBeenCalled();
    expect(openRequestTab).not.toHaveBeenCalled();
  });

  it('does not interfere with pasting into a field', async () => {
    renderHook(() => {
      useCurlPasteTab();
    });
    const input = document.createElement('input');
    document.body.appendChild(input);
    pressPaste(input);
    await Promise.resolve();
    input.remove();

    expect(importCurl).not.toHaveBeenCalled();
  });

  it('does nothing while a dialog is open', async () => {
    renderHook(() => {
      useCurlPasteTab();
    });
    const dialog = document.createElement('div');
    dialog.setAttribute('role', 'dialog');
    document.body.appendChild(dialog);
    pressPaste();
    await Promise.resolve();
    dialog.remove();

    expect(importCurl).not.toHaveBeenCalled();
  });

  it('tells the user when the command cannot be read', async () => {
    importCurl.mockRejectedValueOnce(new Error('bad curl'));
    renderHook(() => {
      useCurlPasteTab();
    });
    pressPaste();

    await waitFor(() => {
      expect(showToast).toHaveBeenCalledWith(
        expect.stringContaining('bad curl'),
        'error',
      );
    });
    expect(openRequestTab).not.toHaveBeenCalled();
  });
});
