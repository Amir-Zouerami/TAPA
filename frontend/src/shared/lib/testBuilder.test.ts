import ts from 'typescript';
import { it, expect, describe } from 'vitest';

import {
  newTest,
  readList,
  autoName,
  readValue,
  parsePath,
  parseScript,
  BLOCK_START,
  generateCode,
  validateTest,
  operatorsFor,
  composeScript,
  type BuilderTest,
  typeNameFromField,
  usesUnsupportedRegexFeature,
} from './testBuilder';

const t = (over: Partial<BuilderTest>): BuilderTest => newTest(over);

/** A test without its generated id, for comparing what was stored. */
const withoutId = (test: BuilderTest) => ({ ...test, id: '' });

describe('reading values', () => {
  it('understands JSON literals and falls back to text', () => {
    expect(readValue('201')).toBe(201);
    expect(readValue('true')).toBe(true);
    expect(readValue('null')).toBeNull();
    expect(readValue('"x"')).toBe('x');
    expect(readValue('plain text')).toBe('plain text');
    expect(readValue('')).toBe('');
  });

  it('reads lists as JSON or comma separated', () => {
    expect(readList('[200, 201]')).toEqual([200, 201]);
    expect(readList('200, 201, ok')).toEqual([200, 201, 'ok']);
    expect(readList('')).toEqual([]);
  });

  it('reads body paths', () => {
    expect(parsePath('data.items[0].id')).toEqual(['data', 'items', 0, 'id']);
    expect(parsePath('$.data.items[2]')).toEqual(['data', 'items', 2]);
    expect(parsePath('a["b c"].d')).toEqual(['a', 'b c', 'd']);
  });
});

describe('generated code', () => {
  it('checks the status', () => {
    expect(generateCode(t({ value: '201' }))).toBe(
      'Tapa.test("status equals 201", () => {\n  Tapa.expect(Tapa.response.status).toBe(201);\n});',
    );
  });

  it('reads body fields safely', () => {
    const code = generateCode(
      t({ target: { kind: 'body', path: 'data.items[0].id' }, operator: 'exists' }),
    );
    expect(code).toContain('Tapa.response.json()?.data?.items?.[0]?.id');
    expect(code).toContain('.toBeDefined()');
  });

  it('quotes odd keys', () => {
    const code = generateCode(
      t({ target: { kind: 'body', path: 'a["b c"]' }, operator: 'exists' }),
    );
    expect(code).toContain('?.a?.["b c"]');
  });

  it('lower-cases header names', () => {
    const code = generateCode(
      t({ target: { kind: 'header', name: 'Content-Type' }, operator: 'contains', value: 'json' }),
    );
    expect(code).toContain('Tapa.response.headers["content-type"]');
    expect(code).toContain('.toContain("json")');
  });

  it('covers every operator without producing broken code', () => {
    const values: Record<string, string> = {
      isType: 'array',
      matches: '^inv_',
      oneOf: '[200, 201]',
      matchesSchema: '{"type":"object"}',
      hasLength: '3',
      equals: '{"a":1}',
    };

    for (const op of operatorsFor({ kind: 'body', path: 'x' })) {
      const code = generateCode(
        t({ target: { kind: 'body', path: 'x' }, operator: op, value: values[op] ?? '5' }),
      );
      // The code must at least be a syntactically valid function body.
      const out = ts.transpileModule(code, { reportDiagnostics: true });
      expect(out.diagnostics ?? [], code).toEqual([]);
    }
  });

  it('turns a disabled test into a comment, so it never runs', () => {
    expect(generateCode(t({ enabled: false, value: '201' }))).toMatch(/^\/\/ \(disabled\)/);
  });

  it('uses a custom name when given', () => {
    expect(generateCode(t({ name: 'created' }))).toContain('Tapa.test("created"');
    expect(autoName(t({ target: { kind: 'time' }, operator: 'lessThan', value: '500' }))).toBe(
      'response time is less than 500',
    );
  });
});

