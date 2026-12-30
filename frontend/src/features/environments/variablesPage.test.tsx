import { it, expect, describe, beforeEach } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';

import { useVariablesTarget } from '@/shared/stores/variablesTarget';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { scopeBlurb } from './ScopeHeader';
import { EnvironmentsView } from './EnvironmentsView';
import { useEnvDraftStore } from './useEnvDraftStore';

const kv = (key: string) => ({ id: key, key, value: 'v', enabled: true });

describe('Variables page', () => {
  beforeEach(() => {
    useEnvDraftStore.setState({
      drafts: {},
      collectionDrafts: {},
      selected: null,
    });
    useVariablesTarget.setState({ target: null });
    useWorkspaceStore.setState({
      activeEnvId: 'e1',
      snapshot: {
        environments: [
          { id: 'e1', name: 'Local', variables: [kv('a')], updatedAt: '' },
        ],
        collections: [
          {
            id: 'c1',
            name: 'Payments',
            sharedAuth: { type: 'none' },
            sharedHeaders: [],
            variables: [kv('tenant')],
            position: 0,
            updatedAt: '',
          },
        ],
      } as never,
    });
  });

  it('lists Globals, environments and collections, with Globals present before any exist', () => {
    render(<EnvironmentsView />);

    expect(screen.getAllByText('Globals').length).toBeGreaterThan(0);
    expect(screen.getByRole('button', { name: /^Local/ })).toBeTruthy();
    expect(screen.getByRole('button', { name: /^Payments/ })).toBeTruthy();
  });

  it('says in a sentence what the open scope is, and lights its place in the precedence', () => {
    render(<EnvironmentsView />);

    expect(
      screen.getByText(/Used while “Local” is the selected environment/),
    ).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: /^Payments/ }));
    expect(
      screen.getByText(/Shared by every request in “Payments”/),
    ).toBeTruthy();
    expect(
      screen.getByLabelText(
        'Which value wins: environment, then collection, then globals',
      ),
    ).toBeTruthy();
  });

  it('opens on the collection another part of the app asked for', () => {
    useVariablesTarget.getState().request({ kind: 'collection', id: 'c1' });
    render(<EnvironmentsView />);

    expect(
      screen.getByText(/Shared by every request in “Payments”/),
    ).toBeTruthy();
    expect(useVariablesTarget.getState().target).toBeNull();
  });

  it('keeps the wording of each scope short and plain', () => {
    for (const kind of ['global', 'environment', 'collection'] as const) {
      expect(scopeBlurb(kind, 'X').length).toBeLessThan(220);
    }
  });
});
