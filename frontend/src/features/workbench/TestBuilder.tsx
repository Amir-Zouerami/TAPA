import { Plus, Trash2, ArrowUp, ArrowDown } from 'lucide-react';

import { CustomSelect } from '@/shared/ui/CustomSelect';
import type { ResponseField } from '@/shared/lib/responseSchema';
import {
  newTest,
  testName,
  needsValue,
  validateTest,
  operatorsFor,
  OPERATOR_LABEL,
  type TestTarget,
  type BuilderTest,
  typeNameFromField,
  type TestOperator,
} from '@/shared/lib/testBuilder';

import { fieldClass, buttonSecondary } from './styles';
import { ValueInput, FieldPathInput } from './TestBuilderInputs';

type TargetKind = TestTarget['kind'];

const TARGET_OPTIONS: readonly { value: TargetKind; label: string }[] = [
  { value: 'status', label: 'Status code' },
  { value: 'time', label: 'Response time (ms)' },
  { value: 'size', label: 'Response size (bytes)' },
  { value: 'header', label: 'Header' },
  { value: 'body', label: 'Body field' },
  { value: 'bodyText', label: 'Body text' },
];

const QUICK_TESTS: readonly { label: string; make: () => BuilderTest }[] = [
  { label: 'Status is 200', make: () => newTest({ value: '200' }) },
  {
    label: 'Responds in under 500 ms',
    make: () => newTest({ target: { kind: 'time' }, operator: 'lessThan', value: '500' }),
  },
  {
    label: 'Content-Type is JSON',
    make: () =>
      newTest({
        target: { kind: 'header', name: 'Content-Type' },
        operator: 'contains',
        value: 'json',
      }),
  },
  {
    label: 'A field exists',
    make: () => newTest({ target: { kind: 'body', path: '' }, operator: 'exists', value: '' }),
  },
];

function defaultTarget(kind: TargetKind): TestTarget {
  switch (kind) {
    case 'header':
      return { kind, name: '' };
    case 'body':
      return { kind, path: '' };
    default:
      return { kind };
  }
}

/** The value a freshly chosen operator should start with. */
function defaultValue(op: TestOperator, target: TestTarget): string {
  if (!needsValue(op)) return '';
  if (op === 'isType') return 'string';
  if (op === 'matchesSchema') return '{\n  "type": "object"\n}';
  if (target.kind === 'status') return '200';

  return '';
}

interface TestBuilderProps {
  tests: readonly BuilderTest[];
  onChange: (tests: BuilderTest[]) => void;
  /** Fields of the response (from the OpenAPI schema), for the body field picker. */
  fields: readonly ResponseField[];
}

/** The visual editor for a request's tests: one row per test. */
export function TestBuilder({ tests, onChange, fields }: TestBuilderProps) {
  const replace = (id: string, edit: (t: BuilderTest) => BuilderTest) => {
    onChange(tests.map((t) => (t.id === id ? edit(t) : t)));
  };

  const move = (index: number, delta: number) => {
    const next = [...tests];
    const item = next[index];
    const target = index + delta;

    if (!item || target < 0 || target >= next.length) return;

    next.splice(index, 1);
    next.splice(target, 0, item);
    onChange(next);
  };

  return (
    <div className="flex flex-col gap-3">
      {tests.length === 0 && (
        <p className="text-[12.5px] text-muted">
          No tests yet. Add one below, or start from a common check.
        </p>
      )}

      <ul className="flex flex-col divide-y divide-line">
        {tests.map((test, index) => (
          <TestRow
            key={test.id}
            test={test}
            fields={fields}
            canUp={index > 0}
            canDown={index < tests.length - 1}
            onEdit={(edit) => {
              replace(test.id, edit);
            }}
            onMove={(delta) => {
              move(index, delta);
            }}
            onDelete={() => {
              onChange(tests.filter((t) => t.id !== test.id));
            }}
          />
        ))}
      </ul>

      <div className="flex flex-wrap items-center gap-2">
        <button
          type="button"
          className={buttonSecondary}
          onClick={() => {
            onChange([...tests, newTest()]);
          }}
        >
          <Plus className="h-3.5 w-3.5" />
          Add test
        </button>

        {QUICK_TESTS.map((q) => (
          <button
            key={q.label}
            type="button"
            className="rounded-full bg-sunken px-2.5 py-1 text-[11.5px] font-semibold text-muted transition-colors hover:text-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/60"
            onClick={() => {
              onChange([...tests, q.make()]);
            }}
          >
            + {q.label}
          </button>
        ))}
      </div>
    </div>
  );
}