describe('round trip', () => {
  const tests = [
    t({ value: '201' }),
    t({ target: { kind: 'body', path: 'id' }, operator: 'matches', value: '^inv_' }),
    t({ enabled: false, target: { kind: 'time' }, operator: 'lessThan', value: '500' }),
  ];

  it('reads back what it wrote', () => {
    const script = composeScript(tests, '');
    const parsed = parseScript(script);

    expect(parsed.custom).toBe('');
    expect(parsed.detached).toEqual([]);
    expect(parsed.tests.map(withoutId)).toEqual(tests.map(withoutId));
  });

  it('keeps hand-written code next to the block', () => {
    const custom = 'const r = Tapa.response.json();\nTapa.test("mine", () => {});';
    const script = composeScript(tests, custom);

    expect(script.startsWith(custom)).toBe(true);
    expect(parseScript(script).custom).toBe(custom);
    expect(parseScript(script).tests).toHaveLength(3);
  });

  it('never overwrites code that was edited by hand', () => {
    const script = composeScript(tests, '').replace('.toBe(201)', '.toBe(202)');
    const parsed = parseScript(script);

    expect(parsed.tests).toHaveLength(2);
    expect(parsed.detached).toEqual(['status equals 201']);
    expect(parsed.custom).toContain('.toBe(202)');

    // Writing it back keeps the edited code and still has the other two tests.
    const again = composeScript(parsed.tests, parsed.custom);
    expect(again).toContain('.toBe(202)');
    expect(parseScript(again).tests).toHaveLength(2);
  });

  it('treats a script with no block, or a damaged one, as plain code', () => {
    expect(parseScript('Tapa.test("x", () => {});')).toEqual({
      tests: [],
      custom: 'Tapa.test("x", () => {});',
      detached: [],
    });

    const damaged = `${BLOCK_START}\n// @test {not json\nTapa.test("y", () => {});\n// <<< TAPA tests`;
    const parsed = parseScript(damaged);
    expect(parsed.tests).toEqual([]);
    expect(parsed.custom).toContain('Tapa.test("y"');

    expect(parseScript(`${BLOCK_START}\nno end marker`).custom).toContain('no end marker');
  });

  it('writes nothing for an empty builder and empty script', () => {
    expect(composeScript([], '')).toBe('');
    expect(composeScript([], 'x = 1;')).toBe('x = 1;\n');
  });
});

describe('operators per target', () => {
  it('offers numeric operators for the status and text operators for headers', () => {
    expect(operatorsFor({ kind: 'status' })).toContain('greaterThan');
    expect(operatorsFor({ kind: 'status' })).not.toContain('contains');
    expect(operatorsFor({ kind: 'header', name: 'x' })).toContain('contains');
    expect(operatorsFor({ kind: 'body', path: '' })).toContain('matchesSchema');
  });
});

describe('text targets', () => {
  it('keep header and body-text values as text', () => {
    const header = generateCode(
      t({ target: { kind: 'header', name: 'X-Count' }, operator: 'equals', value: '200' }),
    );
    expect(header).toContain('.toBe("200")');

    const oneOf = generateCode(
      t({ target: { kind: 'header', name: 'X-Count' }, operator: 'oneOf', value: '1, 2' }),
    );
    expect(oneOf).toContain('.toBeOneOf(["1","2"])');

    const contains = generateCode(
      t({ target: { kind: 'bodyText' }, operator: 'contains', value: '404' }),
    );
    expect(contains).toContain('.toContain("404")');
  });

  it('still reads body field values as JSON', () => {
    const code = generateCode(
      t({ target: { kind: 'body', path: 'count' }, operator: 'equals', value: '200' }),
    );
    expect(code).toContain('.toBe(200)');
  });
});

describe('metadata line', () => {
  it('survives line separator characters, which would end a JS comment', () => {
    const odd = t({ name: 'a\u2028b\u2029c', value: '1' });
    const script = composeScript([odd], '');

    const metaLine = script.split('\n').find((l) => l.startsWith('// @test')) ?? '';
    expect(metaLine.includes('\u2028')).toBe(false);
    expect(metaLine.includes('\u2029')).toBe(false);

    expect(script.includes('\u2028')).toBe(false);
    expect(script.includes('\u2029')).toBe(false);

    const parsed = parseScript(script);
    expect(parsed.tests).toHaveLength(1);
    expect(parsed.tests[0]?.name).toBe('a\u2028b\u2029c');
  });
});

