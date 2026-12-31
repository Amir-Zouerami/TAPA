import { useMemo, useState } from 'react';

import { Input } from '@/shared/ui/Input';
import { Textarea } from '@/shared/ui/Textarea';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import type { ResponseField } from '@/shared/lib/responseSchema';
import {
  TYPE_NAMES,
  validateTest,
  type BuilderTest,
} from '@/shared/lib/testBuilder';


export function ValueInput({
  test,
  onEdit,
}: {
  test: BuilderTest;
  onEdit: (edit: (t: BuilderTest) => BuilderTest) => void;
}) {
  if (test.operator === 'isType') {
    return (
      <CustomSelect
        ariaLabel="Type"
        value={
          (TYPE_NAMES as readonly string[]).includes(test.value)
            ? test.value
            : 'string'
        }
        options={TYPE_NAMES.map((n) => ({ value: n, label: n }))}
        onChange={(value) => {
          onEdit((t) => ({ ...t, value }));
        }}
        menuMinWidth="140px"
      />
    );
  }

  if (test.operator === 'matchesSchema') {
    return (
      <Textarea
        variant="workbench"
        aria-label="JSON Schema"
        value={test.value}
        rows={4}
        spellCheck={false}
        onChange={(e) => {
          onEdit((t) => ({ ...t, value: e.target.value }));
        }}
        className="min-w-64 flex-1 text-[12px]"
      />
    );
  }

  const placeholder =
    test.operator === 'oneOf'
      ? '200, 201'
      : test.operator === 'matches'
        ? '^inv_'
        : 'value';

  return (
    <Input
      variant="workbench"
      type="text"
      aria-label="Value"
      aria-invalid={validateTest(test) !== null}
      value={test.value}
      placeholder={placeholder}
      spellCheck={false}
      onChange={(e) => {
        onEdit((t) => ({ ...t, value: e.target.value }));
      }}
      className="w-48 text-[12.5px]"
    />
  );
}

interface FieldPathInputProps {
  value: string;
  fields: readonly ResponseField[];
  onChange: (path: string, type?: string) => void;
}

/** A field path box that suggests the response's known fields as you type. */
export function FieldPathInput({
  value,
  fields,
  onChange,
}: FieldPathInputProps) {
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(0);

  const matches = useMemo(() => {
    const q = value.trim().toLowerCase();

    return fields
      .filter(
        (f) => f.path !== '' && (q === '' || f.path.toLowerCase().includes(q)),
      )
      .slice(0, 8);
  }, [fields, value]);

  const showMenu = open && matches.length > 0;

  const choose = (field: ResponseField) => {
    onChange(field.path, field.type);
    setOpen(false);
  };

  return (
    <div className="relative">
      <Input
        variant="workbench"
        type="text"
        role="combobox"
        aria-label="Body field"
        aria-expanded={showMenu}
        aria-autocomplete="list"
        value={value}
        placeholder={
          fields.length > 0 ? 'Pick or type a field' : 'data.items[0].id'
        }
        spellCheck={false}
        onFocus={() => {
          setOpen(true);
        }}
        onBlur={() => {
          setOpen(false);
        }}
        onChange={(e) => {
          setOpen(true);
          setActive(0);
          onChange(e.target.value);
        }}
        onKeyDown={(e) => {
          if (!showMenu) return;

          if (e.key === 'ArrowDown') {
            e.preventDefault();
            setActive((a) => Math.min(a + 1, matches.length - 1));
          } else if (e.key === 'ArrowUp') {
            e.preventDefault();
            setActive((a) => Math.max(a - 1, 0));
          } else if (e.key === 'Enter') {
            const field = matches[active];

            if (field) {
              e.preventDefault();
              choose(field);
            }
          } else if (e.key === 'Escape') {
            e.stopPropagation();
            setOpen(false);
          }
        }}
        className="w-56 text-[12.5px]"
      />

      {showMenu && (
        <ul
          role="listbox"
          aria-label="Response fields"
          className="absolute left-0 z-30 mt-1 max-h-60 w-80 overflow-auto rounded-xl border border-line-strong bg-surface p-1 shadow-modal"
        >
          {matches.map((f, i) => (
            <li
              key={f.path}
              role="option"
              aria-selected={i === active}
              onMouseDown={(e) => {
                e.preventDefault();
                choose(f);
              }}
              onMouseEnter={() => {
                setActive(i);
              }}
              className={`flex cursor-pointer items-center justify-between gap-3 rounded-lg px-2.5 py-1.5 text-[12.5px] ${i === active ? 'bg-sunken' : ''}`}
            >
              <span className="min-w-0 truncate font-mono text-ink">
                {f.path}
              </span>
              <span className="shrink-0 font-mono text-[11px] text-muted">
                {f.type}
                {f.required ? '' : '?'}
              </span>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
