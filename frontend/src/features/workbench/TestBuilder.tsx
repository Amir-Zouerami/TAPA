import { Plus, Trash2, ArrowUp, ArrowDown } from 'lucide-react';

import { Input } from '@/shared/ui/Input';
import { Switch } from '@/shared/ui/Switch';
import { EmptyState } from '@/shared/ui/EmptyState';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import { Button, ActionButton } from '@/shared/ui/Button';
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
        <EmptyState variant="prose">
          No tests yet. Add one below, or start from a common check.
        </EmptyState>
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
        <Button
          leadingIcon={<Plus className="h-3.5 w-3.5" />}
          onClick={() => {
            onChange([...tests, newTest()]);
          }}
          size="sm"
        >
          Add test
        </Button>

        {QUICK_TESTS.map((q) => (
          <ActionButton
            key={q.label}
            className="rounded-full bg-sunken px-2.5 py-1 text-[11.5px] font-semibold text-muted transition-colors hover:text-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/60"
            onClick={() => {
              onChange([...tests, q.make()]);
            }}
          >
            + {q.label}
          </ActionButton>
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
        <Switch
          checked={test.enabled}
          label={`${test.enabled ? 'Disable' : 'Enable'} test ${label}`}
          onChange={(enabled) => {
            onEdit((t) => ({ ...t, enabled }));
          }}
        />

        <Input
          variant="workbench"
          type="text"
          aria-label="Test name"
          value={test.name}
          placeholder={label}
          onChange={(e) => {
            onEdit((t) => ({ ...t, name: e.target.value }));
          }}
          className="min-w-0 flex-1 !font-sans text-[13px] font-semibold"
        />

        <ActionButton
          aria-label="Move test up"
          disabled={!canUp}
          onClick={() => {
            onMove(-1);
          }}
          className="rounded p-1 text-muted hover:text-ink disabled:opacity-30"
        >
          <ArrowUp className="h-3.5 w-3.5" />
        </ActionButton>
        <ActionButton
          aria-label="Move test down"
          disabled={!canDown}
          onClick={() => {
            onMove(1);
          }}
          className="rounded p-1 text-muted hover:text-ink disabled:opacity-30"
        >
          <ArrowDown className="h-3.5 w-3.5" />
        </ActionButton>
        <ActionButton
          aria-label={`Delete test ${label}`}
          onClick={onDelete}
          className="rounded p-1 text-muted hover:text-danger focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/60"
        >
          <Trash2 className="h-3.5 w-3.5" />
        </ActionButton>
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
          <Input
            variant="workbench"
            type="text"
            aria-label="Header name"
            aria-invalid={test.target.name.trim() === ''}
            value={test.target.name}
            placeholder="Content-Type"
            onChange={(e) => {
              onEdit((t) => ({ ...t, target: { kind: 'header', name: e.target.value } }));
            }}
            className="w-44 text-[12.5px]"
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
