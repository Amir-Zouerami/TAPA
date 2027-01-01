# TAPA guide for agents

TAPA is a local-first API client. Requests live in collections and folders; environments hold variables; every send is recorded in history.

## Workflow

1. `collections_list`, `requests_list` and `environments_list` show what exists. Use `requests_get` for one request.
2. `requests_execute` sends a saved request; `requests_send` sends an ad-hoc one; `collections_run` runs a whole collection and returns assertion results.
3. Methods include GET, POST, PUT, PATCH, DELETE, OPTIONS, HEAD and QUERY (a safe, idempotent request with a body).
4. Write commands need the `edit` scope, sending needs `execute`, and revealing a secret needs `secrets`. A denied call says which setting to enable in Settings > Agents (MCP).

## Variables

- `{{name}}` in a URL, header or body is replaced from the active environment, the collection, then globals.
- `{{$faker.person.firstName}}` style tokens generate fake data; `{{$faker.fa.*}}` uses Persian data.
- Secret values are never returned. They appear as `***REDACTED***`.

## Editing

- `requests_create` and `requests_update` take the URL, query and path parameters, headers, cookies, auth, body, scripts, timeout and redirect settings. `collections_update` and `folders_update` take shared headers and shared auth, and `collections_update` also takes the collection variables.
- A list you send (headers, queryParams, variables, ...) replaces the whole list. Read the item first, change it, and send the full list back.
- Items need only `key` and `value`. They are enabled unless you send `"enabled": false`.
- Credentials you read come back as `***REDACTED***`. Send that value back unchanged to keep the stored secret, or send a new value to replace it.

## Scripts and tests

Scripts run in a sandbox with a `Tapa` global (call `typings_get` for the exact declarations). Scripts exported from Postman run unchanged through the `pm` object. Tests belong in a request's `testScript`; a failed assertion reports `expected`, `actual` and a `diff`.

```js
Tapa.test('returns the user', () => {
  Tapa.expect(Tapa.response.status).toBe(200);
  Tapa.expect(Tapa.response.json().id).toBeTypeOf('number');
});
```

## Script API reference

<!-- api:start -->

### Variables (pre-request and test scripts)

- `Tapa.env.get(name)  (also Tapa.variables)`: Reads a variable (environment, collection or global, in that precedence).
- `Tapa.env.set(name, value)`: Sets an environment variable; it is saved to the active environment.
- `Tapa.env.unset(name) / has(name) / toObject()`: Empties a variable (an empty value counts as not set), checks one, or lists every variable that has a value.
- `Tapa.env.replaceIn("{{name}}/x")`: Resolves {{placeholders}} from the current variables; unknown names stay as written.
- `Tapa.log(...) / console.log(...)`: Writes to the console shown with the response.

### Change the outgoing request (pre-request scripts)

- `Tapa.request.setHeader(name, value)`: Adds or replaces a header (case-insensitive).
- `Tapa.request.removeHeader(name)`: Removes a header.
- `Tapa.request.setUrl(url) / setMethod(m)`: Rewrites the URL (may contain {{variables}}) or method.
- `Tapa.request.setBody(text)`: Replaces the body; JSON/XML bodies keep their type, others become raw text.
- `Tapa.request.setQueryParam(name, value)`: Adds or replaces a query parameter (also remove…).
- `Tapa.request.body / .url / .method / .headers`: Read the request as it will be sent. getHeader(name) and queryString() help with signing.

### Crypto, JWT and random values (pre-request and test scripts)

- `Tapa.crypto.sha256(text, enc?)`: Also md5, sha1, sha384, sha512. enc is "hex" (default), "base64" or "base64url".
- `Tapa.crypto.hmac(alg, key, data, enc?)`: HMAC with md5, sha1, sha256, sha384 or sha512.
- `Tapa.crypto.jwt.sign(payload, secret, opts?)`: HS256/384/512 token. opts: alg, header, expiresInSec, issuedAt. Also verify(token, secret) and decode(token).
- `Tapa.crypto.uuid() / randomBytes(n) / randomInt(min, max)`: Cryptographically secure random values.

### Encoding (pre-request and test scripts)

- `Tapa.encoding.base64Encode(text) / base64Decode(text)`: Also base64UrlEncode/Decode, hexEncode/Decode, urlEncode/Decode. btoa and atob work too.

