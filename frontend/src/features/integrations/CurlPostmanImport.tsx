import { useState } from 'react';

import { Button } from '@/shared/ui/Button';
import { Textarea } from '@/shared/ui/Textarea';
import { SectionCard } from '@/shared/ui/SectionCard';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { useAsyncAction } from './useAsyncAction';
import { STARTER_COLLECTION_ID } from './constants';

/**
 * Paste-in importers: a cURL command opens in a new tab, a Postman v2.1 JSON
 * document becomes a collection.
 */
export function CurlPostmanImport() {
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const transport = useWorkspaceStore((s) => s.transport);
  const refreshSnapshot = useWorkspaceStore((s) => s.refreshSnapshot);
  const openRequestTab = useWorkspaceStore((s) => s.openRequestTab);
  const setSidebarSection = useWorkspaceStore((s) => s.setSidebarSection);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const [curlInput, setCurlInput] = useState('');
  const [postmanRaw, setPostmanRaw] = useState('');
  const curl = useAsyncAction();
  const postman = useAsyncAction();

  const importCurl = () => {
    const command = curlInput.trim();

    if (!transport || !command) return;

    void curl.run('Invalid cURL command', async () => {
      const req = await transport.importCurl(command);

      req.collectionId = snapshot?.collections[0]?.id ?? STARTER_COLLECTION_ID;
      openRequestTab(req);
      setCurlInput('');
      showToast('Imported cURL into new tab', 'success');
    });
  };

  const importPostman = () => {
    if (!transport || !postmanRaw.trim()) return;

    void postman.run('Postman import failed', async () => {
      const col = await transport.importPostmanV21(postmanRaw);

      setPostmanRaw('');
      await refreshSnapshot();
      showToast(`Imported Postman "${col.name}"`, 'success');
      setSidebarSection('collections');
    });
  };

  return (
    <section className="grid grid-cols-1 gap-4 lg:grid-cols-2">
      <SectionCard variant="padded">
        <h3 className="mb-2 text-xs font-semibold text-ink uppercase">
          Import cURL Command
        </h3>

        <Textarea
          variant="integration"
          rows={4}
          aria-label="cURL command"
          value={curlInput}
          onChange={(e) => {
            setCurlInput(e.target.value);
          }}
          placeholder={`curl -X POST https://httpbin.org/post -H "Content-Type: application/json" -d '{"hello":"tapa"}'`}
        />

        <div className="mt-2 flex justify-end">
          <Button
            disabled={curl.pending}
            onClick={importCurl}
            size="sm"
            variant="primary"
          >
            Open in Tab
          </Button>
        </div>
      </SectionCard>

      <SectionCard variant="padded">
        <h3 className="mb-2 text-xs font-semibold text-ink uppercase">
          Import Postman Collection v2.1 JSON
        </h3>

        <Textarea
          variant="integration"
          rows={4}
          aria-label="Postman collection JSON"
          value={postmanRaw}
          onChange={(e) => {
            setPostmanRaw(e.target.value);
          }}
          placeholder="Paste Postman v2.1 JSON export here..."
        />

        <div className="mt-2 flex justify-end">
          <Button
            disabled={postman.pending}
            onClick={importPostman}
            size="sm"
            variant="primary"
          >
            Import Collection
          </Button>
        </div>
      </SectionCard>
    </section>
  );
}
