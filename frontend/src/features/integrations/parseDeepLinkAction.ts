import type {
  HTTPMethod,
  HttpRequest,
  DeepLinkAction,
} from '@/shared/types/domain';

import { HTTP_METHODS } from './constants';

/** What the UI should do for a parsed `tapa://` link. */
export type DeepLinkOutcome =
  | { type: 'open-request'; request: HttpRequest }
  | { type: 'open-collection'; firstRequest: HttpRequest | undefined }
  | { type: 'select-env'; envId: string }
  | { type: 'pull-schematica'; instanceId: string; projectId: string }
  | { type: 'send'; method: HTTPMethod; url: string }
  | { type: 'not-found'; message: string };

interface DeepLinkContext {
  collections: readonly { id: string }[];
  environments: readonly { id: string }[];
  requests: readonly HttpRequest[];
  schematicaInstances: readonly { id: string }[];
}

/** Narrows an arbitrary string to a method the request editor supports. */
export function isHttpMethod(value: string): value is HTTPMethod {
  return HTTP_METHODS.some((method) => method === value);
}

/**
 * Maps the backend's loosely typed deep-link action onto a closed set of UI
 * outcomes, verifying that every referenced entity exists so the launcher can
 * report a precise "not found" instead of a vague "parsed" toast.
 */
export function parseDeepLinkAction(
  act: DeepLinkAction,
  ctx: DeepLinkContext,
): DeepLinkOutcome {
  switch (act.kind) {
    case 'request': {
      const request = ctx.requests.find((r) => r.id === act.targetId);

      return request
        ? { type: 'open-request', request }
        : notFound('Request', act.targetId);
    }

    case 'collection': {
      const exists = ctx.collections.some((c) => c.id === act.targetId);

      if (!exists) return notFound('Collection', act.targetId);

      return {
        type: 'open-collection',
        firstRequest: ctx.requests.find((r) => r.collectionId === act.targetId),
      };
    }

    case 'env': {
      const envId = ctx.environments.find((e) => e.id === act.targetId)?.id;

      return envId
        ? { type: 'select-env', envId }
        : notFound('Environment', act.targetId);
    }

    case 'schematica': {
      const instance = ctx.schematicaInstances.find(
        (i) => i.id === act.targetId,
      );

      if (!instance || !act.secondary) {
        return notFound('Schematica instance', act.targetId);
      }

      return {
        type: 'pull-schematica',
        instanceId: instance.id,
        projectId: act.secondary,
      };
    }

    case 'send': {
      if (!act.url) return notFound('URL', undefined);

      const requested = (act.method ?? 'GET').toUpperCase();

      return {
        type: 'send',
        method: isHttpMethod(requested) ? requested : 'GET',
        url: act.url,
      };
    }

    default:
      return {
        type: 'not-found',
        message: `Unsupported link type "${act.kind}"`,
      };
  }
}

function notFound(label: string, id: string | undefined): DeepLinkOutcome {
  return {
    type: 'not-found',
    message: id ? `${label} "${id}" not found` : `${label} missing in link`,
  };
}