### Fake data (pre-request and test scripts)

- `Tapa.faker.person.fullName() / internet.email() / location.city() / …`: Generated test data in English: person, location, internet, phone, company, lorem, number, date, string and more (about 30 modules). Type Tapa.faker. to browse them.
- `Tapa.faker.fa.person.fullName() / fa.location.city() / …`: The same generators with Persian names, cities and text.
- `Tapa.faker.iran.nationalId() / mobile() / landline() / postalCode() / bankCard() / sheba()`: Valid Iranian national ID (checksum), mobile and landline numbers, postal code, bank card (Luhn) and Sheba (IBAN). toPersianDigits(text) converts 0-9 to ۰-۹.
- `Tapa.faker.seed(123)`: Makes the following values repeat from run to run. Use it for reproducible test data.
- `{{$faker.person.fullName}} / {{$faker.fa.iran.nationalId}}`: The same generators inside any request field. One value per send, the same everywhere in that request. No arguments; use a script when you need options.

### Send requests from a script (pre-request and test scripts)

- `Tapa.sendRequest({ url, method?, headers?, body? })`: Sends a request through the app's own HTTP client (proxy, cookies, TLS settings) and returns the response (status, headers, body, json(), text()). It throws on a network error. At most 10 per script run.

### Postman scripts (pre-request and test scripts)

- `pm.environment / globals / collectionVariables / variables`: get, set, unset, has, toObject and replaceIn. In TAPA these four are one variable set.
- `pm.request.url / headers / method / body`: Pre-request scripts: read and change the outgoing request (headers.add, headers.upsert, headers.remove, url.addQueryParams, url.update).
- `pm.sendRequest(urlOrOptions, (err, res) => { … })`: Sends a request and calls back with a Postman-style response (code, status, headers, json(), text()).
- `tests["name"] = bool / postman.setEnvironmentVariable(k, v) / responseBody`: The older Postman globals work too. setNextRequest, pm.cookies and require() are not supported and fail with a clear message.

### Response and tests (test scripts)

- `Tapa.response.status / .statusText / .time / .size / .body / .headers`: The response; header names are lower-case. Tapa.response.json() parses the body (throws if it is not JSON) and Tapa.response.text() is the body as text.
- `pm.response.code / .status / .responseTime / .headers / json() / text()`: Postman names for the response. Also pm.response.to.have.status(200), .to.have.header(name), .to.have.jsonBody(path), .to.be.ok / success / json, and pm.expect(x).to.equal(y) in Chai style.
- `Tapa.test(name, () => { … })`: Groups assertions under a name. A thrown error or a failed expect fails the test. The body can be async.
- `Tapa.expect(x).toBe / toEqual / toStrictEqual / toMatchObject / toContain / toContainEqual / toHaveLength / toHaveProperty(path, value?)`: The same expect you know from Vitest and Jest. A failed comparison shows the expected and received values and a diff. Add .not before any matcher to negate it.
- `toBeTruthy / toBeFalsy / toBeNull / toBeUndefined / toBeDefined / toBeNaN / toBeTypeOf(t) / toBeInstanceOf(C) / toBeOneOf([…])`: Checks on the kind of value.
- `toMatch(/re/) / toMatch("text") / toThrow(message?)`: A string is a substring match; a regular expression runs on a linear-time engine, so a hostile pattern cannot hang (no look-ahead or back-references; only the i, m and s flags apply).
- `toBeGreaterThan / toBeLessThan / …OrEqual / toBeCloseTo(n, digits?)`: Numeric comparisons.
- `Tapa.expect.any(Number) / anything() / objectContaining({…}) / arrayContaining([…]) / stringContaining("x") / stringMatching(/re/)`: Partial matchers for use inside toEqual, for example toEqual({ id: Tapa.expect.any(Number) }).
- `await Tapa.expect(promise).resolves.toBe(x) / .rejects.toThrow()`: Asserts on a promise. Only promises that settle right away are supported, because scripts have no timers or network of their own.
- `Tapa.expect(json).toMatchSchema(schema)`: Validates against a JSON Schema (type, required, properties, items, enum, minimum/maximum, pattern, allOf/anyOf/oneOf/not…).

<!-- api:end -->
