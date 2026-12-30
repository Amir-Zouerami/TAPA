import { it, vi, expect, describe, beforeEach } from 'vitest';
import { render, screen, waitFor, fireEvent } from '@testing-library/react';

import type { ExecutionResult } from '@/shared/types/domain';
import type { WorkspaceTransport } from '@/shared/ports/transport';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { SaveExampleDialog } from './SaveExampleDialog';
import { useExamplePromptStore } from './examplePromptStore';

const result = {
  statusCode: 200,
  statusText: '200 OK',
  protocol: 'HTTP/1.1',
  contentType: 'application/json',
  headers: [],
  cookies: [],
  body: '{}',
  sizeBytes: 2,
  timing: { totalMs: 5 },
  wireAudit: {
    method: 'GET',
    url: 'https://x.test/a',
    headers: [],
    bodyPreview: '',
  },
  executedAt: 't1',
} as unknown as ExecutionResult;

describe('SaveExampleDialog', () => {
  const saveExample = vi.fn((e: unknown) => Promise.resolve(e));

  beforeEach(() => {
    vi.clearAllMocks();
    useWorkspaceStore.setState({
      transport: { saveExample } as unknown as WorkspaceTransport,
      snapshot: {
        examples: [{ id: 'e1', requestId: 'r1', name: '200 OK' }],
      } as never,
      refreshSnapshot: () => Promise.resolve(),
      showToast: vi.fn(),
    });
    useExamplePromptStore.getState().ask({ result, requestId: 'r1' });
  });

  it('renders without looping and suggests a free name', () => {
    render(<SaveExampleDialog />);

    expect(
      screen.getByDisplayValue('200 OK (2)', { exact: true }),
    ).toBeTruthy();
  });

  it('saves the typed name with the whole exchange', async () => {
    render(<SaveExampleDialog />);

    fireEvent.change(screen.getByDisplayValue('200 OK (2)'), {
      target: { value: 'Happy path' },
    });
    fireEvent.click(
      screen.getByRole('button', { name: 'Save example', hidden: true }),
    );

    await waitFor(() => {
      expect(saveExample).toHaveBeenCalledOnce();
    });
    expect(saveExample.mock.calls[0]?.[0]).toMatchObject({
      name: 'Happy path',
      requestId: 'r1',
      statusText: '200 OK',
      request: { method: 'GET', url: 'https://x.test/a' },
    });
    expect(useExamplePromptStore.getState().pending).toBeNull();
  });
});
