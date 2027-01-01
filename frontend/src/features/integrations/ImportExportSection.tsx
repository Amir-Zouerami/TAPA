import { useState } from 'react';
import { FileCode2, FolderDown } from 'lucide-react';

import { Input } from '@/shared/ui/Input';
import { Button } from '@/shared/ui/Button';
import { SectionCard } from '@/shared/ui/SectionCard';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import { copyTextToClipboard } from '@/shared/lib/clipboard';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { useAsyncAction } from './useAsyncAction';
import { STARTER_COLLECTION_ID } from './constants';
import { FilePickerButton } from './FilePickerButton';

type ExtraImportKind = 'bruno' | 'har' | 'insomnia' | 'tapa' | 'wsdl';

const EXTRA_IMPORTS: readonly {
  kind: ExtraImportKind;
  label: string;
  accept: string;
}[] = [
  { kind: 'bruno', label: 'Bruno (.bru)', accept: '.bru' },
  { kind: 'har', label: 'HAR (.har)', accept: '.har,.json' },
  { kind: 'insomnia', label: 'Insomnia v4 (.json)', accept: '.json' },
  { kind: 'wsdl', label: 'SOAP WSDL (.wsdl)', accept: '.wsdl,.xml' },
  { kind: 'tapa', label: 'Import .tapa', accept: '.tapa,.json' },
];

type CollectionExportKind = 'openapi' | 'postman' | 'openapi-yaml';

const EXPORT_LABELS: Record<CollectionExportKind, string> = {
  openapi: 'OpenAPI 3.1 JSON',
  postman: 'Postman v2.1 JSON',
  'openapi-yaml': 'OpenAPI 3.1 YAML',
};

const EXPORT_FORMAT_OPTIONS = (
  Object.keys(EXPORT_LABELS) as CollectionExportKind[]
).map((kind) => ({ value: kind, label: EXPORT_LABELS[kind] }));

const ROW_CLASS =
  'flex flex-wrap items-center gap-2 border-t border-line/60 pt-2.5 text-xs text-subtle';

/**
 * OpenAPI upload/URL import, collection exports, the other importers and
 * workspace backup. All actions share one in-flight guard so a double click
 * cannot create duplicate collections.
 */
