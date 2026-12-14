/**
 * Core types, naming helpers, value/path parsers, and validation for the visual test builder.
 */

export type TestTarget =
  | { kind: 'status' }
  | { kind: 'time' }
  | { kind: 'size' }
  | { kind: 'header'; name: string }
  | { kind: 'body'; path: string }
  | { kind: 'bodyText' };

export type TestOperator =
  | 'equals'
  | 'notEquals'
  | 'greaterThan'
  | 'lessThan'
  | 'atLeast'
  | 'atMost'
  | 'contains'
  | 'notContains'
  | 'matches'
  | 'exists'
  | 'notExists'
  | 'isType'
  | 'hasLength'
  | 'oneOf'
  | 'matchesSchema';

export interface BuilderTest {
  id: string;
  /** Empty means "name it after what it checks". */
  name: string;
  enabled: boolean;
  target: TestTarget;
  operator: TestOperator;
  /** Text typed by the user; how it is read depends on the operator. */
  value: string;
}

export const OPERATOR_LABEL: Record<TestOperator, string> = {
  equals: 'equals',
  notEquals: 'does not equal',
  greaterThan: 'is greater than',
  lessThan: 'is less than',
  atLeast: 'is at least',
  atMost: 'is at most',
  contains: 'contains',
  notContains: 'does not contain',
  matches: 'matches pattern',
  exists: 'exists',
  notExists: 'does not exist',
  isType: 'is of type',
  hasLength: 'has length',
  oneOf: 'is one of',
  matchesSchema: 'matches JSON Schema',
};

const NUMBER_OPS: readonly TestOperator[] = [
  'equals',
  'notEquals',
  'greaterThan',
  'lessThan',
  'atLeast',
  'atMost',
  'oneOf',
];
const TEXT_OPS: readonly TestOperator[] = [
  'equals',
  'notEquals',
  'contains',
  'notContains',
  'matches',
  'exists',
  'notExists',
  'hasLength',
  'oneOf',
];
const ANY_OPS: readonly TestOperator[] = [
  'equals',
  'notEquals',
  'greaterThan',
  'lessThan',
  'atLeast',
  'atMost',
  'contains',
  'notContains',
  'matches',
  'exists',
  'notExists',
  'isType',
  'hasLength',
  'oneOf',
  'matchesSchema',
];

/** Operators that make sense for a target (the builder only offers these). */
export function operatorsFor(target: TestTarget): readonly TestOperator[] {
  switch (target.kind) {
    case 'status':
    case 'time':
    case 'size':
      return NUMBER_OPS;
    case 'header':
    case 'bodyText':
      return TEXT_OPS;
    case 'body':
      return ANY_OPS;
  }
}

/** Operators that take no value. */
export function needsValue(op: TestOperator): boolean {
  return op !== 'exists' && op !== 'notExists';
}

/** Maps a schema field type such as `integer` or `string | null` to one the "is of type" check offers. */
export function typeNameFromField(fieldType: string): string | null {
  const first = fieldType
    .split('|')
    .map((part) => part.trim())
    .find((part) => part !== '' && part !== 'null');

  if (first === undefined) return fieldType.includes('null') ? 'null' : null;

  const name = first === 'integer' ? 'number' : first;

  return (TYPE_NAMES as readonly string[]).includes(name) ? name : null;
}

export const TYPE_NAMES = [
  'string',
  'number',
  'boolean',
  'object',
  'array',
  'null',
] as const;

/** "201" → 201, "true" → true, "\"x\"" → "x", anything that is not JSON → the text itself. */
export function readValue(text: string): unknown {
  const trimmed = text.trim();

  if (trimmed === '') return '';

  try {
    return JSON.parse(trimmed) as unknown;
  } catch {
    return text;
  }
}

/** Header values and body text are always text, so "200" in a header is the text "200", not a number. */
export function isTextTarget(target: TestTarget): boolean {
  return target.kind === 'header' || target.kind === 'bodyText';
}

/** A list: JSON array text, or comma separated values. */
export function readList(text: string): unknown[] {
  const trimmed = text.trim();

  if (trimmed.startsWith('[')) {
    try {
      const parsed = JSON.parse(trimmed) as unknown;

      if (Array.isArray(parsed)) return parsed as unknown[];
    } catch {
      // fall through to the comma form
    }
  }

  return trimmed === ''
    ? []
    : trimmed.split(',').map((part) => readValue(part.trim()));
}

/** U+2028/U+2029 are line terminators to some JavaScript engines, even inside a string. */
export function escapeSeparators(text: string): string {
  return text.replace(/\u2028/g, '\\u2028').replace(/\u2029/g, '\\u2029');
}

/** The text of a JavaScript value as source code. */
export function literal(value: unknown): string {
  // JSON.stringify gives undefined (not a string) for undefined and functions.
  const text: unknown = JSON.stringify(value);

  return typeof text === 'string' ? escapeSeparators(text) : 'undefined';
}

export const IDENT = /^[A-Za-z_$][\w$]*$/;

/** "data.items[0].id" or "$.data.items[0].id" → ["data", "items", 0, "id"]. */
export function parsePath(path: string): (string | number)[] {
  const out: (string | number)[] = [];
  const text = path.trim().replace(/^\$\.?/, '');
  const re = /([^.[\]]+)|\[(\d+)\]|\["([^"]*)"\]|\['([^']*)'\]/g;
  let m: RegExpExecArray | null;

  while ((m = re.exec(text)) !== null) {
    if (m[1] !== undefined) out.push(m[1]);
    else if (m[2] !== undefined) out.push(Number(m[2]));
    else out.push(m[3] || m[4] || '');
  }

  return out;
}

