import { Copy, Save, Route, Braces, ClipboardCopy } from 'lucide-react';
import { useState, useCallback, type ReactNode, type MouseEvent } from 'react';

import { errorMessage } from '@/shared/lib/errors';
import { copyTextToClipboard } from '@/shared/lib/clipboard';
import type { ExecutionResult } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import { suggestResponseFilename } from '@/shared/lib/responseFilename';
import { ContextMenu, type ContextMenuItem } from '@/shared/ui/ContextMenu';

import { SetVariableDialog, suggestVariableName } from './SetVariableDialog';

interface MenuState {
  x: number;
  y: number;
  items: ContextMenuItem[];
}

interface VariableDraft {
  name: string;
  value: string;
}

/** The JSON-tree row under the pointer, read from the data attributes the tree sets. */
function treeNodeAt(target: EventTarget | null) {
  const row =
    target instanceof Element
      ? target.closest<HTMLElement>('[data-json-path]')
      : null;
  if (!row) return null;

  return {
    path: row.dataset.jsonPath ?? '',
    label: row.dataset.jsonLabel,
    value: row.dataset.jsonValue,
  };
}

/**
 * Right-click menu for a response body: copy what is selected or the node under
 * the pointer in the JSON tree, copy its path, turn a value into an environment
 * variable, or copy and save the whole body.
 */
export function useResponseContextMenu(
  result: ExecutionResult,
  fullBody: string,
): { onContextMenu: (e: MouseEvent) => void; overlay: ReactNode } {
  const transport = useWorkspaceStore((s) => s.transport);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const [menu, setMenu] = useState<MenuState | null>(null);
  const [draft, setDraft] = useState<VariableDraft | null>(null);

  const copy = useCallback(
    async (text: string, what: string) => {
      const ok = await copyTextToClipboard(text);
      showToast(
        ok ? `Copied ${what}` : 'Clipboard copy failed',
        ok ? 'info' : 'error',
      );
    },
    [showToast],
  );

  const saveToFile = useCallback(async () => {
    if (!transport) return;
    try {
      const path = await transport.saveResponseToFile(
        result.executedAt,
        suggestResponseFilename(result),
      );
      if (path) showToast(`Saved response to ${path}`, 'success');
    } catch (err) {
      showToast(errorMessage(err, 'Could not save the response'), 'error');
    }
  }, [transport, result, showToast]);

  const onContextMenu = useCallback(
    (e: MouseEvent) => {
      // The text boxes in the response area keep the system menu.
      const target = e.target;
      if (
        target instanceof HTMLElement &&
        (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA')
      ) {
        return;
      }

      e.preventDefault();

      const node = treeNodeAt(e.target);
      const selection = window.getSelection()?.toString() ?? '';
      const items: ContextMenuItem[] = [];

      if (node) {
        if (node.value !== undefined) {
          const value = node.value;
          items.push({
            label: 'Copy value',
            icon: <Copy className="h-3.5 w-3.5" />,
            onSelect: () => {
              void copy(value, 'value');
            },
          });
        }
        items.push({
          label: 'Copy path',
          icon: <Route className="h-3.5 w-3.5" />,
          onSelect: () => {
            void copy(node.path, 'path');
          },
        });
        if (node.value !== undefined) {
          const value = node.value;
          items.push({
            label: 'Set as environment variable…',
            icon: <Braces className="h-3.5 w-3.5" />,
            onSelect: () => {
              setDraft({ name: suggestVariableName(node.label), value });
            },
          });
        }
      } else {
        const picked = selection.trim();
        items.push(
          {
            label: 'Copy',
            icon: <Copy className="h-3.5 w-3.5" />,
            disabled: selection === '',
            onSelect: () => {
              void copy(selection, 'selection');
            },
          },
          {
            label: 'Set as environment variable…',
            icon: <Braces className="h-3.5 w-3.5" />,
            disabled: picked === '',
            onSelect: () => {
              setDraft({ name: '', value: picked.replace(/^"(.*)"$/s, '$1') });
            },
          },
        );
      }

      items.push(
        {
          label: 'Copy response body',
          icon: <ClipboardCopy className="h-3.5 w-3.5" />,
          separated: true,
          onSelect: () => {
            void copy(fullBody, 'response body');
          },
        },
        {
          label: 'Save response to file…',
          icon: <Save className="h-3.5 w-3.5" />,
          onSelect: () => {
            void saveToFile();
          },
        },
      );

      setMenu({ x: e.clientX, y: e.clientY, items });
    },
    [copy, fullBody, saveToFile],
  );

  const overlay = (
    <>
      {menu && (
        <ContextMenu
          x={menu.x}
          y={menu.y}
          items={menu.items}
          onClose={() => {
            setMenu(null);
          }}
        />
      )}
      {draft && (
        <SetVariableDialog
          initialName={draft.name}
          value={draft.value}
          onClose={() => {
            setDraft(null);
          }}
        />
      )}
    </>
  );

  return { onContextMenu, overlay };
}