export function ImportExportSection() {
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const transport = useWorkspaceStore((s) => s.transport);
  const refreshSnapshot = useWorkspaceStore((s) => s.refreshSnapshot);
  const openRequestTab = useWorkspaceStore((s) => s.openRequestTab);
  const setSidebarSection = useWorkspaceStore((s) => s.setSidebarSection);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const [openApiUrl, setOpenApiUrl] = useState('');
  const [exportCollectionId, setExportCollectionId] = useState('');
  const [exportKind, setExportKind] = useState<CollectionExportKind>('openapi');
  const { run, pending } = useAsyncAction();

  if (!snapshot) return null;

  // A collection that was deleted since it was picked falls back to the first one.
  const exportTargetId = snapshot.collections.some(
    (c) => c.id === exportCollectionId,
  )
    ? exportCollectionId
    : (snapshot.collections[0]?.id ?? '');

  const importTargetCollectionId =
    snapshot.collections[0]?.id ?? STARTER_COLLECTION_ID;

  const finishCollectionImport = async (label: string, name: string) => {
    await refreshSnapshot();
    showToast(`Imported ${label} "${name}"`, 'success');
    setSidebarSection('collections');
  };

  const copyWithToast = async (text: string, label: string) => {
    const copied = await copyTextToClipboard(text);

    showToast(
      copied ? `Copied ${label} to clipboard` : 'Clipboard copy failed',
      copied ? 'success' : 'error',
    );
  };

  const importOpenApiFile = (file: File) => {
    if (!transport) return;

    void run('OpenAPI import failed', async () => {
      const raw = await file.text();
      const col = await transport.importOpenApiFile(raw, file.name);

      await finishCollectionImport('OpenAPI', col.name);
    });
  };

  const importOpenApiUrl = () => {
    const url = openApiUrl.trim();

    if (!transport || !url) return;

    void run('Failed to fetch OpenAPI URL', async () => {
      const col = await transport.importOpenApiUrl(url);

      setOpenApiUrl('');
      await finishCollectionImport('OpenAPI', col.name);
    });
  };

  const importExtraFile = (kind: ExtraImportKind, file: File) => {
    if (!transport) return;

    if (
      kind === 'tapa' &&
      !window.confirm(
        `Import "${file.name}"?\n\nItems in this archive replace existing collections, requests and environments that share the same ids. Open clean tabs will be refreshed.`,
      )
    ) {
      return;
    }

    void run(`Failed to import ${kind}`, async () => {
      const raw = await file.text();

      switch (kind) {
        case 'bruno': {
          const req = await transport.importBrunoFile(raw, file.name);

          req.collectionId = importTargetCollectionId;
          openRequestTab(req);
          showToast(`Imported Bruno "${req.name}"`, 'success');
          return;
        }

        case 'har':
          await finishCollectionImport(
            'HAR',
            (await transport.importHarFile(raw)).name,
          );
          return;

        case 'wsdl':
          await finishCollectionImport(
            'WSDL',
            (await transport.importWsdlFile(raw, file.name)).name,
          );
          return;

        case 'insomnia':
          await finishCollectionImport(
            'Insomnia',
            (await transport.importInsomniaV4(raw)).name,
          );
          return;

        case 'tapa':
          await transport.importTapaArchive(raw);
          await refreshSnapshot();
          showToast('Imported .tapa workspace archive', 'success');
          return;
      }
    });
  };

  const exportCollection = (
    kind: CollectionExportKind,
    collectionId: string,
  ) => {
    if (!transport) return;

    void run('Export failed', async () => {
      const text =
        kind === 'openapi'
          ? await transport.exportCollectionOpenApi(collectionId)
          : kind === 'postman'
            ? await transport.exportCollectionPostman(collectionId)
            : await transport.exportCollectionOpenApiYaml(collectionId);

      await copyWithToast(text, EXPORT_LABELS[kind]);
    });
  };

  const exportTapaArchive = () => {
    if (!transport) return;

    void run('Archive export failed', async () => {
      await copyWithToast(
        await transport.exportTapaArchive(),
        '.tapa portable archive JSON',
      );
    });
  };

  const backupDatabase = () => {
    if (!transport) return;

    void run('Backup failed', async () => {
      const path = await transport.exportDatabaseBackup();

      showToast(`Database backup saved to ${path}`, 'success');
    });
  };

  return (
    <SectionCard as="section" variant="padded" aria-busy={pending}>
      <div className="mb-3 flex items-center gap-2 text-sm font-semibold text-ink">
        <FileCode2 className="h-4 w-4 text-accent" />
        Standalone OpenAPI 3.0 / 3.1 Explorer
      </div>

      <div className="flex flex-col gap-3">
        <div className="flex flex-wrap items-center gap-3">
          <FilePickerButton
            accept=".json,.yaml,.yml"
            disabled={pending}
            onFile={importOpenApiFile}
          >
            <FolderDown className="h-3.5 w-3.5" />
            Upload OpenAPI JSON / YAML
          </FilePickerButton>

          <div className="flex flex-1 items-center gap-2">
            <Input
              type="url"
              aria-label="OpenAPI document URL"
              value={openApiUrl}
              onChange={(e) => {
                setOpenApiUrl(e.target.value);
              }}
              placeholder="https://petstore3.swagger.io/api/v3/openapi.json"
              className="flex-1 font-mono"
            />

            <Button
              disabled={pending}
              onClick={importOpenApiUrl}
              variant="primary"
            >
              Load URL
            </Button>
          </div>
        </div>

        <div className={ROW_CLASS}>
          <span>Export a collection:</span>

          {snapshot.collections.length === 0 ? (
            <span>There are no collections to export yet.</span>
          ) : (
            <>
              <CustomSelect
                ariaLabel="Collection to export"
                value={exportTargetId}
                options={snapshot.collections.map((c) => ({
                  value: c.id,
                  label: c.name,
                }))}
                onChange={setExportCollectionId}
                className="w-60"
                menuMinWidth="260px"
                disabled={pending}
              />

              <CustomSelect
                ariaLabel="Export format"
                value={exportKind}
                options={EXPORT_FORMAT_OPTIONS}
                onChange={setExportKind}
                className="w-48"
                disabled={pending}
              />

              <Button
                disabled={pending}
                onClick={() => {
                  exportCollection(exportKind, exportTargetId);
                }}
                size="sm"
              >
                Copy export
              </Button>
            </>
          )}
        </div>

        <p className="text-[11px] text-subtle">
          Exports are copied to the clipboard, which other apps may be able to
          read. Clear it after pasting if the content is sensitive.
        </p>

        <div className="flex flex-wrap items-center gap-2 border-t border-line/60 pt-2.5 text-xs">
          <span className="text-subtle">Import Other Formats:</span>

          {EXTRA_IMPORTS.map(({ kind, label, accept }) => (
            <FilePickerButton
              key={kind}
              accept={accept}
              disabled={pending}
              onFile={(file) => {
                importExtraFile(kind, file);
              }}
            >
              {label}
            </FilePickerButton>
          ))}

          <Button
            className="ml-auto"
            disabled={pending}
            onClick={exportTapaArchive}
            size="sm"
          >
            Export .tapa Archive
          </Button>

          <Button disabled={pending} onClick={backupDatabase} size="sm">
            Backup Database
          </Button>
        </div>
      </div>
    </SectionCard>
  );
}
