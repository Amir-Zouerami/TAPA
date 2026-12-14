import { newId } from '@/shared/lib/ids';
import { errorMessage } from '@/shared/lib/errors';
import { isHttpMethod } from '@/shared/types/domain';
import { defaultCollectionId } from '@/shared/lib/collections';
import type { ToastTone } from '@/shared/stores/workspaceTypes';
import type { WorkspaceTransport } from '@/shared/ports/transport';
import { normalizeHttpRequest } from '@/shared/lib/requestNormalize';
import type {
  HttpRequest,
  LaunchAction,
  DeepLinkAction,
  WorkspaceSnapshot,
} from '@/shared/types/domain';

/**
 * Everything launch handling may touch, injected so each kind can be unit
 * tested without the global store or a real dialog.
 */
export interface LaunchContext {
  transport: WorkspaceTransport;
  snapshot: WorkspaceSnapshot;
  confirm: (message: string) => Promise<boolean>;
  openRequestTab: (req: HttpRequest) => void;
  setActiveEnvId: (envId: string) => void;
  setSidebarSection: (section: 'environments') => void;
  refreshSnapshot: () => Promise<void>;
  showToast: (text: string, tone?: ToastTone) => void;
}

const TEMPLATE_TOKEN = /\{\{[^}]*\}\}/g;

async function handleArchive(
  filePath: string,
  ctx: LaunchContext,
): Promise<void> {
  // Importing overwrites workspace entities, so never do it without consent.
  const approved = await ctx.confirm(
    `Import the .tapa archive "${filePath}"? This can overwrite existing collections and environments.`,
  );

  if (!approved) {
    ctx.showToast('Import cancelled', 'info');

    return;
  }

  await ctx.transport.importTapaArchiveFile(filePath);
  await ctx.refreshSnapshot();
  ctx.showToast('Imported .tapa archive', 'success');
}

async function handleSchematica(
  link: DeepLinkAction,
  ctx: LaunchContext,
): Promise<void> {
  if (!link.targetId || !link.secondary) {
    ctx.showToast('Ignored malformed Schematica launch link', 'error');

    return;
  }

  // A launch link must not silently overwrite a local collection.
  const approved = await ctx.confirm(
    'A launch link wants to pull a Schematica project and may overwrite the linked collection. Continue?',
  );

  if (!approved) {
    ctx.showToast('Schematica sync cancelled', 'info');

    return;
  }

  await ctx.transport.pullSchematicaProject(link.targetId, link.secondary);
  await ctx.refreshSnapshot();
  ctx.showToast('Synced Schematica project via launch link', 'success');
}

function handleSend(link: DeepLinkAction, ctx: LaunchContext): void {
  const method = (link.method ?? 'GET').toUpperCase();

  if (!link.url || !isHttpMethod(method)) {
    ctx.showToast(
      `Ignored launch link: unsupported method "${link.method ?? ''}"`,
      'error',
    );

    return;
  }

  const collectionId = defaultCollectionId(ctx.snapshot);

  if (!collectionId) {
    ctx.showToast('Create a collection before opening launch links', 'error');

    return;
  }

  // External links must not be able to smuggle environment secrets into a
  // request the user then sends out of habit.
  const url = link.url.replace(TEMPLATE_TOKEN, '');
  const stripped = url !== link.url;

  ctx.openRequestTab(
    normalizeHttpRequest(
      {
        id: newId('req-dl'),
        collectionId,
        name: `${method} Deep Link`,
        method,
        url,
      },
      ctx.snapshot.settings,
    ),
  );
  ctx.showToast(
    stripped
      ? 'Opened from an external link: variable placeholders were removed. Review the URL before sending.'
      : 'Opened from an external link. Review the URL before sending.',
    'info',
  );
}

async function handleDeepLink(
  link: DeepLinkAction,
  ctx: LaunchContext,
): Promise<void> {
  const { snapshot } = ctx;

  switch (link.kind) {
    case 'request': {
      const target = snapshot.requests.find((r) => r.id === link.targetId);

      if (target) {
        ctx.openRequestTab(target);
      } else {
        ctx.showToast('Launch link points to an unknown request', 'error');
      }

      return;
    }

    case 'collection': {
      const first = snapshot.requests.find(
        (r) => r.collectionId === link.targetId,
      );

      if (first) {
        ctx.openRequestTab(first);
      } else {
        ctx.showToast(
          'Launch link points to an empty or unknown collection',
          'error',
        );
      }

      return;
    }

    case 'env': {
      const known = snapshot.environments.some(
        (e) => e.id === link.targetId && !e.isGlobal,
      );

      if (known && link.targetId) {
        ctx.setActiveEnvId(link.targetId);
        ctx.setSidebarSection('environments');
      } else {
        ctx.showToast('Launch link points to an unknown environment', 'error');
      }

      return;
    }

    case 'schematica':
      await handleSchematica(link, ctx);

      return;

    case 'send':
      handleSend(link, ctx);

      return;

    case 'unknown':
      ctx.showToast('Ignored unsupported launch link', 'error');
  }
}

/**
 * Executes the action the OS handed to the app at startup (`.tapa` file or
 * `tapa://` link). Every outcome is user-visible: unknown targets, invalid
 * methods and failures surface a toast instead of failing silently, and
 * destructive actions require explicit confirmation.
 */
export async function handleLaunchAction(
  launch: LaunchAction,
  ctx: LaunchContext,
): Promise<void> {
  try {
    if (launch.kind === 'archive' && launch.filePath) {
      await handleArchive(launch.filePath, ctx);
    } else if (launch.kind === 'deeplink' && launch.deepLink) {
      await handleDeepLink(launch.deepLink, ctx);
    }
  } catch (err) {
    ctx.showToast(
      `Launch action failed: ${errorMessage(err, 'unknown error')}`,
      'error',
    );
  }
}
