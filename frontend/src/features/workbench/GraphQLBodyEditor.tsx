import { useState } from 'react';

import { errorMessage } from '@/shared/lib/errors';
import { LazyCodeEditor } from '@/shared/ui/LazyCodeEditor';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import type { HttpRequest, GraphQLSchemaSummary } from '@/shared/types/domain';

import { buildOperationStub } from './graphqlSnippet';
import { focusRing, buttonSecondary } from './styles';

interface GraphQLBodyEditorProps {
  request: HttpRequest;
  tabId: string;
  theme: 'lantern-light' | 'lantern-dark';
  fontSize: number;
}

/**
 * GraphQL query and variables editors plus schema introspection. Picking a
 * schema field only overwrites the query after confirmation when the user
 * already typed one.
 */
export function GraphQLBodyEditor({
  request,
  tabId,
  theme,
  fontSize,
}: GraphQLBodyEditorProps) {
  const transport = useWorkspaceStore((s) => s.transport);
  const activeEnvId = useWorkspaceStore((s) => s.activeEnvId);
  const updateActiveRequest = useWorkspaceStore((s) => s.updateActiveRequest);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const [schemaState, setSchemaState] = useState<{
    tabId: string;
    schema: GraphQLSchemaSummary;
  } | null>(null);
  const [introspecting, setIntrospecting] = useState(false);
  const schema = schemaState?.tabId === tabId ? schemaState.schema : null;

  const handleIntrospect = async () => {
    if (!transport) return;

    setIntrospecting(true);

    try {
      const loaded = await transport.introspectGraphql(request, activeEnvId);

      setSchemaState({ tabId, schema: loaded });
      showToast(
        `Loaded GraphQL schema (${String(loaded.types.length)} types)`,
        'success',
      );
    } catch (err) {
      showToast(errorMessage(err, 'GraphQL introspection failed'), 'error');
    } finally {
      setIntrospecting(false);
    }
  };

  const insertStub = (stub: string) => {
    const existing = request.graphQL.query.trim();

    if (
      existing &&
      !window.confirm('Replace the current query with this operation?')
    ) {
      return;
    }

    updateActiveRequest((prev) => ({
      ...prev,
      graphQL: { ...prev.graphQL, query: stub },
    }));
  };

  return (
    <div className="flex flex-1 flex-col gap-2">
      <div className="flex items-center justify-between gap-2 text-[11px]">
        <span className="text-subtle">GraphQL Query &amp; Variables</span>
        <button
          type="button"
          disabled={introspecting}
          aria-busy={introspecting}
          onClick={() => {
            void handleIntrospect();
          }}
          className={buttonSecondary}
        >
          {introspecting ? 'Introspecting...' : 'Introspect Schema'}
        </button>
      </div>

      {schema && (
        <div className="max-h-36 overflow-y-auto rounded border border-line bg-surface p-2 text-[11px]">
          <div className="mb-1 flex items-center justify-between font-semibold text-muted">
            <span>
              Schema ({schema.queryType || 'Query'}
              {schema.mutationType ? ` / ${schema.mutationType}` : ''})
            </span>
            <button
              type="button"
              onClick={() => {
                setSchemaState(null);
              }}
              className={`text-subtle hover:text-ink ${focusRing}`}
            >
              Hide
            </button>
          </div>

          <div className="flex flex-wrap gap-1 font-mono">
            {schema.types
              .filter(
                (t) =>
                  t.name === schema.queryType || t.name === schema.mutationType,
              )
              .flatMap((t) =>
                t.fields.map((f) => (
                  <button
                    key={`${t.name}.${f.name}`}
                    type="button"
                    onClick={() => {
                      const operation =
                        t.name === schema.mutationType ? 'mutation' : 'query';

                      insertStub(buildOperationStub(f, operation, schema));
                    }}
                    className={`rounded border border-line bg-canvas px-2 py-0.5 text-ink hover:border-accent ${focusRing}`}
                    title={`${f.name}(${f.args.join(', ')}): ${f.typeName}`}
                  >
                    {f.name}: {f.typeName}
                  </button>
                )),
              )}
          </div>
        </div>
      )}

      <div className="min-h-[180px] flex-1 overflow-hidden rounded border border-line">
        <LazyCodeEditor
          path={`tapa://req/${request.id}/graphql.gql`}
          value={request.graphQL.query}
          language="graphql"
          theme={theme}
          fontSize={fontSize}
          onChange={(val) => {
            updateActiveRequest((prev) => ({
              ...prev,
              graphQL: { ...prev.graphQL, query: val },
            }));
          }}
        />
      </div>

      <div className="h-32 overflow-hidden rounded border border-line">
        <LazyCodeEditor
          path={`tapa://req/${request.id}/graphql-vars.json`}
          value={request.graphQL.variables}
          language="json"
          theme={theme}
          fontSize={fontSize}
          onChange={(val) => {
            updateActiveRequest((prev) => ({
              ...prev,
              graphQL: { ...prev.graphQL, variables: val },
            }));
          }}
        />
      </div>
    </div>
  );
}
