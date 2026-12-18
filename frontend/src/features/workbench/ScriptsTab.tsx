import { useMemo, useState, useEffect } from 'react';

import type { HttpRequest } from '@/shared/types/domain';
import { LazyCodeEditor } from '@/shared/ui/LazyCodeEditor';
import { copyTextToClipboard } from '@/shared/lib/clipboard';
import { setResponseBodyType } from '@/shared/lib/responseTypes';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import { generateTestsFromResponse } from '@/shared/lib/testBuilderFromResponse';
import {
  parseScript,
  composeScript,
  type BuilderTest,
} from '@/shared/lib/testBuilder';
import {
  schemaFields,
  schemaToTypeScript,
  parseResponseSchema,
} from '@/shared/lib/responseSchema';

import { TestBuilder } from './TestBuilder';
import { ScriptApiReference } from './ScriptApiReference';
import { sectionHeading, buttonSecondary } from './styles';

interface ScriptsTabProps {
  request: HttpRequest;
  theme: 'lantern-light' | 'lantern-dark';
  fontSize: number;
}

type TestsView = 'builder' | 'code';

/** Pre-request script editor, and the tests: a visual builder or the code itself. */
export function ScriptsTab({ request, theme, fontSize }: ScriptsTabProps) {
  const updateActiveRequest = useWorkspaceStore((s) => s.updateActiveRequest);
  const lastResult = useWorkspaceStore(
    (s) => s.tabs.find((t) => t.id === s.activeTabId)?.result ?? null,
  );
  const [view, setView] = useState<TestsView>('builder');

  const parsed = useMemo(
    () => parseScript(request.testScript ?? ''),
    [request.testScript],
  );
  const schema = useMemo(
    () => parseResponseSchema(request.responseSchema),
    [request.responseSchema],
  );
  const fields = useMemo(() => schemaFields(schema), [schema]);
  const typeText = useMemo(
    () => (schema ? schemaToTypeScript(schema) : null),
    [schema],
  );

  // Tapa.response.json() is typed from this request's OpenAPI schema while it is being edited.
  useEffect(() => {
    setResponseBodyType(typeText);

    return () => {
      setResponseBodyType(null);
    };
  }, [typeText]);

  const customLines =
    parsed.custom.trim() === '' ? 0 : parsed.custom.trim().split('\n').length;

  const setTests = (tests: BuilderTest[]) => {
    updateActiveRequest((prev) => ({
      ...prev,
      testScript: composeScript(
        tests,
        parseScript(prev.testScript ?? '').custom,
      ),
    }));
  };

  const handleGenerateFromResponse = () => {
    if (!lastResult) return;
    const generated = generateTestsFromResponse(lastResult);
    if (generated.length === 0) return;
    setTests([...parsed.tests, ...generated]);
  };

  return (
    <div className="flex flex-col gap-6">
      <div>
        <h4 className={sectionHeading}>Pre-Request Script (JS)</h4>
        <div className="h-36 overflow-hidden rounded border border-line">
          <LazyCodeEditor
            path={`tapa://req/${request.id}/pre.js`}
            value={request.preRequestScript ?? ''}
            language="javascript"
            theme={theme}
            fontSize={fontSize}
            onChange={(val) => {
              updateActiveRequest((prev) => ({
                ...prev,
                preRequestScript: val,
              }));
            }}
          />
        </div>

        <ScriptApiReference kind="pre" />
      </div>

      <div>
        <div className="mb-1.5 flex items-center justify-between gap-3">
          <h4 className={`${sectionHeading} !mb-0`}>Tests</h4>

          <div className="flex items-center gap-2">
            {view === 'builder' && lastResult && lastResult.statusCode > 0 && (
              <button
                type="button"
                className={buttonSecondary}
                onClick={handleGenerateFromResponse}
              >
                Generate from response
              </button>
            )}

            <div
              role="tablist"
              aria-label="How to edit tests"
              className="flex rounded-lg bg-sunken p-0.5"
            >
              {(['builder', 'code'] as const).map((v) => (
                <button
                  key={v}
                  type="button"
                  role="tab"
                  aria-selected={view === v}
                  onClick={() => {
                    setView(v);
                  }}
                  className={`rounded-md px-3 py-1 text-[12px] font-semibold transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/60 ${view === v ? 'bg-surface text-ink shadow-sm' : 'text-muted hover:text-ink'}`}
                >
                  {v === 'builder' ? 'Builder' : 'Code'}
                </button>
              ))}
            </div>
          </div>
        </div>

        {view === 'builder' ? (
          <div className="flex flex-col gap-3">
            <TestBuilder
              tests={parsed.tests}
              fields={fields}
              onChange={setTests}
            />

            {parsed.detached.length > 0 && (
              <p
                role="status"
                className="rounded-md border-l-[3px] border-warn bg-warn-soft px-3 py-2 text-[12px] text-warn-ink"
              >
                {parsed.detached.length === 1
                  ? '1 test was edited in code'
                  : `${String(parsed.detached.length)} tests were edited in code`}{' '}
                and no longer shows here. Its code is kept and still runs. Find
                it in the Code view.
              </p>
            )}

            {customLines > 0 && (
              <p className="text-[12px] text-muted">
                Your own test code ({customLines}{' '}
                {customLines === 1 ? 'line' : 'lines'}) also runs. Edit it in the{' '}
                <button
                  type="button"
                  className="font-semibold text-accent-ink underline underline-offset-2 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/60"
                  onClick={() => {
                    setView('code');
                  }}
                >
                  Code view
                </button>
                .
              </p>
            )}

            {typeText && <ResponseTypePanel text={typeText} />}
          </div>
        ) : (
          <div className="h-52 overflow-hidden rounded border border-line">
            <LazyCodeEditor
              path={`tapa://req/${request.id}/test.js`}
              value={request.testScript ?? ''}
              language="javascript"
              theme={theme}
              fontSize={fontSize}
              onChange={(val) => {
                updateActiveRequest((prev) => ({ ...prev, testScript: val }));
              }}
            />
          </div>
        )}

        <ScriptApiReference kind="test" />
      </div>
    </div>
  );
}

/** The TypeScript type generated from the imported OpenAPI response schema. */
function ResponseTypePanel({ text }: { text: string }) {
  const [copied, setCopied] = useState(false);

  return (
    <details className="group">
      <summary className="cursor-pointer text-[12px] font-semibold text-muted hover:text-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/60">
        Response type from the OpenAPI document
      </summary>

      <p className="mt-2 text-[12px] text-muted">
        In the Code view,{' '}
        <code className="text-ink">Tapa.response.json()</code> has this type, so
        the editor suggests the fields.
      </p>

      <pre className="mt-2 max-h-64 overflow-auto rounded-md bg-sunken p-3 font-mono text-[12px] text-ink">
        {text}
      </pre>

      <button
        type="button"
        className={`${buttonSecondary} mt-2`}
        onClick={() => {
          void copyTextToClipboard(text).then((ok) => {
            setCopied(ok);
          });
        }}
      >
        {copied ? 'Copied' : 'Copy type'}
      </button>
    </details>
  );
}
