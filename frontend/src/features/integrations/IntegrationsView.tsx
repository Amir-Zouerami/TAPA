import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { ByobSyncSection } from './ByobSyncSection';
import { DeepLinkLauncher } from './DeepLinkLauncher';
import { SchematicaSection } from './SchematicaSection';
import { CurlPostmanImport } from './CurlPostmanImport';
import { ImportExportSection } from './ImportExportSection';

/**
 * Import/export, OpenAPI explorer, Schematica instance sync and BYOB sync hub.
 * Each section owns its own state and in-flight guard.
 */
export function IntegrationsView() {
  const hasSnapshot = useWorkspaceStore((s) => s.snapshot !== null);

  if (!hasSnapshot) return null;

  return (
    <div className="flex h-full flex-col gap-6 overflow-y-auto bg-surface px-[26px] py-6">
      <div>
        <span className="text-[11px] font-bold tracking-[0.09em] text-accent uppercase">
          Sync &amp; Contracts
        </span>
        <h1 className="mt-0.5 text-[26px] font-extrabold tracking-[-0.025em] text-ink">
          OpenAPI &amp; Sync
        </h1>

        <p className="mt-1 max-w-[640px] text-[13.5px] text-muted">
          Import standalone OpenAPI 3.0/3.1 specs, paste cURL or Postman
          collections, or connect a self-hosted Schematica / BYOB sync server.
        </p>
      </div>

      <div className="h-px shrink-0 bg-line" />

      <ImportExportSection />
      <CurlPostmanImport />
      <SchematicaSection />
      <ByobSyncSection />
      <DeepLinkLauncher />
    </div>
  );
}
