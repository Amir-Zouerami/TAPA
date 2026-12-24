import { SCRIPT_API } from '@/shared/lib/scriptApiDocs';

import type { GuideSection } from './guideSectionsCore';

/** Script runtime, Postman compatibility, and faker guide sections. */
export const SCRIPT_GUIDE_SECTIONS: GuideSection[] = [
  {
    id: 'scripts',
    title: 'Scripts & the Tapa object',
    summary: 'Pre-request and post-response JavaScript sandbox.',
    keywords: 'script js goja tapa variables response request cookies',
    content: (
      <>
        <p className="text-[14px] leading-relaxed text-muted">
          TAPA executes pre-request and post-response scripts in an embedded Go
          JavaScript sandbox. The global API is{' '}
          <code className="rounded bg-sunken px-1.5 py-0.5 text-[12.5px] text-ink">
            Tapa
          </code>
          . Scripts written for Postman run too: see the Postman scripts
          section.
        </p>
        <table className="mt-4 w-full border-collapse text-[13px]">
          <thead>
            <tr className="border-b border-line text-left text-[10.5px] font-bold tracking-[0.07em] text-muted uppercase">
              <th className="py-2 pr-4">Member</th>
              <th className="py-2">Description</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-line">
            {SCRIPT_API.flatMap((group) =>
              group.entries.map((entry) => (
                <tr key={entry.signature}>
                  <td className="py-2 pr-4 font-mono text-accent-ink">
                    {entry.signature}
                  </td>
                  <td className="py-2 text-muted">{entry.description}</td>
                </tr>
              )),
            )}
          </tbody>
        </table>
        <h3 className="mt-6 text-[15px] font-extrabold text-ink">
          Tests: builder or code
        </h3>
        <p className="mt-2 text-[14px] leading-relaxed text-muted">
          In the request&apos;s <strong className="text-ink">Scripts</strong>{' '}
          tab, the <strong className="text-ink">Tests</strong> section has a{' '}
          <strong className="text-ink">Builder</strong> and a{' '}
          <strong className="text-ink">Code</strong> view. In the builder you
          pick what to check (status, response time, a header, a field of the
          body), a condition and a value; the code is written for you. If you
          imported an OpenAPI document, the field picker lists the fields of the
          documented response, and{' '}
          <code className="rounded bg-sunken px-1.5 py-0.5 text-[12.5px] text-ink">
            Tapa.response.json()
          </code>{' '}
          is typed in the Code view.
        </p>
        <p className="mt-2 text-[14px] leading-relaxed text-muted">
          Builder tests live in a marked block in the script, so the collection
          runner and the CLI run them too. If you edit that code by hand, the
          test leaves the builder and your code is kept as it is. When a test
          fails you see the expected and received values and a diff;{' '}
          <code className="text-ink">tapa run --junit report.xml</code> writes
          every test as its own case for CI.
        </p>
        <pre className="mt-4 overflow-x-auto rounded-[10px] bg-sunken p-4 font-mono text-[12.5px] leading-relaxed text-ink">
          {`const data = Tapa.response.json();
Tapa.test('returns created invoice', () => {
  Tapa.expect(Tapa.response.status).toBe(201);
  Tapa.variables.set('invoice_id', data.id);
});`}
        </pre>
      </>
    ),
  },
  {
    id: 'postman-scripts',
    title: 'Postman scripts',
    summary: 'Compatibility layer for imported Postman collections.',
    keywords:
      'postman pm environment globals collectionVariables sendRequest chai tests responseBody setNextRequest',
    content: (
      <>
        <p className="text-[14px] leading-relaxed text-muted">
          When you import a Postman collection, its pre-request and test scripts
          run inside TAPA through a compatibility layer on top of{' '}
          <code className="rounded bg-sunken px-1.5 py-0.5 text-[12.5px] text-ink">
            Tapa
          </code>
          . In TAPA there is only one variable scope per active environment, so{' '}
          <code className="text-ink">pm.environment</code>,{' '}
          <code className="text-ink">pm.globals</code>,{' '}
          <code className="text-ink">pm.collectionVariables</code> and{' '}
          <code className="text-ink">pm.variables</code> all read and write that
          same set of variables.
        </p>
        <h2 className="mt-7 text-[18px] font-extrabold tracking-tight text-ink">
          What works
        </h2>
        <table className="mt-3 w-full border-collapse text-[13px]">
          <thead>
            <tr className="border-b border-line text-left text-[10.5px] font-bold tracking-[0.07em] text-muted uppercase">
              <th className="py-2 pr-4">API</th>
              <th className="py-2">Notes</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-line">
            <tr>
              <td className="py-2 pr-4 font-mono text-accent-ink">
                pm.environment / globals / collectionVariables / variables
              </td>
              <td className="py-2 text-muted">
                <code>get</code>, <code>set</code>, <code>unset</code>,{' '}
                <code>has</code>, <code>toObject</code> and{' '}
                <code>replaceIn</code>. All four map to the same TAPA variable
                set.
              </td>
            </tr>
            <tr>
              <td className="py-2 pr-4 font-mono text-accent-ink">
                pm.request
              </td>
              <td className="py-2 text-muted">
                Read and modify <code>method</code>, <code>url</code> (
                <code>getHost</code>, <code>getPath</code>,{' '}
                <code>getQueryString</code>, <code>getPathWithQuery</code>,{' '}
                <code>update</code>, <code>addQueryParams</code>,{' '}
                <code>removeQueryParams</code>), <code>headers</code> (
                <code>get</code>, <code>has</code>, <code>toObject</code>,{' '}
                <code>each</code>, <code>add</code>, <code>upsert</code>,{' '}
                <code>remove</code>) and <code>body.raw</code>.
              </td>
            </tr>
            <tr>
              <td className="py-2 pr-4 font-mono text-accent-ink">
                pm.response
              </td>
              <td className="py-2 text-muted">
                <code>code</code>, <code>status</code>,{' '}
                <code>responseTime</code>, <code>responseSize</code>,{' '}
                <code>headers</code>, <code>json()</code> and{' '}
                <code>text()</code>. Assertions support <code>to.be</code> (
                <code>ok</code>, <code>success</code>, <code>info</code>,{' '}
                <code>redirection</code>, <code>clientError</code>,{' '}
                <code>serverError</code>, <code>error</code>,{' '}
                <code>accepted</code>, <code>badRequest</code>,{' '}
                <code>unauthorized</code>, <code>forbidden</code>,{' '}
                <code>notFound</code>, <code>rateLimited</code>,{' '}
                <code>json</code>, <code>html</code>, <code>xml</code>,{' '}
                <code>withBody</code>) and <code>to.have</code> (
                <code>status</code>, <code>header</code>, <code>body</code>,{' '}
                <code>jsonBody</code>, <code>jsonSchema</code>).
              </td>
            </tr>
            <tr>
              <td className="py-2 pr-4 font-mono text-accent-ink">pm.expect</td>
              <td className="py-2 text-muted">
                Chai-style assertions backed by the same engine as{' '}
                <code>Tapa.expect</code>.
              </td>
            </tr>
            <tr>
              <td className="py-2 pr-4 font-mono text-accent-ink">
                pm.test / pm.test.skip
              </td>
              <td className="py-2 text-muted">
                Registers named tests; <code>pm.test.skip</code> ignores a test
                cleanly.
              </td>
            </tr>
            <tr>
              <td className="py-2 pr-4 font-mono text-accent-ink">
                pm.sendRequest
              </td>
              <td className="py-2 text-muted">
                Runs through TAPA&apos;s own HTTP client (proxy, cookies and TLS
                settings). Supports string URLs or option objects with{' '}
                <code>raw</code> and <code>urlencoded</code> bodies, up to 10
                requests per script run.
              </td>
            </tr>
            <tr>
              <td className="py-2 pr-4 font-mono text-accent-ink">
                Legacy globals
              </td>
              <td className="py-2 text-muted">
                <code>postman.setEnvironmentVariable</code> /{' '}
                <code>getEnvironmentVariable</code> /{' '}
                <code>clearEnvironmentVariable</code>, the global equivalents,{' '}
                <code>postman.getResponseHeader</code>,{' '}
                <code>tests[&quot;name&quot;] = bool</code>,{' '}
                <code>responseBody</code>, <code>responseCode</code>,{' '}
                <code>responseTime</code> and <code>responseHeaders</code>.
              </td>
            </tr>
          </tbody>
        </table>
        <h2 className="mt-7 text-[18px] font-extrabold tracking-tight text-ink">
          What fails loudly
        </h2>
        <p className="mt-2 text-[14px] leading-relaxed text-muted">
          Rather than silently doing nothing, unsupported Postman calls throw an
          error with a clear explanation:
        </p>
        <ul className="mt-2 list-disc space-y-1.5 pl-5 text-[14px] leading-relaxed text-muted">
          <li>
            <code className="text-ink">pm.execution.setNextRequest</code> and{' '}
            <code className="text-ink">postman.setNextRequest</code> — the
            collection runner always executes requests in order.
          </li>
          <li>
            <code className="text-ink">pm.cookies.get</code> /{' '}
            <code className="text-ink">has</code> — read the{' '}
            <code className="text-ink">Set-Cookie</code> header from the
            response instead.
          </li>
          <li>
            <code className="text-ink">pm.visualizer.set</code> — response
            visualizers are not supported.
          </li>
          <li>
            <code className="text-ink">pm.vault.get</code> — use an environment
            secret instead.
          </li>
          <li>
            <code className="text-ink">require()</code> — Node modules are not
            available in the sandbox; use{' '}
            <code className="text-ink">Tapa.crypto</code>,{' '}
            <code className="text-ink">Tapa.encoding</code>,{' '}
            <code className="text-ink">Tapa.faker</code> and{' '}
            <code className="text-ink">Tapa.expect</code>.
          </li>
        </ul>
      </>
    ),
  },
  {
    id: 'faker',
    title: 'Dynamic & fake data',
    summary: 'Built-in generators and fake data, Persian included.',
    keywords:
      'faker dynamic uuid timestamp persian fa national id mobile iran sheba bank card',
    content: (
      <>
        <p className="text-[14px] leading-relaxed text-muted">
          Use dynamic placeholders such as{' '}
          <code className="rounded bg-sunken px-1.5 py-0.5 text-[12.5px] text-ink">
            {'{{$uuid}}'}
          </code>
          ,{' '}
          <code className="rounded bg-sunken px-1.5 py-0.5 text-[12.5px] text-ink">
            {'{{$timestamp}}'}
          </code>
          , and{' '}
          <code className="rounded bg-sunken px-1.5 py-0.5 text-[12.5px] text-ink">
            {'{{$randomInt}}'}
          </code>{' '}
          anywhere variables are resolved. Each placeholder gives one value per
          send, the same everywhere in that request.
        </p>
        <p className="mt-3 text-[14px] leading-relaxed text-muted">
          Fake data comes from{' '}
          <code className="rounded bg-sunken px-1.5 py-0.5 text-[12.5px] text-ink">
            {'{{$faker.person.fullName}}'}
          </code>
          , and the Persian set from{' '}
          <code className="rounded bg-sunken px-1.5 py-0.5 text-[12.5px] text-ink">
            {'{{$faker.fa.person.fullName}}'}
          </code>
          . Start typing <code className="text-ink">{'{{$faker'}</code> to
          browse about 30 modules (person, location, internet, phone, company,
          date and more).
        </p>
        <p className="mt-3 text-[14px] leading-relaxed text-muted">
          For Iran there are checksum-valid generators under{' '}
          <code className="rounded bg-sunken px-1.5 py-0.5 text-[12.5px] text-ink">
            {'{{$faker.iran.nationalId}}'}
          </code>
          : <code className="text-ink">nationalId</code> (کد ملی),{' '}
          <code className="text-ink">mobile</code>,{' '}
          <code className="text-ink">landline</code>,{' '}
          <code className="text-ink">postalCode</code>,{' '}
          <code className="text-ink">bankCard</code> and{' '}
          <code className="text-ink">sheba</code>.
        </p>
        <p className="mt-3 text-[14px] leading-relaxed text-muted">
          In scripts the same generators take options:{' '}
          <code className="rounded bg-sunken px-1.5 py-0.5 text-[12.5px] text-ink">
            Tapa.faker.number.int({'{ min: 1, max: 9 }'})
          </code>
          . Call{' '}
          <code className="rounded bg-sunken px-1.5 py-0.5 text-[12.5px] text-ink">
            Tapa.faker.seed(123)
          </code>{' '}
          first to make the data repeat from run to run.
        </p>
      </>
    ),
  },
];
