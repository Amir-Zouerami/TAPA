import {
  IDENT,
  literal,
  readList,
  testName,
  readValue,
  parsePath,
  isTextTarget,
  type TestTarget,
  escapeSeparators,
  type BuilderTest,
} from './testBuilderTypes';

export const BLOCK_START =
  '// >>> TAPA tests (written by the test builder; the builder reads this block back)';
export const BLOCK_END = '// <<< TAPA tests';
export const MARKER = '// @test ';

type StoredTest = Omit<BuilderTest, 'id'>;

function valueOf(test: Pick<BuilderTest, 'target' | 'value'>): unknown {
  return isTextTarget(test.target) ? test.value : readValue(test.value);
}

function listOf(test: Pick<BuilderTest, 'target' | 'value'>): unknown[] {
  const list = readList(test.value);

  return isTextTarget(test.target)
    ? list.map((item) => (typeof item === 'string' ? item : JSON.stringify(item)))
    : list;
}

/** The JavaScript that reads a path from the response body without throwing on a missing part. */
function bodyAccessor(path: string): string {
  let code = 'Tapa.response.json()';

  for (const part of parsePath(path)) {
    if (typeof part === 'number') code += `?.[${String(part)}]`;
    else if (IDENT.test(part)) code += `?.${part}`;
    else code += `?.[${literal(part)}]`;
  }

  return code;
}

function actualExpression(target: TestTarget): string {
  switch (target.kind) {
    case 'status':
      return 'Tapa.response.status';
    case 'time':
      return 'Tapa.response.time';
    case 'size':
      return 'Tapa.response.size';
    case 'header':
      return `Tapa.response.headers[${literal(target.name.trim().toLowerCase())}]`;
    case 'body':
      return bodyAccessor(target.path);
    case 'bodyText':
      return 'Tapa.response.body';
  }
}

/** The assertion line(s) for one test. Pure: the same test always gives the same code. */
function assertion(test: BuilderTest): string {
  const actual = actualExpression(test.target);
  const v = valueOf(test);
  const expect = `Tapa.expect(${actual})`;

  switch (test.operator) {
    case 'equals':
    case 'notEquals': {
      const not = test.operator === 'notEquals' ? '.not' : '';
      const primitive = typeof v !== 'object' || v === null;

      return `${expect}${not}.${primitive ? 'toBe' : 'toEqual'}(${literal(v)});`;
    }
    case 'greaterThan':
      return `${expect}.toBeGreaterThan(${literal(Number(v))});`;
    case 'lessThan':
      return `${expect}.toBeLessThan(${literal(Number(v))});`;
    case 'atLeast':
      return `${expect}.toBeGreaterThanOrEqual(${literal(Number(v))});`;
    case 'atMost':
      return `${expect}.toBeLessThanOrEqual(${literal(Number(v))});`;
    case 'contains':
      return `${expect}.toContain(${literal(v)});`;
    case 'notContains':
      return `${expect}.not.toContain(${literal(v)});`;
    case 'matches':
      return `${expect}.toMatch(new RegExp(${literal(test.value)}));`;
    case 'exists':
      return `${expect}.toBeDefined();`;
    case 'notExists':
      return `${expect}.toBeUndefined();`;
    case 'isType': {
      const type = test.value.trim();

      if (type === 'array')
        return `Tapa.expect(Array.isArray(${actual})).toBe(true);`;
      if (type === 'null') return `${expect}.toBeNull();`;

      return `${expect}.toBeTypeOf(${literal(type)});`;
    }
    case 'hasLength':
      return `${expect}.toHaveLength(${literal(Number(v))});`;
    case 'oneOf':
      return `${expect}.toBeOneOf(${literal(listOf(test))});`;
    case 'matchesSchema': {
      let schema: unknown = {};

      try {
        schema = JSON.parse(test.value) as unknown;
      } catch {
        schema = {};
      }

      return `${expect}.toMatchSchema(${literal(schema)});`;
    }
  }
}

/** The code the builder writes for a test (its `Tapa.test` block, or a note when disabled). */
export function generateCode(test: BuilderTest): string {
  const name = literal(testName(test));

  if (!test.enabled) return `// (disabled) Tapa.test(${name}, ...)`;

  return `Tapa.test(${name}, () => {\n  ${assertion(test)}\n});`;
}

function metaLine(test: BuilderTest): string {
  const stored: StoredTest = {
    name: test.name,
    enabled: test.enabled,
    target: test.target,
    operator: test.operator,
    value: test.value,
  };

  // U+2028/U+2029 end a JavaScript line comment, so they must be escaped in the metadata line.
  const json = escapeSeparators(JSON.stringify(stored));

  return `${MARKER}${json}`;
}

/** Writes tests and custom code back into one script: custom code first, then the block. */
export function composeScript(
  tests: readonly BuilderTest[],
  custom: string,
): string {
  const head = custom.trim();

  if (tests.length === 0) return head === '' ? '' : `${head}\n`;

  const block = [
    BLOCK_START,
    ...tests.flatMap((t) => [metaLine(t), generateCode(t)]),
    BLOCK_END,
  ].join('\n');

  return head === '' ? `${block}\n` : `${head}\n\n${block}\n`;
}
