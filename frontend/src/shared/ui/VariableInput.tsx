import {
  useId,
  useRef,
  useState,
  useEffect,
  useEffectEvent,
  type ChangeEvent,
  type KeyboardEvent,
  type InputHTMLAttributes,
} from 'react';

import { errorMessage } from '@/shared/lib/errors';
import type { KeyValue } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import {
  applySuggestion,
  findOpenTemplate,
  filterSuggestions,
  type OpenTemplate,
  type VariableSuggestion,
  collectVariableSuggestions,
} from '@/shared/lib/variableSuggest';

import { inputClassName } from './Input';
import { VariableHoverPopover } from './VariableHoverPopover';

const TEMPLATE_RE = /\{\{\s*([a-zA-Z0-9_.-]+)\s*\}\}/g;

function extractVariableNames(text: string): string[] {
  const seen = new Set<string>();
  let match: RegExpExecArray | null;
  TEMPLATE_RE.lastIndex = 0;

  while ((match = TEMPLATE_RE.exec(text)) !== null) {
    const name = match[1];
    if (name && !name.startsWith('$')) {
      seen.add(name);
    }
  }

  return Array.from(seen);
}

interface VariableInputProps extends Omit<
  InputHTMLAttributes<HTMLInputElement>,
  'value' | 'onChange'
> {
  value: string;
  onValueChange: (next: string) => void;
  /** Collection whose variables are offered (the request's own). */
  collectionId?: string;
}

const SOURCE_LABEL: Record<VariableSuggestion['source'], string> = {
  environment: 'env',
  collection: 'collection',
  global: 'global',
  'built-in': 'built-in',
  faker: 'fake data',
};

interface Menu {
  open: OpenTemplate;
  items: VariableSuggestion[];
  active: number;
}

/**
 * Text input that completes `{{variable}}` references: typing `{{` lists the
 * variables of the active environment, the collection, global environments
 * and the built-in generators; arrows move, Enter/Tab inserts, Escape closes.
 */
