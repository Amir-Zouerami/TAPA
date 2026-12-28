import type {
  SyncConflict,
  LaunchAction,
  DeepLinkKind,
  DeepLinkAction,
  SchematicaNote,
  WorkspaceCookie,
  SchematicaProject,
  ContractDiffEntry,
  SchematicaInstance,
  GraphQLSchemaSummary,
} from '@/shared/types/domain';

import * as DomainModels from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/domain/models';
import * as ExecutionService from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/services/executionservice';

import { arr } from './common';

export function mapSchematicaInstance(
  inst: DomainModels.SchematicaInstance,
): SchematicaInstance {
  return {
    id: inst.id,
    name: inst.name,
    baseUrl: inst.baseUrl,
    authType: inst.authType,
    healthy: inst.healthy,
    healthError: inst.healthError,
    lastSyncedAt: inst.lastSyncedAt,
    updatedAt: inst.updatedAt,
  };
}

/**
 * `lastSyncedAt` is echoed back so a save that only renames or re-tokens an
 * instance cannot reset its sync timestamp to zero.
 */
export function toWailsSchematicaInstance(
  inst: SchematicaInstance,
): DomainModels.SchematicaInstance {
  return new DomainModels.SchematicaInstance({
    id: inst.id,
    name: inst.name,
    baseUrl: inst.baseUrl,
    authType: inst.authType,
    healthy: inst.healthy,
    lastSyncedAt: inst.lastSyncedAt,
  });
}

export function mapSchematicaProject(
  p: DomainModels.SchematicaProject,
): SchematicaProject {
  return {
    id: p.id,
    name: p.name,
    description: p.description,
    specUrl: p.specUrl,
    endpointCount: p.endpointCount,
  };
}

export function mapContractDiff(
  d: DomainModels.ContractDiffEntry,
): ContractDiffEntry {
  return { kind: d.kind, method: d.method, path: d.path, summary: d.summary };
}

export function mapSchematicaNote(
  n: DomainModels.SchematicaNote,
): SchematicaNote {
  return { id: n.id, author: n.author, body: n.body, createdAt: n.createdAt };
}

export function mapSyncConflict(c: DomainModels.SyncConflict): SyncConflict {
  return {
    entityType: c.entityType,
    entityId: c.entityId,
    name: c.name,
    localSummary: c.localSummary,
    remoteSummary: c.remoteSummary,
    diffText: c.diffText,
  };
}

export function mapWorkspaceCookie(
  c: DomainModels.WorkspaceCookie,
): WorkspaceCookie {
  return {
    domain: c.domain,
    path: c.path,
    name: c.name,
    value: c.value,
    expires: c.expires ?? '',
    secure: c.secure,
    httpOnly: c.httpOnly,
  };
}

const DEEP_LINK_KINDS: readonly DeepLinkKind[] = [
  'request',
  'collection',
  'env',
  'schematica',
  'send',
];

/**
 * Unrecognised kinds become an explicit `unknown` so the launch handler can
 * tell the user instead of silently ignoring a link from a newer backend.
 */
export function mapDeepLink(a: DomainModels.DeepLinkAction): DeepLinkAction {
  const kind = DEEP_LINK_KINDS.find((k) => k === a.kind) ?? 'unknown';

  return {
    kind,
    targetId: a.targetId,
    secondary: a.secondary,
    method: a.method,
    url: a.url,
  };
}

export function mapLaunchAction(act: DomainModels.LaunchAction): LaunchAction {
  const kind =
    act.kind === 'archive' || act.kind === 'deeplink' ? act.kind : 'none';

  return {
    kind,
    filePath: act.filePath,
    deepLink: act.deepLink ? mapDeepLink(act.deepLink) : undefined,
  };
}

export function mapGraphQlSchema(
  schema: Awaited<ReturnType<typeof ExecutionService.IntrospectGraphQL>>,
): GraphQLSchemaSummary {
  return {
    queryType: schema.queryType,
    mutationType: schema.mutationType,
    types: arr(schema.types).map((t) => ({
      name: t.name,
      kind: t.kind,
      fields: arr(t.fields).map((f) => ({
        name: f.name,
        description: f.description,
        args: arr(f.args),
        typeName: f.typeName,
      })),
    })),
  };
}