interface TestRowProps {
  test: BuilderTest;
  fields: readonly ResponseField[];
  canUp: boolean;
  canDown: boolean;
  onEdit: (edit: (t: BuilderTest) => BuilderTest) => void;
  onMove: (delta: number) => void;
  onDelete: () => void;
}

function TestRow({ test, fields, canUp, canDown, onEdit, onMove, onDelete }: TestRowProps) {
  const label = testName(test);
  const operators = operatorsFor(test.target);
  const problem = test.enabled ? validateTest(test) : null;

  const setTarget = (kind: TargetKind) => {
    onEdit((t) => {
      const target = defaultTarget(kind);
      const allowed = operatorsFor(target);
      const operator = allowed.includes(t.operator) ? t.operator : (allowed[0] ?? 'equals');

      return { ...t, target, operator, value: defaultValue(operator, target) };
    });
  };

  const setOperator = (operator: TestOperator) => {
    onEdit((t) => ({ ...t, operator, value: defaultValue(operator, t.target) }));
  };

  return (
    <li className={`flex flex-col gap-2 py-3 ${test.enabled ? '' : 'opacity-60'}`}>
      <div className="flex items-center gap-2">
        <button
          type="button"
          role="switch"
          aria-checked={test.enabled}
          aria-label={`${test.enabled ? 'Disable' : 'Enable'} test ${label}`}
          onClick={() => {
            onEdit((t) => ({ ...t, enabled: !t.enabled }));
          }}
          className={`relative h-5 w-9 shrink-0 rounded-full transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/60 ${test.enabled ? 'bg-accent' : 'bg-line-strong'}`}
        >
          <span
            className={`absolute top-0.5 h-4 w-4 rounded-full bg-white transition-all ${test.enabled ? 'left-[18px]' : 'left-0.5'}`}
          />
        </button>

        <input
          type="text"
          aria-label="Test name"
          value={test.name}
          placeholder={label}
          onChange={(e) => {
            onEdit((t) => ({ ...t, name: e.target.value }));
          }}
          className={`${fieldClass} min-w-0 flex-1 !font-sans text-[13px] font-semibold`}
        />

        <button
          type="button"
          aria-label="Move test up"
          disabled={!canUp}
          onClick={() => {
            onMove(-1);
          }}
          className="rounded p-1 text-muted hover:text-ink disabled:opacity-30"
        >
          <ArrowUp className="h-3.5 w-3.5" />
        </button>
        <button
          type="button"
          aria-label="Move test down"
          disabled={!canDown}
          onClick={() => {
            onMove(1);
          }}
          className="rounded p-1 text-muted hover:text-ink disabled:opacity-30"
        >
          <ArrowDown className="h-3.5 w-3.5" />
        </button>
        <button
          type="button"
          aria-label={`Delete test ${label}`}
          onClick={onDelete}
          className="rounded p-1 text-muted hover:text-danger focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/60"
        >
          <Trash2 className="h-3.5 w-3.5" />
        </button>
      </div>

      <div className="flex flex-wrap items-start gap-2 pl-11">
        <CustomSelect<TargetKind>
          ariaLabel="What to check"
          value={test.target.kind}
          options={TARGET_OPTIONS}
          onChange={setTarget}
          menuMinWidth="200px"
        />

        {test.target.kind === 'header' && (
          <input
            type="text"
            aria-label="Header name"
            aria-invalid={test.target.name.trim() === ''}
            value={test.target.name}
            placeholder="Content-Type"
            onChange={(e) => {
              onEdit((t) => ({ ...t, target: { kind: 'header', name: e.target.value } }));
            }}
            className={`${fieldClass} w-44 text-[12.5px]`}
          />
        )}

        {test.target.kind === 'body' && (
          <FieldPathInput
            value={test.target.path}
            fields={fields}
            onChange={(path, type) => {
              onEdit((t) => {
                const next: BuilderTest = { ...t, target: { kind: 'body', path } };

                // Picking a field tells us its type, so offer the matching check.
                if (type && t.operator === 'isType') {
                  next.value = typeNameFromField(type) ?? t.value;
                }

                return next;
              });
            }}
          />
        )}

        <CustomSelect<TestOperator>
          ariaLabel="Condition"
          value={test.operator}
          options={operators.map((o) => ({ value: o, label: OPERATOR_LABEL[o] }))}
          onChange={setOperator}
          menuMinWidth="190px"
        />

        {needsValue(test.operator) && <ValueInput test={test} onEdit={onEdit} />}
      </div>

      {problem && (
        <p role="alert" className="pl-11 text-[12px] text-danger-ink">
          {problem}
        </p>
      )}
    </li>
  );
}
