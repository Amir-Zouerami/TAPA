import { it, expect, describe, afterEach } from 'vitest';
import { render, screen, cleanup } from '@testing-library/react';

import type { WorkspaceSnapshot } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { ImportExportSection } from './ImportExportSection';

function snapshotWith(count: number): WorkspaceSnapshot {
  return {
    collections: Array.from({ length: count }, (_, i) => ({
      id: `col-${String(i)}`,
      name: `Collection ${String(i)}`,
    })),
    folders: [],
    requests: [],
    environments: [],
    examples: [],
  } as unknown as WorkspaceSnapshot;
}

afterEach(cleanup);

describe('Import / export section', () => {
  it('exports through one picker however many collections there are', () => {
    useWorkspaceStore.setState({
      snapshot: snapshotWith(100),
      transport: null,
    });

    render(<ImportExportSection />);

    expect(
      screen.getByRole('button', { name: 'Collection to export' }),
    ).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Export format' })).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Copy export' })).toBeTruthy();
    // No button per collection any more.
    expect(screen.queryByRole('button', { name: 'Collection 99' })).toBeNull();
  });

  it('says so when there is nothing to export', () => {
    useWorkspaceStore.setState({ snapshot: snapshotWith(0), transport: null });

    render(<ImportExportSection />);

    expect(
      screen.getByText('There are no collections to export yet.'),
    ).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Copy export' })).toBeNull();
  });
});
