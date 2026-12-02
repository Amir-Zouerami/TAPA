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

interface TapaFakerModules {
  airline: {
    aircraftType(...args: any[]): any;
    airline(...args: any[]): any;
    airplane(...args: any[]): any;
    airport(...args: any[]): any;
    flightNumber(...args: any[]): any;
    recordLocator(...args: any[]): any;
    seat(...args: any[]): any;
  };
  animal: {
    bear(...args: any[]): any;
    bird(...args: any[]): any;
    cat(...args: any[]): any;
    cetacean(...args: any[]): any;
    cow(...args: any[]): any;
    crocodilia(...args: any[]): any;
    dog(...args: any[]): any;
    fish(...args: any[]): any;
    horse(...args: any[]): any;
    insect(...args: any[]): any;
    lion(...args: any[]): any;
    petName(...args: any[]): any;
    rabbit(...args: any[]): any;
    rodent(...args: any[]): any;
    snake(...args: any[]): any;
    type(...args: any[]): any;
  };
  book: {
    author(...args: any[]): any;
    format(...args: any[]): any;
    genre(...args: any[]): any;
    publisher(...args: any[]): any;
    series(...args: any[]): any;
    title(...args: any[]): any;
  };
  color: {
    cmyk(...args: any[]): any;
    colorByCSSColorSpace(...args: any[]): any;
    cssSupportedFunction(...args: any[]): any;
    cssSupportedSpace(...args: any[]): any;
    hsl(...args: any[]): any;
    human(...args: any[]): any;
    hwb(...args: any[]): any;
    lab(...args: any[]): any;
    lch(...args: any[]): any;
    rgb(...args: any[]): any;
    space(...args: any[]): any;
  };
  commerce: {
    department(...args: any[]): any;
    isbn(...args: any[]): any;
    price(...args: any[]): any;
    product(...args: any[]): any;
    productAdjective(...args: any[]): any;
    productDescription(...args: any[]): any;
    productMaterial(...args: any[]): any;
    productName(...args: any[]): any;
    upc(...args: any[]): any;
  };
  company: {
    buzzAdjective(...args: any[]): any;
    buzzNoun(...args: any[]): any;
    buzzPhrase(...args: any[]): any;
    buzzVerb(...args: any[]): any;
    catchPhrase(...args: any[]): any;
    catchPhraseAdjective(...args: any[]): any;
    catchPhraseDescriptor(...args: any[]): any;
    catchPhraseNoun(...args: any[]): any;
    name(...args: any[]): any;
  };
  database: {
    collation(...args: any[]): any;
    column(...args: any[]): any;
    engine(...args: any[]): any;
    mongodbObjectId(...args: any[]): any;
    type(...args: any[]): any;
  };
  datatype: {
    boolean(...args: any[]): any;
  };
  date: {
    anytime(...args: any[]): any;
    between(...args: any[]): any;
    betweens(...args: any[]): any;
    birthdate(...args: any[]): any;
    future(...args: any[]): any;
    month(...args: any[]): any;
    past(...args: any[]): any;
    recent(...args: any[]): any;
    soon(...args: any[]): any;
    timeZone(...args: any[]): any;
    weekday(...args: any[]): any;
  };
  finance: {
    accountName(...args: any[]): any;
    accountNumber(...args: any[]): any;
    amount(...args: any[]): any;
    bic(...args: any[]): any;
    bitcoinAddress(...args: any[]): any;
    creditCardCVV(...args: any[]): any;
    creditCardIssuer(...args: any[]): any;
    creditCardNumber(...args: any[]): any;
    currency(...args: any[]): any;
    currencyCode(...args: any[]): any;
    currencyName(...args: any[]): any;
    currencyNumericCode(...args: any[]): any;
    currencySymbol(...args: any[]): any;
    ethereumAddress(...args: any[]): any;
    iban(...args: any[]): any;
    litecoinAddress(...args: any[]): any;
    pin(...args: any[]): any;
    routingNumber(...args: any[]): any;
    transactionDescription(...args: any[]): any;
    transactionType(...args: any[]): any;
  };
  food: {
    adjective(...args: any[]): any;
    description(...args: any[]): any;
    dish(...args: any[]): any;
    ethnicCategory(...args: any[]): any;
    fruit(...args: any[]): any;
    ingredient(...args: any[]): any;
    meat(...args: any[]): any;
    spice(...args: any[]): any;
    vegetable(...args: any[]): any;
  };
  git: {
    branch(...args: any[]): any;
    commitDate(...args: any[]): any;
    commitEntry(...args: any[]): any;
    commitMessage(...args: any[]): any;
    commitSha(...args: any[]): any;
  };
  hacker: {
    abbreviation(...args: any[]): any;
    adjective(...args: any[]): any;
    ingverb(...args: any[]): any;
    noun(...args: any[]): any;
    phrase(...args: any[]): any;
    verb(...args: any[]): any;
  };
  helpers: {
    arrayElement(...args: any[]): any;
    arrayElements(...args: any[]): any;
    enumValue(...args: any[]): any;
    fake(...args: any[]): any;
    fromRegExp(...args: any[]): any;
    maybe(...args: any[]): any;
    multiple(...args: any[]): any;
    mustache(...args: any[]): any;
    objectEntry(...args: any[]): any;
    objectKey(...args: any[]): any;
    objectValue(...args: any[]): any;
    rangeToNumber(...args: any[]): any;
    replaceCreditCardSymbols(...args: any[]): any;
    replaceSymbols(...args: any[]): any;
    shuffle(...args: any[]): any;
    slugify(...args: any[]): any;
    uniqueArray(...args: any[]): any;
    weightedArrayElement(...args: any[]): any;
  };
  image: {
    avatar(...args: any[]): any;
    avatarGitHub(...args: any[]): any;
    dataUri(...args: any[]): any;
    personPortrait(...args: any[]): any;
    url(...args: any[]): any;
    urlLoremFlickr(...args: any[]): any;
    urlPicsumPhotos(...args: any[]): any;
  };
  internet: {
    displayName(...args: any[]): any;
    domainName(...args: any[]): any;
    domainSuffix(...args: any[]): any;
    domainWord(...args: any[]): any;
    email(...args: any[]): any;
    emoji(...args: any[]): any;
    exampleEmail(...args: any[]): any;
    httpMethod(...args: any[]): any;
    httpStatusCode(...args: any[]): any;
    ip(...args: any[]): any;
    ipv4(...args: any[]): any;
    ipv6(...args: any[]): any;
    jwt(...args: any[]): any;
    jwtAlgorithm(...args: any[]): any;
    mac(...args: any[]): any;
    password(...args: any[]): any;
    port(...args: any[]): any;
    protocol(...args: any[]): any;
    url(...args: any[]): any;
    userAgent(...args: any[]): any;
    username(...args: any[]): any;
  };
  iran: {
    bankCard(...args: any[]): any;
    landline(...args: any[]): any;
    mobile(...args: any[]): any;
    nationalId(...args: any[]): any;
    postalCode(...args: any[]): any;
    sheba(...args: any[]): any;
    toPersianDigits(...args: any[]): any;
  };
  location: {
    buildingNumber(...args: any[]): any;
    cardinalDirection(...args: any[]): any;
    city(...args: any[]): any;
    continent(...args: any[]): any;
    country(...args: any[]): any;
    countryCode(...args: any[]): any;
    county(...args: any[]): any;
    direction(...args: any[]): any;
    language(...args: any[]): any;
    latitude(...args: any[]): any;
    longitude(...args: any[]): any;
    nearbyGPSCoordinate(...args: any[]): any;
    ordinalDirection(...args: any[]): any;
    postalAddress(...args: any[]): any;
    secondaryAddress(...args: any[]): any;
    state(...args: any[]): any;
    street(...args: any[]): any;
    streetAddress(...args: any[]): any;
    timeZone(...args: any[]): any;
    zipCode(...args: any[]): any;
  };
  lorem: {
    lines(...args: any[]): any;
    paragraph(...args: any[]): any;
    paragraphs(...args: any[]): any;
    sentence(...args: any[]): any;
    sentences(...args: any[]): any;
    slug(...args: any[]): any;
    text(...args: any[]): any;
    word(...args: any[]): any;
    words(...args: any[]): any;
  };
  music: {
    album(...args: any[]): any;
    artist(...args: any[]): any;
    genre(...args: any[]): any;
    songName(...args: any[]): any;
  };
  number: {
    bigInt(...args: any[]): any;
    binary(...args: any[]): any;
    float(...args: any[]): any;
    hex(...args: any[]): any;
    int(...args: any[]): any;
    octal(...args: any[]): any;
    romanNumeral(...args: any[]): any;
  };
  person: {
    bio(...args: any[]): any;
    firstName(...args: any[]): any;
    fullName(...args: any[]): any;
    gender(...args: any[]): any;
    jobArea(...args: any[]): any;
    jobDescriptor(...args: any[]): any;
    jobTitle(...args: any[]): any;
    jobType(...args: any[]): any;
    lastName(...args: any[]): any;
    middleName(...args: any[]): any;
    prefix(...args: any[]): any;
    sex(...args: any[]): any;
    sexType(...args: any[]): any;
    suffix(...args: any[]): any;
    zodiacSign(...args: any[]): any;
  };
  phone: {
    imei(...args: any[]): any;
    number(...args: any[]): any;
  };
  science: {
    chemicalElement(...args: any[]): any;
    unit(...args: any[]): any;
  };
  string: {
    alpha(...args: any[]): any;
    alphanumeric(...args: any[]): any;
    binary(...args: any[]): any;
    fromCharacters(...args: any[]): any;
    hexadecimal(...args: any[]): any;
    nanoid(...args: any[]): any;
    numeric(...args: any[]): any;
    octal(...args: any[]): any;
    sample(...args: any[]): any;
    symbol(...args: any[]): any;
    ulid(...args: any[]): any;
    uuid(...args: any[]): any;
  };
  system: {
    commonFileExt(...args: any[]): any;
    commonFileName(...args: any[]): any;
    commonFileType(...args: any[]): any;
    cron(...args: any[]): any;
    directoryPath(...args: any[]): any;
    fileExt(...args: any[]): any;
    fileName(...args: any[]): any;
    filePath(...args: any[]): any;
    fileType(...args: any[]): any;
    mimeType(...args: any[]): any;
    networkInterface(...args: any[]): any;
    semver(...args: any[]): any;
  };
  vehicle: {
    bicycle(...args: any[]): any;
    color(...args: any[]): any;
    fuel(...args: any[]): any;
    manufacturer(...args: any[]): any;
    model(...args: any[]): any;
    type(...args: any[]): any;
    vehicle(...args: any[]): any;
    vin(...args: any[]): any;
    vrm(...args: any[]): any;
  };
  word: {
    adjective(...args: any[]): any;
    adverb(...args: any[]): any;
    conjunction(...args: any[]): any;
    interjection(...args: any[]): any;
    noun(...args: any[]): any;
    preposition(...args: any[]): any;
    sample(...args: any[]): any;
    verb(...args: any[]): any;
    words(...args: any[]): any;
  };
}

interface TapaFaker extends TapaFakerModules {
  /** Makes later values repeat from run to run. */
  seed(value: number): void;
  /** The same generators with Persian (fa) data. */
  fa: TapaFakerModules & { seed(value: number): void };
}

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
