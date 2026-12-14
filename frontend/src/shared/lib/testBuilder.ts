/**
 * The visual test builder's model. A test is "target + operator + value" (for example "status
 * equals 201"). Each one is written into the request's test script as a marked block, so the
 * script stays the single source of truth and everything that runs tests (the app, the
 * collection runner, the CLI) sees plain code.
 *
 * Round trip: the block carries its settings as JSON in a `// @test` comment. When the script is
 * read back, the code under the comment is compared with what the builder would generate. If it
 * still matches, the test shows up in the builder; if someone edited the code by hand, that code
 * is kept as ordinary script text and is never overwritten.
 */
export { parseScript } from './testBuilderParse';
export {
  BLOCK_START,
  generateCode,
  composeScript,
} from './testBuilderGenerate';
export {
  newTest,
  autoName,
  readList,
  testName,
  parsePath,
  readValue,
  needsValue,
  TYPE_NAMES,
  validateTest,
  operatorsFor,
  OPERATOR_LABEL,
  typeNameFromField,
  usesUnsupportedRegexFeature,
  type TestTarget,
  type BuilderTest,
  type TestOperator,
} from './testBuilderTypes';
