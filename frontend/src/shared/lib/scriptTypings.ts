/**
 * Type declarations for the script sandbox, fed to Monaco so `Tapa.` completes
 * in the pre-request and test editors.
 * Mirrors `internal/adapters/scripting` and `scriptApiDocs.ts`; keep them in step.
 */
import fakerCatalog from './fakerCatalog.json';

/** `Tapa.faker`: every generator of the embedded catalog, so completion lists them all. */
function fakerTypings(): string {
  const modules = Object.entries(fakerCatalog.modules)
    .map(
      ([module, methods]) =>
        `  ${module}: {\n${methods
          .map((m) => `    ${m}(...args: any[]): any;`)
          .join('\n')}\n  };`,
    )
    .join('\n');

  return `interface TapaFakerModules {\n${modules}\n}\n\ninterface TapaFaker extends TapaFakerModules {\n  /** Makes later values repeat from run to run. */\n  seed(value: number): void;\n  /** The same generators with Persian (fa) data. */\n  fa: TapaFakerModules & { seed(value: number): void };\n}`;
}

export const SCRIPT_TYPINGS = `
type Encoding = 'hex' | 'base64' | 'base64url';
type HashName = 'md5' | 'sha1' | 'sha256' | 'sha384' | 'sha512';

interface TapaJwtOptions {
  alg?: 'HS256' | 'HS384' | 'HS512';
  header?: Record<string, unknown>;
  /** Seconds until the token expires (sets exp). */
  expiresInSec?: number;
  /** Sets iat to now. */
  issuedAt?: boolean;
}

interface TapaJwtParts {
  header: Record<string, any>;
  payload: Record<string, any>;
}

interface TapaCrypto {
  md5(text: string, encoding?: Encoding): string;
  sha1(text: string, encoding?: Encoding): string;
  sha256(text: string, encoding?: Encoding): string;
  sha384(text: string, encoding?: Encoding): string;
  sha512(text: string, encoding?: Encoding): string;
  hash(algorithm: HashName, text: string, encoding?: Encoding): string;
  hmac(algorithm: HashName, key: string, data: string, encoding?: Encoding): string;
  /** Cryptographically secure random bytes (at most 1024). */
  randomBytes(length: number, encoding?: Encoding): string;
  uuid(): string;
  randomInt(min: number, max: number): number;
  jwt: {
    sign(payload: Record<string, unknown>, secret: string, options?: TapaJwtOptions): string;
    /** Checks signature and expiry; returns the decoded token or throws. */
    verify(token: string, secret: string): TapaJwtParts;
    /** Decodes without verifying anything. */
    decode(token: string): TapaJwtParts;
  };
}

interface TapaEncoding {
  base64Encode(text: string): string;
  base64Decode(text: string): string;
  base64UrlEncode(text: string): string;
  base64UrlDecode(text: string): string;
  hexEncode(text: string): string;
  hexDecode(text: string): string;
  urlEncode(text: string): string;
  urlDecode(text: string): string;
}

interface TapaEnv {
  /** Environment, collection and global variables, in that order of precedence. */
  get(name: string): string;
  /** Saved to the active environment. */
  set(name: string, value: string): void;
  /** Empties a variable; an empty value counts as not set. */
  unset(name: string): void;
  has(name: string): boolean;
  /** Every variable that currently has a value. */
  toObject(): Record<string, string>;
  /** Replaces {{name}} placeholders with variable values; unknown names stay as written. */
  replaceIn(text: string): string;
}

interface TapaSendOptions {
  url: string;
  /** Defaults to GET. */
  method?: string;
  headers?: Record<string, string>;
  body?: string;
}

interface TapaSentResponse {
  readonly status: number;
  readonly statusText: string;
  /** Total time in milliseconds. */
  readonly time: number;
  readonly size: number;
  readonly body: string;
  /** Header names are lower-case. */
  readonly headers: Record<string, string>;
  json<T = any>(): T;
  text(): string;
}

interface PostmanVariables {
  get(name: string): string | undefined;
  set(name: string, value: unknown): void;
  unset(name: string): void;
  has(name: string): boolean;
  toObject(): Record<string, string>;
  replaceIn(text: string): string;
}

interface PostmanHeaders {
  get(name: string): string | undefined;
  has(name: string): boolean;
  toObject(): Record<string, string>;
  each(fn: (header: { key: string; value: string }) => void): void;
  /** Request headers only. */
  add(header: { key: string; value: string } | string): void;
  upsert(header: { key: string; value: string } | string): void;
  remove(name: string): void;
}

interface PostmanResponse {
  readonly code: number;
  readonly status: string;
  readonly responseTime: number;
  readonly responseSize: number;
  readonly headers: PostmanHeaders;
  json<T = any>(): T;
  text(): string;
  readonly to: {
    readonly be: Record<
      | 'ok' | 'success' | 'info' | 'redirection' | 'clientError' | 'serverError' | 'error'
      | 'accepted' | 'badRequest' | 'unauthorized' | 'forbidden' | 'notFound' | 'rateLimited'
      | 'json' | 'html' | 'xml' | 'withBody',
      true
    >;
    readonly have: {
      status(codeOrText: number | string): void;
      header(name: string, value?: string): void;
      body(expected: string | RegExp): void;
      jsonBody(path?: string, value?: unknown): void;
      jsonSchema(schema: object): void;
    };
  };
}

interface PostmanRequest {
  method: string;
  readonly url: {
    toString(): string;
    getHost(): string;
    getPath(): string;
    getQueryString(): string;
    getPathWithQuery(): string;
    update(url: string): void;
    addQueryParams(params: string | { key: string; value: string } | Array<string | { key: string; value: string }>): void;
    removeQueryParams(names: string | string[]): void;
  };
  readonly headers: PostmanHeaders;
  readonly body: { raw: string; readonly mode: 'raw' };
}

/** Postman-compatible API so scripts from exported collections run unchanged. */
interface PostmanApi {
  /** Environment, globals, collection variables and variables are one set in TAPA. */
  readonly environment: PostmanVariables & { name: string };
  readonly globals: PostmanVariables;
  readonly collectionVariables: PostmanVariables;
  readonly variables: PostmanVariables;
  /** Chai-style assertions: pm.expect(x).to.equal(y), .to.have.property('id'), .to.be.an('array'). The Vitest matchers work too. */
  readonly expect: (actual: unknown) => any;
  readonly info: { eventName: 'prerequest' | 'test'; requestName: string; requestId: string; iteration: number; iterationCount: number };
  /** Pre-request scripts. */
  readonly request: PostmanRequest;
  /** Test scripts. */
  readonly response: PostmanResponse;
  test: ((name: string, body: () => void | Promise<unknown>) => void) & { skip(name: string, body?: () => void): void };
  sendRequest(
    request: string | { url: string; method?: string; header?: Array<{ key: string; value: string }> | Record<string, string>; body?: { mode: 'raw' | 'urlencoded'; raw?: string; urlencoded?: Array<{ key: string; value: string }> } | string },
    callback?: (error: Error | null, response?: PostmanResponse) => void,
  ): void;
}

interface TapaRequest {
  readonly method: string;
  readonly url: string;
  readonly body: string;
  readonly headers: Record<string, string>;
  getHeader(name: string): string;
  setHeader(name: string, value: string): void;
  removeHeader(name: string): void;
  setUrl(url: string): void;
  setMethod(method: string): void;
  setBody(body: string): void;
  setQueryParam(name: string, value: string): void;
  removeQueryParam(name: string): void;
  queryString(): string;
}

interface TapaResponse {
  readonly status: number;
  readonly statusText: string;
  /** Total time in milliseconds. */
  readonly time: number;
  readonly size: number;
  readonly body: string;
  /** Header names are lower-case. */
  readonly headers: Record<string, string>;
  /** Parses the body; throws when it is not JSON. Typed from the OpenAPI response schema when the request has one. */
  json<T = TapaResponseBody>(): T;
  /** The body as text. */
  text(): string;
}

/** Vitest/Jest-style assertions. R is what a matcher returns: nothing, or a promise after resolves/rejects. */
interface TapaMatchers<R = void> {
  readonly not: TapaMatchers<R>;
  /** Waits for a promise and asserts on the value it resolves to. */
  readonly resolves: TapaMatchers<Promise<void>>;
  /** Waits for a promise and asserts on the reason it rejects with. */
  readonly rejects: TapaMatchers<Promise<void>>;
  toBe(expected: unknown): R;
  toEqual(expected: unknown): R;
  toStrictEqual(expected: unknown): R;
  /** Every property of expected must match (extra properties are fine). */
  toMatchObject(expected: object | object[]): R;
  toBeTruthy(): R;
  toBeFalsy(): R;
  toBeNull(): R;
  toBeUndefined(): R;
  toBeDefined(): R;
  toBeNaN(): R;
  toBeTypeOf(type: 'string' | 'number' | 'boolean' | 'object' | 'function' | 'undefined' | 'bigint' | 'symbol'): R;
  toBeInstanceOf(constructor: Function): R;
  toBeGreaterThan(n: number): R;
  toBeGreaterThanOrEqual(n: number): R;
  toBeLessThan(n: number): R;
  toBeLessThanOrEqual(n: number): R;
  toBeCloseTo(n: number, digits?: number): R;
  toContain(item: unknown): R;
  toContainEqual(item: unknown): R;
  toHaveLength(length: number): R;
  toBeOneOf(options: unknown[]): R;
  /** A string is a substring match; a RegExp runs on a linear-time engine (no look-ahead or back-references). */
  toMatch(pattern: RegExp | string): R;
  toHaveProperty(path: string | string[], value?: unknown): R;
  toThrow(expected?: string | RegExp | Error): R;
  /** JSON Schema subset: type, required, properties, items, enum, minimum, pattern, allOf/anyOf/oneOf/not... */
  toMatchSchema(schema: Record<string, unknown>): R;
}

interface TapaExpect {
  (actual: unknown, message?: string): TapaMatchers;
  any(constructor: Function): any;
  anything(): any;
  arrayContaining(items: unknown[]): any;
  objectContaining(properties: object): any;
  stringContaining(text: string): any;
  stringMatching(pattern: RegExp | string): any;
  closeTo(n: number, digits?: number): any;
}

${fakerTypings()}

interface TapaGlobal {
  env: TapaEnv;
  /** The same as env. */
  variables: TapaEnv;
  /** Prints to the console panel, like console.log. */
  log(...args: unknown[]): void;
  /** Generated test data: names, addresses, numbers, dates, and Iranian ID helpers under .iran. */
  faker: TapaFaker;
  crypto: TapaCrypto;
  encoding: TapaEncoding;
  /** Pre-request scripts only. */
  request: TapaRequest;
  /** Test scripts only. */
  response: TapaResponse;
  /** Runs a named test. The body may be async; a thrown error or a failed expect fails the test. */
  test(name: string, body: () => void | Promise<unknown>): void;
  expect: TapaExpect;
  /** Sends a request through the app's own HTTP client (proxy, cookies, TLS). At most 10 per script run. */
  sendRequest(options: TapaSendOptions): TapaSentResponse;
}

/** Primary scripting global for pre-request and post-response scripts. */
declare const Tapa: TapaGlobal;
declare const pm: PostmanApi;
declare function btoa(text: string): string;
declare function atob(text: string): string;
`;