/** The path in the form the builder shows. */
function formatPath(path: string): string {
  return parsePath(path).reduce<string>((acc, part) => {
    if (typeof part === 'number') return `${acc}[${String(part)}]`;
    const piece = IDENT.test(part) ? part : `["${part}"]`;

    return acc === ''
      ? piece
      : IDENT.test(part)
        ? `${acc}.${piece}`
        : `${acc}${piece}`;
  }, '');
}

function targetLabel(target: TestTarget): string {
  switch (target.kind) {
    case 'status':
      return 'status';
    case 'time':
      return 'response time';
    case 'size':
      return 'response size';
    case 'header':
      return `header ${target.name.trim() || '(name)'}`;
    case 'body':
      return `body ${formatPath(target.path) || '(field)'}`;
    case 'bodyText':
      return 'body text';
  }
}

/** The name used when the user left the name empty, e.g. "status equals 201". */
export function autoName(
  test: Pick<BuilderTest, 'target' | 'operator' | 'value'>,
): string {
  const label = `${targetLabel(test.target)} ${OPERATOR_LABEL[test.operator]}`;

  return needsValue(test.operator) && test.value.trim() !== ''
    ? `${label} ${test.value.trim()}`
    : label;
}

export function testName(test: BuilderTest): string {
  return test.name.trim() || autoName(test);
}

let counter = 0;

export function newTest(over: Partial<BuilderTest> = {}): BuilderTest {
  counter += 1;

  return {
    id: `t${String(Date.now())}-${String(counter)}`,
    name: '',
    enabled: true,
    target: { kind: 'status' },
    operator: 'equals',
    value: '200',
    ...over,
  };
}

const NUMERIC_OPS: readonly TestOperator[] = [
  'greaterThan',
  'lessThan',
  'atLeast',
  'atMost',
  'hasLength',
];

/**
 * What is wrong with a test's inputs, in words for the user, or null when it is fine. The
 * builder shows this under the row; the generated code for an invalid test fails with a clear
 * message when it runs instead of quietly checking the wrong thing.
 */
export function validateTest(test: BuilderTest): string | null {
  const { target, operator, value } = test;

  if (target.kind === 'header' && target.name.trim() === '') {
    return 'Enter the header name.';
  }

  if (!needsValue(operator)) return null;

  if (
    NUMERIC_OPS.includes(operator) &&
    (value.trim() === '' || Number.isNaN(Number(value)))
  ) {
    return 'Enter a number.';
  }

  // Status, time and size are numbers, so what they are compared with must be too.
  if (
    target.kind === 'status' ||
    target.kind === 'time' ||
    target.kind === 'size'
  ) {
    const items =
      operator === 'oneOf'
        ? readList(value)
        : operator === 'equals' || operator === 'notEquals'
          ? [readValue(value)]
          : [];

    if (items.some((item) => typeof item !== 'number')) {
      return operator === 'oneOf'
        ? 'Enter numbers separated by commas.'
        : 'Enter a number.';
    }
  }

  if (operator === 'matches') {
    if (value === '') return 'Enter a pattern.';

    try {
      new RegExp(value);
    } catch {
      return 'This is not a valid regular expression.';
    }

    if (usesUnsupportedRegexFeature(value)) {
      return 'Look-ahead, look-behind and back-references are not supported; the pattern runs on a safe engine.';
    }
  }

  if (operator === 'oneOf' && readList(value).length === 0)
    return 'Enter the allowed values, separated by commas.';

  if (operator === 'matchesSchema') {
    try {
      const parsed: unknown = JSON.parse(value);

      if (
        typeof parsed !== 'object' ||
        parsed === null ||
        Array.isArray(parsed)
      ) {
        return 'The schema must be a JSON object.';
      }
    } catch {
      return 'The schema is not valid JSON.';
    }
  }

  if (
    operator === 'isType' &&
    !(TYPE_NAMES as readonly string[]).includes(value.trim())
  ) {
    return 'Pick a type.';
  }

  return null;
}

/**
 * Whether a pattern uses look-ahead, look-behind or a back-reference, which the safe regex engine
 * does not have. Escaped characters and character classes are skipped, so `\\1` (a literal
 * backslash and a 1) and `[(?=]` are fine.
 */
export function usesUnsupportedRegexFeature(pattern: string): boolean {
  let inClass = false;

  for (let i = 0; i < pattern.length; i++) {
    const c = pattern[i];

    if (c === '\\') {
      const next = pattern[i + 1] ?? '';

      if (!inClass && (/[1-9]/.test(next) || next === 'k')) return true;

      i += 1; // the escaped character is a literal
    } else if (inClass) {
      if (c === ']') inClass = false;
    } else if (c === '[') {
      inClass = true;
    } else if (c === '(' && pattern[i + 1] === '?') {
      const next = pattern[i + 2];

      if (next === '=' || next === '!') return true;
      if (next === '<' && (pattern[i + 3] === '=' || pattern[i + 3] === '!'))
        return true;
    }
  }

  return false;
}
