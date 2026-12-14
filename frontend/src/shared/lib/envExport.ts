import type { Environment } from '@/shared/types/domain';

export type EnvExportFormat = 'tapa-json' | 'postman' | 'dotenv';

/** Matches Go's canonical `domain.RedactedPlaceholder` so re-imports never store it as a secret. */
export const REDACTED_MARKER = '***REDACTED***';

/**
 * Serializes one or more environments for export in TAPA JSON, Postman
 * environment JSON, or `.env` format. Secret values are replaced with a
 * non-sensitive marker unless `includeSecrets` is explicitly `true`.
 */
export function formatEnvironmentsExport(
  envs: readonly Environment[],
  format: EnvExportFormat,
  includeSecrets: boolean,
  secretLookup?: (envId: string, key: string) => string | undefined,
): { filename: string; content: string; mime: string } {
  const resolveValue = (
    envId: string,
    key: string,
    value: string,
    isSecret?: boolean,
  ): string => {
    if (!isSecret) return value;
    if (!includeSecrets) return REDACTED_MARKER;
    return secretLookup?.(envId, key) ?? value;
  };

  if (format === 'dotenv') {
    const sections = envs.map((env) => {
      const lines = env.variables
        .filter((v) => v.key.trim() !== '')
        .map((v) => {
          const val = resolveValue(env.id, v.key, v.value, v.isSecret);
          const needsQuotes = /[\s#"']/.test(val);
          const escaped = needsQuotes
            ? `"${val.replace(/\\/g, '\\\\').replace(/"/g, '\\"')}"`
            : val;
          return `${v.enabled ? '' : '# '}${v.key}=${escaped}`;
        });
      return envs.length > 1 ? `# Environment: ${env.name}\n${lines.join('\n')}` : lines.join('\n');
    });

    const slug =
      envs.length === 1 && envs[0]
        ? envs[0].name.toLowerCase().replace(/[^a-z0-9_-]+/g, '-')
        : 'environments';

    return {
      filename: `${slug || 'environments'}.env`,
      content: sections.join('\n\n'),
      mime: 'text/plain;charset=utf-8',
    };
  }

  if (format === 'postman') {
    const first = envs[0];
    const target = first ?? {
      id: '',
      name: 'Environment',
      variables: [],
      updatedAt: new Date().toISOString(),
    };
    const payload = {
      id: target.id,
      name: target.name,
      values: target.variables.map((v) => ({
        key: v.key,
        value: resolveValue(target.id, v.key, v.value, v.isSecret),
        type: v.isSecret ? 'secret' : 'default',
        enabled: v.enabled,
      })),
      _postman_variable_scope: 'environment',
    };

    const slug = target.name.toLowerCase().replace(/[^a-z0-9_-]+/g, '-');
    return {
      filename: `${slug || 'environment'}.postman_environment.json`,
      content: JSON.stringify(
        envs.length > 1 ? envs.map((e) => ({
          id: e.id,
          name: e.name,
          values: e.variables.map((v) => ({
            key: v.key,
            value: resolveValue(e.id, v.key, v.value, v.isSecret),
            type: v.isSecret ? 'secret' : 'default',
            enabled: v.enabled,
          })),
          _postman_variable_scope: 'environment',
        })) : payload,
        null,
        2,
      ),
      mime: 'application/json;charset=utf-8',
    };
  }

  const sanitized = envs.map((env) => ({
    id: env.id,
    name: env.name,
    isGlobal: Boolean(env.isGlobal),
    variables: env.variables.map((v) => ({
      ...v,
      value: resolveValue(env.id, v.key, v.value, v.isSecret),
    })),
  }));

  const slug =
    envs.length === 1 && envs[0]
      ? envs[0].name.toLowerCase().replace(/[^a-z0-9_-]+/g, '-')
      : 'tapa-environments';

  return {
    filename: `${slug || 'tapa-environments'}.json`,
    content: JSON.stringify(
      envs.length === 1 ? sanitized[0] : sanitized,
      null,
      2,
    ),
    mime: 'application/json;charset=utf-8',
  };
}
