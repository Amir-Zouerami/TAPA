import { it, vi, expect, describe, beforeEach } from 'vitest';
import { act, waitFor, renderHook } from '@testing-library/react';

import type { ExecutionResult } from '@/shared/types/domain';
import type { WorkspaceTransport } from '@/shared/ports/transport';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { useJqFilter } from './useJqFilter';
import { useInspectorUi } from './inspectorUiStore';

const response = (executedAt: string, body: string) =>
  ({ executedAt, body, bodyTruncated: false }) as unknown as ExecutionResult;

describe('useJqFilter', () => {
  const filterResponseJson = vi.fn((raw: string, expr: string) =>
    Promise.resolve(`${expr}:${raw}`),
  );

  beforeEach(() => {
    vi.clearAllMocks();
    useInspectorUi.setState({ byTab: {} });
    useWorkspaceStore.setState({
      transport: { filterResponseJson } as unknown as WorkspaceTransport,
    });
  });

  it('does not hold the body back while a filter is only being typed', () => {
    const { result } = renderHook(() => useJqFilter('t1', response('a', '{}')));

    act(() => {
      result.current.setExpr('.user');
    });

    expect(result.current.pending).toBe(false);
    expect(result.current.filteredBody).toBeNull();
  });

  it('keeps the filter and applies it to the next response of the same request', async () => {
    const { result, rerender } = renderHook(({ r }) => useJqFilter('t1', r), {
      initialProps: { r: response('a', 'first') },
    });

    act(() => {
      result.current.setExpr('.user');
    });
    await act(async () => {
      await result.current.run();
    });
    expect(result.current.filteredBody).toBe('.user:first');

    rerender({ r: response('b', 'second') });

    await waitFor(() => {
      expect(result.current.filteredBody).toBe('.user:second');
    });
    expect(result.current.expr).toBe('.user');
    expect(result.current.pending).toBe(false);
    expect(filterResponseJson).toHaveBeenLastCalledWith('second', '.user');
  });

  it('stops applying the filter once it is reset', async () => {
    const { result, rerender } = renderHook(({ r }) => useJqFilter('t1', r), {
      initialProps: { r: response('a', 'first') },
    });

    act(() => {
      result.current.setExpr('.x');
    });
    await act(async () => {
      await result.current.run();
    });
    act(() => {
      result.current.reset();
    });

    rerender({ r: response('b', 'second') });

    expect(filterResponseJson).toHaveBeenCalledTimes(1);
    expect(result.current.filteredBody).toBeNull();
  });
});
