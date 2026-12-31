import { useMemo, useState } from 'react';

import { Input } from '@/shared/ui/Input';
import { Button } from '@/shared/ui/Button';
import { FieldLabel } from '@/shared/ui/Field';
import { errorMessage } from '@/shared/lib/errors';
import type { Folder } from '@/shared/types/domain';
import { DialogFrame } from '@/shared/ui/DialogFrame';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

const ROOT = '';
const NEW_FOLDER = '\u0000new-folder';

/** "Parent / Child" labels for every folder of a collection, in tree order. */
function folderOptions(folders: readonly Folder[]) {
  const byParent = new Map<string, Folder[]>();
  for (const f of folders) {
    const key = f.parentId ?? ROOT;
    byParent.set(key, [...(byParent.get(key) ?? []), f]);
  }

  const out: { value: string; label: string }[] = [];
  const walk = (parent: string, trail: string, seen: Set<string>) => {
    const kids = [...(byParent.get(parent) ?? [])].sort(
      (a, b) => a.position - b.position || a.name.localeCompare(b.name),
    );
    for (const f of kids) {
      if (seen.has(f.id)) continue;
      const label = trail ? `${trail} / ${f.name}` : f.name;
      out.push({ value: f.id, label });
      walk(f.id, label, new Set(seen).add(f.id));
    }
  };
  walk(ROOT, '', new Set());

  return out;
}

/**
 * Asks where a never-saved request goes (collection, folder and name) instead of
 * filing it somewhere on its own. Opened by Ctrl+S or the Save button.
 */
export function SaveRequestDialog() {
  const tabId = useWorkspaceStore((s) => s.savePromptTabId);
  if (!tabId) return null;

  return <SaveRequestForm tabId={tabId} />;
}

function SaveRequestForm({ tabId }: { tabId: string }) {
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const tab = useWorkspaceStore((s) => s.tabs.find((t) => t.id === tabId));
  const close = useWorkspaceStore((s) => s.closeSavePrompt);
  const saveTo = useWorkspaceStore((s) => s.saveNewRequestTo);

  const collections = useMemo(
    () =>
      (snapshot?.collections ?? []).filter((c) => c.syncMode !== 'readonly'),
    [snapshot],
  );
  const [collectionId, setCollectionId] = useState(() => {
    const wanted = tab?.request.collectionId;
    return collections.some((c) => c.id === wanted)
      ? (wanted ?? '')
      : (collections[0]?.id ?? '');
  });
  const [folderId, setFolderId] = useState(() => {
    const wanted = tab?.request.folderId ?? '';
    return tab?.request.collectionId === collectionId ? wanted : ROOT;
  });
  const [name, setName] = useState(tab?.request.name ?? '');
  const [newFolderName, setNewFolderName] = useState('');
  const [busy, setBusy] = useState(false);
  const transport = useWorkspaceStore((s) => s.transport);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const folders = useMemo(
    () =>
      folderOptions(
        (snapshot?.folders ?? []).filter(
          (f) => f.collectionId === collectionId,
        ),
      ),
    [snapshot, collectionId],
  );

  if (!tab) return null;

  const empty = collections.length === 0;
  const creatingFolder = folderId === NEW_FOLDER;
  const folderNameMissing = creatingFolder && newFolderName.trim() === '';
  const canSave = !empty && name.trim() !== '' && !folderNameMissing && !busy;

  const submit = async () => {
    if (!canSave) return;

    let targetFolder = folderId;
    if (creatingFolder) {
      if (!transport) return;
      setBusy(true);
      try {
        const siblings = (snapshot?.folders ?? []).filter(
          (f) => f.collectionId === collectionId && !f.parentId,
        ).length;
        const created = await transport.saveFolder({
          id: '',
          collectionId,
          name: newFolderName.trim(),
          sharedAuth: { type: 'inherit' },
          sharedHeaders: [],
          position: siblings,
          updatedAt: new Date().toISOString(),
        });
        targetFolder = created.id;
      } catch (err) {
        showToast(errorMessage(err, 'Could not create the folder'), 'error');
        setBusy(false);

        return;
      }
    }

    await saveTo(collectionId, targetFolder, name);
  };

  return (
    <DialogFrame
      label="Save request"
      onClose={close}
      className="max-w-md"
      bodyClassName="flex flex-col gap-5 p-6"
    >
        <div>
          <h2 className="text-[18px] font-extrabold tracking-tight text-ink">
            Save request
          </h2>
          <p className="mt-1 text-[13px] text-muted">
            Choose where this request lives.
          </p>
        </div>

        {empty ? (
          <p className="text-[13px] text-muted">
            There is no collection to save into. Create one first.
          </p>
        ) : (
          <>
            <FieldLabel variant="stack">
              <span className="text-[12.5px] font-semibold text-muted">
                Name
              </span>
              <Input
                type="text"
                autoFocus
                value={name}
                onChange={(e) => {
                  setName(e.target.value);
                }}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') {
                    e.preventDefault();
                    void submit();
                  }
                }}
              />
            </FieldLabel>

            <div className="flex flex-col gap-1.5">
              <span className="text-[12.5px] font-semibold text-muted">
                Collection
              </span>
              <CustomSelect
                ariaLabel="Collection"
                value={collectionId}
                options={collections.map((c) => ({
                  value: c.id,
                  label: c.name,
                }))}
                onChange={(id) => {
                  setCollectionId(id);
                  setFolderId(ROOT);
                }}
                menuMinWidth="280px"
              />
            </div>

            <div className="flex flex-col gap-1.5">
              <span className="text-[12.5px] font-semibold text-muted">
                Folder
              </span>
              <CustomSelect
                ariaLabel="Folder"
                value={folderId}
                options={[
                  { value: ROOT, label: 'No folder (top level)' },
                  { value: NEW_FOLDER, label: '＋ New folder…' },
                  ...folders,
                ]}
                onChange={setFolderId}
                menuMinWidth="280px"
              />
            </div>

            {creatingFolder && (
              <FieldLabel variant="stack">
                <span className="text-[12.5px] font-semibold text-muted">
                  New folder name
                </span>
                <Input
                  type="text"
                  autoFocus
                  value={newFolderName}
                  placeholder="e.g. Authentication"
                  onChange={(e) => {
                    setNewFolderName(e.target.value);
                  }}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') {
                      e.preventDefault();
                      void submit();
                    }
                  }}
                />
                <span className="text-[12px] text-muted">
                  Created at the top level of the collection.
                </span>
              </FieldLabel>
            )}
          </>
        )}

        <div className="flex justify-end gap-2.5">
          <Button onClick={close}>Cancel</Button>
          <Button
            disabled={!canSave}
            onClick={() => {
              void submit();
            }}
            variant="primary"
          >
            Save
          </Button>
        </div>
    </DialogFrame>
  );
}