describe('validateTest', () => {
  it('accepts a normal test and explains what is wrong otherwise', () => {
    expect(validateTest(t({ value: '201' }))).toBeNull();
    expect(validateTest(t({ operator: 'greaterThan', value: 'abc' }))).toBe('Enter a number.');
    expect(validateTest(t({ operator: 'greaterThan', value: '' }))).toBe('Enter a number.');
    expect(validateTest(t({ target: { kind: 'header', name: '' }, operator: 'exists' }))).toBe(
      'Enter the header name.',
    );
    expect(validateTest(t({ target: { kind: 'body', path: 'x' }, operator: 'matches', value: '(' }))).toContain(
      'valid regular expression',
    );
    expect(validateTest(t({ target: { kind: 'body', path: 'x' }, operator: 'matches', value: 'a(?=b)' }))).toContain(
      'not supported',
    );
    expect(validateTest(t({ target: { kind: 'body', path: 'x' }, operator: 'matchesSchema', value: '{oops' }))).toBe(
      'The schema is not valid JSON.',
    );
    expect(validateTest(t({ target: { kind: 'body', path: 'x' }, operator: 'matchesSchema', value: '[1]' }))).toBe(
      'The schema must be a JSON object.',
    );
    expect(validateTest(t({ target: { kind: 'body', path: 'x' }, operator: 'exists', value: '' }))).toBeNull();
  });
});

describe('Windows line endings', () => {
  it('still reads the block back, and leaves a script without a block as it was', () => {
    const script = composeScript([t({ value: '201' }), t({ target: { kind: 'time' }, operator: 'lessThan', value: '500' })], 'const a = 1;');
    const crlf = script.replace(/\n/g, '\r\n');

    const parsed = parseScript(crlf);
    expect(parsed.detached).toEqual([]);
    expect(parsed.tests).toHaveLength(2);
    expect(parsed.custom).toBe('const a = 1;');

    const plain = 'const a = 1;\r\nconst b = 2;\r\n';
    expect(parseScript(plain).custom).toBe(plain);
  });
});

describe('typeNameFromField', () => {
  it('maps schema types onto the types the check offers', () => {
    expect(typeNameFromField('integer')).toBe('number');
    expect(typeNameFromField('string | null')).toBe('string');
    expect(typeNameFromField('null')).toBe('null');
    expect(typeNameFromField('array')).toBe('array');
    expect(typeNameFromField('any')).toBeNull();
    expect(typeNameFromField('')).toBeNull();
  });
});

describe('more validation', () => {
  it('wants numbers for status, time and size', () => {
    expect(validateTest(t({ operator: 'equals', value: 'abc' }))).toBe('Enter a number.');
    expect(validateTest(t({ operator: 'notEquals', value: '' }))).toBe('Enter a number.');
    expect(validateTest(t({ operator: 'oneOf', value: '200, ok' }))).toBe('Enter numbers separated by commas.');
    expect(validateTest(t({ operator: 'oneOf', value: '200, 201' }))).toBeNull();
    expect(validateTest(t({ target: { kind: 'header', name: 'X' }, operator: 'equals', value: 'abc' }))).toBeNull();
  });
});

describe('usesUnsupportedRegexFeature', () => {
  it('finds look-ahead, look-behind and back-references', () => {
    for (const bad of ['a(?=b)', 'a(?!b)', '(?<=a)b', '(?<!a)b', '(a)\\1', '(?<n>a)\\k<n>']) {
      expect(usesUnsupportedRegexFeature(bad), bad).toBe(true);
    }
  });

  it('leaves escaped characters and character classes alone', () => {
    for (const fine of ['foo\\\\1', '[(?=]', '[\\1]', '^inv_\\d+$', '(?:a|b)', '(?<name>a)', '\\(\\?=']) {
      expect(usesUnsupportedRegexFeature(fine), fine).toBe(false);
    }
  });
});
