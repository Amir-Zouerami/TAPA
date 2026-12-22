import { useState } from 'react';
import { FileCode2, FolderDown } from 'lucide-react';

import { copyTextToClipboard } from '@/shared/lib/clipboard';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { useAsyncAction } from './useAsyncAction';
import { STARTER_COLLECTION_ID } from './constants';
import { FilePickerButton } from './FilePickerButton';
import {
  TEXT_INPUT,
  CHIP_BUTTON,
  SECTION_CARD,
  PRIMARY_BUTTON,
  SECONDARY_BUTTON,
} from './styles';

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

const COLLECTION_EXPORTS = [
  ['openapi', 'Export Collection as OpenAPI 3.1:'],
  ['postman', 'Export Collection as Postman v2.1:'],
  ['openapi-yaml', 'Export Collection as OpenAPI 3.1 YAML:'],
] as const;

type CollectionExportKind = (typeof COLLECTION_EXPORTS)[number][0];

const EXPORT_LABELS: Record<CollectionExportKind, string> = {
  openapi: 'OpenAPI 3.1 JSON',
  postman: 'Postman v2.1 JSON',
  'openapi-yaml': 'OpenAPI YAML',
};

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
  const { run, pending } = useAsyncAction();

  if (!snapshot) return null;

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
    <section className={SECTION_CARD} aria-busy={pending}>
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
            className="inline-flex items-center gap-2 rounded-md border border-line bg-sunken px-3 py-1.5 text-xs font-medium text-ink hover:border-accent"
          >
            <FolderDown className="h-3.5 w-3.5" />
            Upload OpenAPI JSON / YAML
          </FilePickerButton>

          <div className="flex flex-1 items-center gap-2">
            <input
              type="url"
              aria-label="OpenAPI document URL"
              value={openApiUrl}
              onChange={(e) => {
                setOpenApiUrl(e.target.value);
              }}
              placeholder="https://petstore3.swagger.io/api/v3/openapi.json"
              className={`flex-1 font-mono ${TEXT_INPUT}`}
            />

            <button
              type="button"
              disabled={pending}
              onClick={importOpenApiUrl}
              className={PRIMARY_BUTTON}
            >
              Load URL
            </button>
          </div>
        </div>

        {COLLECTION_EXPORTS.map(([kind, label]) => (
          <div key={kind} className={ROW_CLASS}>
            <span>{label}</span>

            {snapshot.collections.map((c) => (
              <button
                key={c.id}
                type="button"
                disabled={pending}
                onClick={() => {
                  exportCollection(kind, c.id);
                }}
                className={CHIP_BUTTON}
              >
                {c.name}
              </button>
            ))}
          </div>
        ))}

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
              className="rounded border border-line bg-canvas px-2.5 py-1 text-muted hover:border-accent"
            >
              {label}
            </FilePickerButton>
          ))}

          <button
            type="button"
            disabled={pending}
            onClick={exportTapaArchive}
            className={`ml-auto ${SECONDARY_BUTTON}`}
          >
            Export .tapa Archive
          </button>

          <button
            type="button"
            disabled={pending}
            onClick={backupDatabase}
            className={SECONDARY_BUTTON}
          >
            Backup Database
          </button>
        </div>
      </div>
    </section>
  );
}
