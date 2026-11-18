# Scripting, Testing & Faker

TAPA embeds a sandboxed JavaScript runtime (with bounded execution time) for pre-request scripts and post-response test assertions.

![Built-in Guide](images/guide-dark.png)

## Visual Test Builder

Under **Scripts → Tests → Builder**, build assertions without writing code:

- Check **Status code**, **Response time (ms)**, **Response size (bytes)**, **Headers**, **Body fields** (JSON path with OpenAPI autocomplete), or **Body text**.
- Operators include `equals`, `does not equal`, `greater than`, `less than`, `contains`, `matches pattern` (safe linear-time regex), `exists`, `is of type`, `has length`, `is one of`, and `matches JSON Schema`.
- Click **Generate from response** after sending a request to automatically scaffold checks for status code, `Content-Type`, and top-level JSON fields.
- Builder tests round-trip cleanly into a marked block inside the request's JavaScript test script—switch to **Code** at any time to inspect or extend them.

## `Tapa.*` Scripting API

- **`Tapa.env`** — `get`, `set`, `unset`, `has`, `toObject`, `replaceIn`
- **`Tapa.request`** — inspect and mutate headers, query params, URL, and body in pre-request scripts
- **`Tapa.response`** — `status`, `statusText`, `headers`, `text()`, `json()` (typed from OpenAPI schemas when available), `timeMs`, `sizeBytes`
- **`Tapa.sendRequest(options)`** — send chained HTTP requests from inside scripts (up to 10 per run)
- **`Tapa.crypto`** — HMAC, SHA hashes, Base64, JWT signing
- **`Tapa.faker`** — English (`en`) and Persian (`fa`) fake data generators, plus Iranian helpers (`nationalId`, `mobile`, `landline`, `postalCode`, `bankCard`, `sheba`, `toPersianDigits`)
- **`Tapa.test(name, fn)`** & **`Tapa.expect(actual)`** — Vitest/Chai-style assertions with diffs in test reports:
  - **`Tapa.expect.soft(value)`** — collects multiple failures within one test without aborting early (works in both sync and async tests).
  - **`Tapa.expect.poll(fn, { attempts, timeout })`** — retries an assertion until it passes or exhausts its budget.

### Faker Template Variables

Use `{{$faker.*}}` directly in URLs, headers, or request bodies:

```json
{
  "name": "{{$faker.person.fullName}}",
  "email": "{{$faker.internet.email}}",
  "mobile": "{{$faker.iran.mobile}}"
}
```

## Postman Script Compatibility

Imported Postman v2.1 collections bring their collection, folder, and request scripts along and run in order. The `pm.*` compatibility layer supports `pm.environment`, `pm.globals`, `pm.collectionVariables`, `pm.variables`, `pm.request`, `pm.response`, `pm.test`, `pm.expect`, and `pm.sendRequest`.

## Collection Runner & Headless CLI

Run entire collections sequentially with optional CSV/JSON data-driven iterations directly from the app or CI:

```sh
# Ad-hoc request
tapa-cli send GET https://httpbin.org/get --json

# Run a collection with JUnit XML output for CI
tapa-cli run "Orders API" --env "Staging" --junit report.xml
```

Failed assertions include expected value, received value, and a plain-text unified diff. Secrets are scrubbed from test output and CLI failure logs automatically.