export function VariableInput({
  value,
  onValueChange,
  collectionId,
  className,
  onKeyDown,
  onBlur,
  ...rest
}: VariableInputProps) {
  const listId = useId();
  const inputRef = useRef<HTMLInputElement>(null);
  const wrapRef = useRef<HTMLDivElement>(null);
  const pendingCaret = useRef<number | null>(null);
  const [menu, setMenu] = useState<Menu | null>(null);
  const [hovered, setHovered] = useState(false);
  const [editingVar, setEditingVar] = useState<{
    name: string;
    value: string;
    scope: 'environment' | 'collection' | 'global';
  } | null>(null);
  const [savingVar, setSavingVar] = useState(false);

  const environments = useWorkspaceStore((s) => s.snapshot?.environments);
  const activeEnvId = useWorkspaceStore((s) => s.activeEnvId);
  const collections = useWorkspaceStore((s) => s.snapshot?.collections);
  const transport = useWorkspaceStore((s) => s.transport);
  const refreshSnapshot = useWorkspaceStore((s) => s.refreshSnapshot);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const templateVars = extractVariableNames(value);
  const allSuggestions =
    templateVars.length > 0
      ? collectVariableSuggestions(
          environments ?? [],
          activeEnvId,
          collections?.find((c) => c.id === collectionId),
        )
      : [];

  const lookupVar = (name: string) => {
    const activeEnv = environments?.find((e) => e.id === activeEnvId);
    const activeRow = activeEnv?.variables.find(
      (v) => v.enabled && v.key === name,
    );
    if (activeRow) {
      return {
        defined: true,
        value: activeRow.isSecret ? '••••••••' : activeRow.value,
        rawValue: activeRow.value,
        scope: 'environment' as const,
        isSecret: Boolean(activeRow.isSecret),
      };
    }

    const collectionRow = collections
      ?.find((c) => c.id === collectionId)
      ?.variables.find((v) => v.enabled && v.key === name);
    if (collectionRow) {
      return {
        defined: true,
        value: collectionRow.isSecret ? '••••••••' : collectionRow.value,
        rawValue: collectionRow.value,
        scope: 'collection' as const,
        isSecret: Boolean(collectionRow.isSecret),
      };
    }

    const globalEnv = environments?.find((e) => e.isGlobal);
    const globalRow = globalEnv?.variables.find(
      (v) => v.enabled && v.key === name,
    );
    if (globalRow) {
      return {
        defined: true,
        value: globalRow.isSecret ? '••••••••' : globalRow.value,
        rawValue: globalRow.value,
        scope: 'global' as const,
        isSecret: Boolean(globalRow.isSecret),
      };
    }

    const found = allSuggestions.find((s) => s.name === name);
    return {
      defined: Boolean(found),
      value: found?.hint ?? '',
      rawValue: '',
      scope: 'environment' as const,
      isSecret: false,
    };
  };

  const handleSaveVar = async () => {
    if (!editingVar || !transport) return;

    const upsert = (rows: KeyValue[]): KeyValue[] =>
      rows.some((v) => v.key === editingVar.name)
        ? rows.map((v) =>
            v.key === editingVar.name
              ? { ...v, value: editingVar.value, enabled: true }
              : v,
          )
        : [
            ...rows,
            {
              id: `kv-${crypto.randomUUID()}`,
              key: editingVar.name,
              value: editingVar.value,
              enabled: true,
            },
          ];

    setSavingVar(true);
    try {
      let where: string;

      if (editingVar.scope === 'collection') {
        const col = collections?.find((c) => c.id === collectionId);

        if (!col) {
          showToast('This request is not in a collection yet.', 'error');

          return;
        }

        await transport.saveCollection({
          ...col,
          variables: upsert(col.variables),
        });
        where = `the collection "${col.name}"`;
      } else if (editingVar.scope === 'global') {
        // The Globals are created the first time something is saved to them.
        const globalEnv = environments?.find((e) => e.isGlobal) ?? {
          id: '',
          name: 'Globals',
          isGlobal: true,
          variables: [],
          updatedAt: new Date().toISOString(),
        };

        await transport.saveEnvironment({
          ...globalEnv,
          variables: upsert(globalEnv.variables),
        });
        where = 'Globals';
      } else {
        const env = environments?.find(
          (e) => e.id === activeEnvId && !e.isGlobal,
        );

        if (!env) {
          showToast('Select an active environment first.', 'error');

          return;
        }

        await transport.saveEnvironment({
          ...env,
          variables: upsert(env.variables),
        });
        where = `the environment "${env.name}"`;
      }

      await refreshSnapshot();
      setEditingVar(null);
      showToast(`Saved {{${editingVar.name}}} to ${where}`, 'success');
    } catch (err) {
      showToast(errorMessage(err, 'Could not save variable'), 'error');
    } finally {
      setSavingVar(false);
    }
  };

  // Clicking anywhere outside closes the value editor, like the highlight does.
  const editorOpen = editingVar !== null;
  useEffect(() => {
    if (!editorOpen) return;

    const onMouseDown = (e: MouseEvent) => {
      if (!wrapRef.current?.contains(e.target as Node)) setEditingVar(null);
    };

    document.addEventListener('mousedown', onMouseDown);
    return () => {
      document.removeEventListener('mousedown', onMouseDown);
    };
  }, [editorOpen]);

  // Restore the caret after React applied the inserted text.
  const placeCaret = useEffectEvent(() => {
    const caret = pendingCaret.current;

    if (caret !== null && inputRef.current) {
      inputRef.current.setSelectionRange(caret, caret);
    }

    pendingCaret.current = null;
  });

  useEffect(() => {
    placeCaret();
  }, [value]);

  const refreshMenu = (text: string, caret: number | null) => {
    const open = caret === null ? null : findOpenTemplate(text, caret);

    if (!open) {
      setMenu(null);

      return;
    }

    const all = collectVariableSuggestions(
      environments ?? [],
      activeEnvId,
      collections?.find((c) => c.id === collectionId),
    );
    const items = filterSuggestions(all, open.prefix);

    setMenu(items.length === 0 ? null : { open, items, active: 0 });
  };

  const accept = (item: VariableSuggestion) => {
    if (!menu || !inputRef.current) return;

    const caret = inputRef.current.selectionStart ?? value.length;
    const applied = applySuggestion(value, caret, menu.open, item.name);

    pendingCaret.current = applied.caret;
    onValueChange(applied.text);
    setMenu(null);
  };

  const handleChange = (e: ChangeEvent<HTMLInputElement>) => {
    onValueChange(e.target.value);
    refreshMenu(e.target.value, e.target.selectionStart);
  };

  const handleKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    onKeyDown?.(e);

    if (!menu || e.defaultPrevented) return;

    const count = menu.items.length;

    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();

      const step = e.key === 'ArrowDown' ? 1 : -1;

      setMenu({ ...menu, active: (menu.active + step + count) % count });
    } else if (e.key === 'Enter' || e.key === 'Tab') {
      const item = menu.items[menu.active];

      if (item) {
        e.preventDefault();
        accept(item);
      }
    } else if (e.key === 'Escape') {
      e.preventDefault();
      e.stopPropagation();
      setMenu(null);
    }
  };

  const activeId = menu ? `${listId}-${String(menu.active)}` : undefined;

  return (
    <div
      ref={wrapRef}
      className="relative min-w-0 flex-1"
      onMouseEnter={() => {
        setHovered(true);
      }}
      onMouseLeave={() => {
        setHovered(false);
      }}
    >
      <input
        {...rest}
        ref={inputRef}
        type="text"
        value={value}
        onChange={handleChange}
        onKeyDown={handleKeyDown}
        onBlur={(e) => {
          setMenu(null);
          onBlur?.(e);
        }}
        onClick={(e) => {
          refreshMenu(value, e.currentTarget.selectionStart);
        }}
        role="combobox"
        aria-autocomplete="list"
        aria-expanded={menu !== null}
        aria-controls={menu ? listId : undefined}
        aria-activedescendant={activeId}
        autoComplete="off"
        spellCheck={false}
        className={className ? className : inputClassName('bare')}
      />

      {menu && (
        <ul
          id={listId}
          role="listbox"
          aria-label="Variables"
          className="absolute top-full left-0 z-30 mt-1 max-h-52 w-72 max-w-full overflow-y-auto rounded-md border border-line bg-sunken py-1 text-xs shadow-lg"
        >
          {menu.items.map((item, index) => (
            <li
              key={item.name}
              id={`${listId}-${String(index)}`}
              role="option"
              aria-selected={index === menu.active}
              // mousedown, not click: the input must keep focus until the choice is made.
              onMouseDown={(e) => {
                e.preventDefault();
                accept(item);
              }}
              onMouseEnter={() => {
                setMenu({ ...menu, active: index });
              }}
              className={`flex cursor-pointer items-center justify-between gap-3 px-2.5 py-1 ${
                index === menu.active ? 'bg-accent/15 text-ink' : 'text-muted'
              }`}
            >
              <span className="truncate font-mono">{item.name}</span>
              <span className="shrink-0 text-[10px] text-subtle">
                {item.hint ?? SOURCE_LABEL[item.source]}
              </span>
            </li>
          ))}
        </ul>
      )}
      {templateVars.length > 0 && (hovered || editingVar !== null) && !menu && (
        <VariableHoverPopover
          hasCollection={Boolean(
            collections?.some((c) => c.id === collectionId),
          )}
          templateVars={templateVars}
          editingVar={editingVar}
          savingVar={savingVar}
          lookupVar={lookupVar}
          onSelectVar={setEditingVar}
          onSave={() => {
            void handleSaveVar();
          }}
        />
      )}
    </div>
  );
}
