/** One documented script function: its signature, what it does, and an optional example line. */
export interface ScriptApiEntry {
  signature: string;
  description: string;
}

export interface ScriptApiGroup {
  title: string;
  /** Where the group is available: pre-request scripts, test scripts, or both. */
  scope: 'pre' | 'test' | 'both';
  entries: ScriptApiEntry[];
}

/**
 * Reference shown beside the script editors. It mirrors the backend script API (the sandbox in
 * `internal/adapters/scripting`); keep the two in step when functions are added.
 */
export const SCRIPT_API: ScriptApiGroup[] = [
  {
    title: 'Variables',
    scope: 'both',
    entries: [
      {
        signature: 'Tapa.env.get(name)  (also Tapa.variables)',
        description:
          'Reads a variable (environment, collection or global, in that precedence).',
      },
      {
        signature: 'Tapa.env.set(name, value)',
        description:
          'Sets an environment variable; it is saved to the active environment.',
      },
      {
        signature: 'Tapa.env.unset(name) / has(name) / toObject()',
        description:
          'Empties a variable (an empty value counts as not set), checks one, or lists every variable that has a value.',
      },
      {
        signature: 'Tapa.env.replaceIn("{{name}}/x")',
        description:
          'Resolves {{placeholders}} from the current variables; unknown names stay as written.',
      },
      {
        signature: 'Tapa.log(...) / console.log(...)',
        description: 'Writes to the console shown with the response.',
      },
    ],
  },
  {
    title: 'Change the outgoing request',
    scope: 'pre',
    entries: [
      {
        signature: 'Tapa.request.setHeader(name, value)',
        description: 'Adds or replaces a header (case-insensitive).',
      },
      {
        signature: 'Tapa.request.removeHeader(name)',
        description: 'Removes a header.',
      },
      {
        signature: 'Tapa.request.setUrl(url) / setMethod(m)',
        description: 'Rewrites the URL (may contain {{variables}}) or method.',
      },
      {
        signature: 'Tapa.request.setBody(text)',
        description:
          'Replaces the body; JSON/XML bodies keep their type, others become raw text.',
      },
      {
        signature: 'Tapa.request.setQueryParam(name, value)',
        description: 'Adds or replaces a query parameter (also remove…).',
      },
      {
        signature: 'Tapa.request.body / .url / .method / .headers',
        description:
          'Read the request as it will be sent. getHeader(name) and queryString() help with signing.',
      },
    ],
  },
  {
    title: 'Crypto, JWT and random values',
    scope: 'both',
    entries: [
      {
        signature: 'Tapa.crypto.sha256(text, enc?)',
        description:
          'Also md5, sha1, sha384, sha512. enc is "hex" (default), "base64" or "base64url".',
      },
      {
        signature: 'Tapa.crypto.hmac(alg, key, data, enc?)',
        description: 'HMAC with md5, sha1, sha256, sha384 or sha512.',
      },
      {
        signature: 'Tapa.crypto.jwt.sign(payload, secret, opts?)',
        description:
          'HS256/384/512 token. opts: alg, header, expiresInSec, issuedAt. Also verify(token, secret) and decode(token).',
      },
      {
        signature: 'Tapa.crypto.uuid() / randomBytes(n) / randomInt(min, max)',
        description: 'Cryptographically secure random values.',
      },
    ],
  },
  {
    title: 'Encoding',
    scope: 'both',
    entries: [
      {
        signature: 'Tapa.encoding.base64Encode(text) / base64Decode(text)',
        description:
          'Also base64UrlEncode/Decode, hexEncode/Decode, urlEncode/Decode. btoa and atob work too.',
      },
    ],
  },
  {
    title: 'Fake data',
    scope: 'both',
    entries: [
      {
        signature: 'Tapa.faker.person.fullName() / internet.email() / location.city() / …',
        description:
          'Generated test data in English: person, location, internet, phone, company, lorem, number, date, string and more (about 30 modules). Type Tapa.faker. to browse them.',
      },
      {
        signature: 'Tapa.faker.fa.person.fullName() / fa.location.city() / …',
        description: 'The same generators with Persian names, cities and text.',
      },
      {
        signature:
          'Tapa.faker.iran.nationalId() / mobile() / landline() / postalCode() / bankCard() / sheba()',
        description:
          'Valid Iranian national ID (checksum), mobile and landline numbers, postal code, bank card (Luhn) and Sheba (IBAN). toPersianDigits(text) converts 0-9 to ۰-۹.',
      },
      {
        signature: 'Tapa.faker.seed(123)',
        description:
          'Makes the following values repeat from run to run. Use it for reproducible test data.',
      },
      {
        signature: '{{$faker.person.fullName}} / {{$faker.fa.iran.nationalId}}',
        description:
          'The same generators inside any request field. One value per send, the same everywhere in that request. No arguments; use a script when you need options.',
      },
    ],
  },
  {
    title: 'Send requests from a script',
    scope: 'both',
    entries: [
      {
        signature: 'Tapa.sendRequest({ url, method?, headers?, body? })',
        description:
          'Sends a request through the app\'s own HTTP client (proxy, cookies, TLS settings) and returns the response (status, headers, body, json(), text()). It throws on a network error. At most 10 per script run.',
      },
    ],
  },
  {
    title: 'Postman scripts',
    scope: 'both',
    entries: [
      {
        signature: 'pm.environment / globals / collectionVariables / variables',
        description:
          'get, set, unset, has, toObject and replaceIn. In TAPA these four are one variable set.',
      },
      {
        signature: 'pm.request.url / headers / method / body',
        description:
          'Pre-request scripts: read and change the outgoing request (headers.add, headers.upsert, headers.remove, url.addQueryParams, url.update).',
      },
      {
        signature: 'pm.sendRequest(urlOrOptions, (err, res) => { … })',
        description:
          'Sends a request and calls back with a Postman-style response (code, status, headers, json(), text()).',
      },
      {
        signature: 'tests["name"] = bool / postman.setEnvironmentVariable(k, v) / responseBody',
        description:
          'The older Postman globals work too. setNextRequest, pm.cookies and require() are not supported and fail with a clear message.',
      },
    ],
  },
  {
    title: 'Response and tests',
    scope: 'test',
    entries: [
      {
        signature: 'Tapa.response.status / .statusText / .time / .size / .body / .headers',
        description:
          'The response; header names are lower-case. Tapa.response.json() parses the body (throws if it is not JSON) and Tapa.response.text() is the body as text.',
      },
      {
        signature: 'pm.response.code / .status / .responseTime / .headers / json() / text()',
        description:
          'Postman names for the response. Also pm.response.to.have.status(200), .to.have.header(name), .to.have.jsonBody(path), .to.be.ok / success / json, and pm.expect(x).to.equal(y) in Chai style.',
      },
      {
        signature: 'Tapa.test(name, () => { … })',
        description:
          'Groups assertions under a name. A thrown error or a failed expect fails the test. The body can be async.',
      },
      {
        signature:
          'Tapa.expect(x).toBe / toEqual / toStrictEqual / toMatchObject / toContain / toContainEqual / toHaveLength / toHaveProperty(path, value?)',
        description:
          'The same expect you know from Vitest and Jest. A failed comparison shows the expected and received values and a diff. Add .not before any matcher to negate it.',
      },
      {
        signature:
          'toBeTruthy / toBeFalsy / toBeNull / toBeUndefined / toBeDefined / toBeNaN / toBeTypeOf(t) / toBeInstanceOf(C) / toBeOneOf([…])',
        description: 'Checks on the kind of value.',
      },
      {
        signature: 'toMatch(/re/) / toMatch("text") / toThrow(message?)',
        description:
          'A string is a substring match; a regular expression runs on a linear-time engine, so a hostile pattern cannot hang (no look-ahead or back-references; only the i, m and s flags apply).',
      },
      {
        signature:
          'toBeGreaterThan / toBeLessThan / …OrEqual / toBeCloseTo(n, digits?)',
        description: 'Numeric comparisons.',
      },
      {
        signature:
          'Tapa.expect.any(Number) / anything() / objectContaining({…}) / arrayContaining([…]) / stringContaining("x") / stringMatching(/re/)',
        description:
          'Partial matchers for use inside toEqual, for example toEqual({ id: Tapa.expect.any(Number) }).',
      },
      {
        signature: 'await Tapa.expect(promise).resolves.toBe(x) / .rejects.toThrow()',
        description:
          'Asserts on a promise. Only promises that settle right away are supported, because scripts have no timers or network of their own.',
      },
      {
        signature: 'Tapa.expect(json).toMatchSchema(schema)',
        description:
          'Validates against a JSON Schema (type, required, properties, items, enum, minimum/maximum, pattern, allOf/anyOf/oneOf/not…).',
      },
    ],
  },
];

/** Groups relevant to a script kind, in display order. */
export function apiGroupsFor(kind: 'pre' | 'test'): ScriptApiGroup[] {
  return SCRIPT_API.filter((g) => g.scope === 'both' || g.scope === kind);
}
