import './polyfills.js';

import * as chai from 'chai';
import { diff } from '@vitest/utils/diff';
import { stringify } from '@vitest/utils/display';
import {
  JestAsymmetricMatchers,
  JestChaiExpect,
  JestExtend,
} from '@vitest/expect';

// Take the host functions now and remove them, so scripts cannot see or replace them.
const hostRegexTest = globalThis.__hostRegexTest;
const hostSchemaProblems = globalThis.__hostSchemaProblems;
delete globalThis.__hostRegexTest;
delete globalThis.__hostSchemaProblems;

chai.use(JestExtend);
chai.use(JestChaiExpect);
chai.use(JestAsymmetricMatchers);

// Two matchers are served by the host (Go) instead of JavaScript:
//  - toMatch with a RegExp runs on a linear-time regex engine, so a hostile pattern cannot hang
//    the script (JavaScript regular expressions can backtrack without bound);
//  - toMatchSchema checks JSON Schema, which this engine does not have.
chai.use((_chai, utils) => {
  const add = (name, fn) => utils.addMethod(_chai.Assertion.prototype, name, fn);

  add('toMatch', function (expected) {
    const actual = this._obj;
    if (typeof actual !== 'string') {
      throw new TypeError(`.toMatch() expects to receive a string, but got ${typeof actual}`);
    }
    if (typeof expected !== 'string' && !(expected instanceof RegExp)) {
      throw new TypeError('.toMatch() expects a string or a RegExp');
    }
    const ok =
      typeof expected === 'string'
        ? actual.includes(expected)
        : hostRegexTest(expected.source, expected.flags, actual);
    return this.assert(
      ok,
      'expected #{this} to match #{exp}',
      'expected #{this} not to match #{exp}',
      expected,
      actual,
    );
  });

  add('toBeOneOf', function (options) {
    const actual = this._obj;
    if (!Array.isArray(options)) {
      throw new TypeError('.toBeOneOf() expects an array of options');
    }
    return this.assert(
      options.some((o) => o === actual || Object.is(o, actual)),
      'expected #{this} to be one of #{exp}',
      'expected #{this} not to be one of #{exp}',
      options,
      actual,
    );
  });

  add('toMatchSchema', function (schema) {
    const problems = hostSchemaProblems(this._obj, schema);
    return this.assert(
      problems.length === 0,
      'response does not match the schema: ' + problems.join('; '),
      'expected #{this} not to match the schema',
      schema,
      this._obj,
    );
  });
});

function expect(value, message) {
  return chai.expect(value, message);
}

// expect.any, expect.anything, expect.objectContaining, ... live on chai.expect as
// non-enumerable properties, so copy them by name.
for (const name of Object.getOwnPropertyNames(chai.expect)) {
  if (['length', 'name', 'prototype', 'caller', 'arguments'].includes(name)) continue;
  Object.defineProperty(expect, name, Object.getOwnPropertyDescriptor(chai.expect, name));
}

globalThis.__tapaExpect = expect;

// Turns a failed assertion into plain text for the test report: the message, the expected and
// received values, and a unified diff (no colour codes; the report is shown in our own UI).
const plain = (text) => text;
const DIFF_OPTIONS = {
  aAnnotation: 'Expected',
  bAnnotation: 'Received',
  aColor: plain,
  bColor: plain,
  changeColor: plain,
  commonColor: plain,
  patchColor: plain,
  changeLineTrailingSpaceColor: plain,
  commonLineTrailingSpaceColor: plain,
  truncateAnnotationColor: plain,
  expand: false,
  contextLines: 3,
};

globalThis.__describeFailure = (error) => {
  const out = { name: '', message: '', expected: '', actual: '', diff: '' };

  if (error === null || typeof error !== 'object') {
    out.message = String(error);
    return out;
  }

  out.name = String(error.name || 'Error');
  out.message = String(error.message === undefined ? error : error.message);

  if (error.showDiff !== false && 'expected' in error && 'actual' in error) {
    try {
      out.expected = stringify(error.expected, 10, { maxLength: 2000 });
      out.actual = stringify(error.actual, 10, { maxLength: 2000 });
      out.diff = diff(error.expected, error.actual, DIFF_OPTIONS) || '';
    } catch {
      // A value that cannot be printed or compared just gets no diff.
    }
  }

  return out;
};
