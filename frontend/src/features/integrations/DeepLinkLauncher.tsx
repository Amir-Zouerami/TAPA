import { useState } from 'react';

import { Input } from '@/shared/ui/Input';
import { Button } from '@/shared/ui/Button';
import { FieldLabel } from '@/shared/ui/Field';
import { SectionCard } from '@/shared/ui/SectionCard';
import { normalizeHttpRequest } from '@/shared/lib/requestNormalize';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { useAsyncAction } from './useAsyncAction';
import { parseDeepLinkAction } from './parseDeepLinkAction';
import { STARTER_COLLECTION_ID, DEEP_LINK_ID_SUFFIX_LENGTH } from './constants';

/**
 * Pastes a `tapa://` URI and performs the matching action. Parsing happens in
 * Go; the outcome is resolved by {@link parseDeepLinkAction} so every branch
 * verifies the target exists before acting.
 */
export function DeepLinkLauncher() {
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const transport = useWorkspaceStore((s) => s.transport);
  const refreshSnapshot = useWorkspaceStore((s) => s.refreshSnapshot);
  const openRequestTab = useWorkspaceStore((s) => s.openRequestTab);
  const setActiveEnvId = useWorkspaceStore((s) => s.setActiveEnvId);
  const setSidebarSection = useWorkspaceStore((s) => s.setSidebarSection);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const [uri, setUri] = useState('');
  const { run, pending } = useAsyncAction();

  if (!snapshot) return null;

  const openUri = () => {
    const raw = uri.trim();

    if (!transport || !raw) return;

    void run('Invalid tapa:// URI', async () => {
      const outcome = parseDeepLinkAction(
        await transport.parseDeepLink(raw),
        snapshot,
      );

      switch (outcome.type) {
        case 'open-request':
          openRequestTab(outcome.request);
          setSidebarSection('collections');
          return;

        case 'open-collection':
          if (outcome.firstRequest) openRequestTab(outcome.firstRequest);
          setSidebarSection('collections');
          return;

        case 'select-env':
          setActiveEnvId(outcome.envId);
          setSidebarSection('environments');
          return;

        case 'pull-schematica':
          if (
            !window.confirm(
              'Pulling this Schematica project may overwrite the linked collection. Continue?',
            )
          ) {
            return;
          }

          await transport.pullSchematicaProject(
            outcome.instanceId,
            outcome.projectId,
          );
          await refreshSnapshot();
          showToast('Synced Schematica project via deep link', 'success');
          setSidebarSection('collections');
          return;

        case 'send':
          openRequestTab(
            normalizeHttpRequest(
              {
                id: `req-dl-${crypto.randomUUID().slice(0, DEEP_LINK_ID_SUFFIX_LENGTH)}`,
                collectionId:
                  snapshot.collections[0]?.id ?? STARTER_COLLECTION_ID,
                name: `${outcome.method} Deep Link`,
                method: outcome.method,
                url: outcome.url,
              },
              snapshot.settings,
            ),
          );
          return;

        case 'not-found':
          showToast(outcome.message, 'error');
          return;
      }
    });
  };

  return (
    <SectionCard
      as="section"
      variant="padded"
      className="flex flex-wrap items-center gap-2 text-xs"
    >
      <FieldLabel
        variant="raw"
        htmlFor="deep-link-uri"
        className="font-semibold text-ink"
      >
        tapa:// Deep Link
      </FieldLabel>

      <Input
        id="deep-link-uri"
        type="text"
        value={uri}
        onChange={(e) => {
          setUri(e.target.value);
        }}
        placeholder="tapa://request/req-httpbin-get or tapa://send?method=GET&url=https://httpbin.org/get"
        className="min-w-[240px] flex-1 font-mono"
      />

      <Button disabled={pending} onClick={openUri} variant="primary">
        Open URI
      </Button>
    </SectionCard>
  );
}
