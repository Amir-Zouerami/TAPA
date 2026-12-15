import { useState } from 'react';
import { Eye, Plus, EyeOff, Trash2 } from 'lucide-react';

import type { KeyValue } from '@/shared/types/domain';
import { isKeychainValue } from '@/shared/lib/secrets';

import { VariableInput } from './VariableInput';

const VALUE_INPUT =
  'w-full rounded bg-transparent px-1.5 py-1 font-mono text-ink outline-none focus:bg-sunken';

interface KeyValueTableProps {
  rows: KeyValue[];
  onChange: (next: KeyValue[]) => void;
  keyPlaceholder?: string;
  valuePlaceholder?: string;
  allowSecretToggle?: boolean;
  emptyLabel?: string;
  /** Collection whose variables are offered when typing `{{` in a value. */
  collectionId?: string;
}

/**
 * Reusable toggleable key-value editor used for Query Params, Path Params,
 * Headers, Cookies, and Environment Variables.
 */
export function KeyValueTable({
  rows,
  onChange,
  keyPlaceholder = 'Key',
  valuePlaceholder = 'Value',
  allowSecretToggle = false,
  emptyLabel = 'No entries yet',
  collectionId,
}: KeyValueTableProps) {
  const [revealedIds, setRevealedIds] = useState<Record<string, boolean>>({});

  const updateRow = (id: string, patch: Partial<KeyValue>) => {
    onChange(rows.map((r) => (r.id === id ? { ...r, ...patch } : r)));
  };

  const addRow = () => {
    onChange([
      ...rows,
      {
        id: `kv-${crypto.randomUUID().slice(0, 8)}`,
        key: '',
        value: '',
        enabled: true,
      },
    ]);
  };

  const removeRow = (id: string) => {
    onChange(rows.filter((r) => r.id !== id));
  };

  return (
    <div className="flex flex-col gap-1.5">
      {rows.length === 0 ? (
        <div className="py-5 text-center text-[13px] text-muted">
          {emptyLabel}
        </div>
      ) : (
        <div className="overflow-hidden rounded-md border border-line bg-surface">
          <table className="w-full border-collapse text-xs">
            <thead>
              <tr className="border-b border-line bg-sunken/60 text-left text-[11px] font-medium text-subtle">
                <th className="w-8 px-2 py-1.5 text-center">On</th>
                <th className="px-2 py-1.5">{keyPlaceholder}</th>
                <th className="px-2 py-1.5">{valuePlaceholder}</th>
                {allowSecretToggle && (
                  <th className="w-16 px-2 py-1.5 text-center">Secret</th>
                )}
                <th className="w-9 px-2 py-1.5" />
              </tr>
            </thead>
            <tbody>
              {rows.map((row) => {
                const isMasked = Boolean(row.isSecret) && !revealedIds[row.id];
                return (
                  <tr
                    key={row.id}
                    className="border-b border-line/60 last:border-b-0 hover:bg-sunken/40"
                  >
                    <td className="px-2 py-1 text-center">
                      <input
                        type="checkbox"
                        checked={row.enabled}
                        onChange={(e) => {
                          updateRow(row.id, { enabled: e.target.checked });
                        }}
                        className="accent-accent"
                        aria-label={`Enable ${row.key || 'row'}`}
                      />
                    </td>
                    <td className="px-1.5 py-1">
                      <input
                        type="text"
                        value={row.key}
                        placeholder={keyPlaceholder}
                        onChange={(e) => {
                          updateRow(row.id, { key: e.target.value });
                        }}
                        className="w-full rounded bg-transparent px-1.5 py-1 font-mono text-ink outline-none focus:bg-sunken"
                      />
                    </td>
                    <td className="px-1.5 py-1">
                      {Boolean(row.isSecret) && isKeychainValue(row.value) ? (
                        <div className="flex items-center gap-2 px-1.5 py-1">
                          <span
                            role="status"
                            className="min-w-0 flex-1 text-subtle italic"
                          >
                            Stored in keychain
                          </span>
                          <button
                            type="button"
                            onClick={() => {
                              updateRow(row.id, { value: '' });
                            }}
                            aria-label={`Replace stored value of ${row.key || 'row'}`}
                            className="rounded border border-line px-2 py-0.5 text-[11px] text-muted hover:bg-sunken hover:text-ink focus-visible:ring-1 focus-visible:ring-accent focus-visible:outline-none"
                          >
                            Replace
                          </button>
                        </div>
                      ) : (
                        <div className="flex items-center gap-1">
                          {isMasked ? (
                            <input
                              type="password"
                              value={row.value}
                              placeholder={valuePlaceholder}
                              onChange={(e) => {
                                updateRow(row.id, { value: e.target.value });
                              }}
                              className={VALUE_INPUT}
                            />
                          ) : (
                            <VariableInput
                              value={row.value}
                              collectionId={collectionId}
                              placeholder={valuePlaceholder}
                              onValueChange={(value) => {
                                updateRow(row.id, { value });
                              }}
                              className={VALUE_INPUT}
                            />
                          )}
                          {row.isSecret && (
                            <button
                              type="button"
                              onClick={() => {
                                setRevealedIds((prev) => ({
                                  ...prev,
                                  [row.id]: !prev[row.id],
                                }));
                              }}
                              className="rounded p-1 text-subtle hover:bg-sunken hover:text-ink"
                              title={isMasked ? 'Reveal value' : 'Mask value'}
                            >
                              {isMasked ? (
                                <Eye className="h-3.5 w-3.5" />
                              ) : (
                                <EyeOff className="h-3.5 w-3.5" />
                              )}
                            </button>
                          )}
                        </div>
                      )}
                    </td>
                    {allowSecretToggle && (
                      <td className="px-2 py-1 text-center">
                        <input
                          type="checkbox"
                          checked={Boolean(row.isSecret)}
                          onChange={(e) => {
                            updateRow(row.id, { isSecret: e.target.checked });
                          }}
                          className="accent-accent"
                          aria-label={`Secret ${row.key || 'variable'}`}
                        />
                      </td>
                    )}
                    <td className="px-1.5 py-1 text-center">
                      <button
                        type="button"
                        onClick={() => {
                          removeRow(row.id);
                        }}
                        className="rounded p-1 text-subtle hover:bg-rose-500/15 hover:text-rose-400"
                        aria-label="Remove row"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
      <div>
        <button
          type="button"
          onClick={addRow}
          className="inline-flex items-center gap-1 rounded-md border border-line bg-sunken px-2.5 py-1 text-xs font-medium text-muted hover:border-line-strong hover:text-ink"
        >
          <Plus className="h-3.5 w-3.5" />
          Add Row
        </button>
      </div>
    </div>
  );
}
