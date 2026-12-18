import { useState } from 'react';

import { KeyValueTable } from '@/shared/ui/KeyValueTable';
import type { OpenTab } from '@/shared/stores/useWorkspaceStore';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { BodyTab } from './BodyTab';
import { ParamsTab } from './ParamsTab';
import { ScriptsTab } from './ScriptsTab';
import { TransportTab } from './TransportTab';
import { Tabs, tabId, panelId } from './Tabs';
import { RequestAuthPanel } from './RequestAuthPanel';
import { WorkspaceCookieJarPanel } from './WorkspaceCookieJarPanel';

type RequestSubTab =
  'params' | 'headers' | 'auth' | 'body' | 'cookies' | 'scripts' | 'transport';

const REQUEST_TABS: readonly { id: RequestSubTab; label: string }[] = [
  { id: 'params', label: 'Params' },
  { id: 'headers', label: 'Headers' },
  { id: 'auth', label: 'Auth' },
  { id: 'body', label: 'Body' },
  { id: 'cookies', label: 'Cookies' },
  { id: 'scripts', label: 'Scripts' },
  { id: 'transport', label: 'Transport' },
];

const ID_PREFIX = 'request-editor';

interface RequestEditorTabsProps {
  tab: OpenTab;
  theme: 'lantern-light' | 'lantern-dark';
  fontSize: number;
}

/** Tabbed request editor (params, headers, auth, body, cookies, ...). */
export function RequestEditorTabs({
  tab,
  theme,
  fontSize,
}: RequestEditorTabsProps) {
  const updateActiveRequest = useWorkspaceStore((s) => s.updateActiveRequest);
  const [active, setActive] = useState<RequestSubTab>('params');
  const { request } = tab;

  return (
    <div className="flex h-full flex-col overflow-hidden bg-surface">
      <Tabs
        tabs={REQUEST_TABS}
        value={active}
        onChange={setActive}
        label="Request sections"
        idPrefix={ID_PREFIX}
        className="px-5 pt-2"
      />

      <div
        role="tabpanel"
        id={panelId(ID_PREFIX)}
        aria-labelledby={tabId(ID_PREFIX, active)}
        className="flex-1 overflow-y-auto px-5 py-3"
      >
        {active === 'params' && <ParamsTab request={request} />}

        {active === 'headers' && (
          <>
            <KeyValueTable
              rows={request.headers}
              onChange={(headers) => {
                updateActiveRequest((prev) => ({ ...prev, headers }));
              }}
              collectionId={request.collectionId}
              keyPlaceholder="Header"
              emptyLabel="No custom headers"
              allowSecretToggle
            />
            <SecretToggleHint />
          </>
        )}

        {active === 'auth' && (
          <RequestAuthPanel
            auth={request.auth}
            collectionId={request.collectionId}
            onChange={(auth) => {
              updateActiveRequest((prev) => ({ ...prev, auth }));
            }}
          />
        )}

        {active === 'body' && (
          <BodyTab
            request={request}
            tabId={tab.id}
            theme={theme}
            fontSize={fontSize}
          />
        )}

        {active === 'cookies' && (
          <div>
            <KeyValueTable
              rows={request.cookies}
              onChange={(cookies) => {
                updateActiveRequest((prev) => ({ ...prev, cookies }));
              }}
              collectionId={request.collectionId}
              keyPlaceholder="Cookie Name"
              emptyLabel="No request cookies"
              allowSecretToggle
            />
            <WorkspaceCookieJarPanel />
          </div>
        )}

        {active === 'scripts' && (
          <ScriptsTab request={request} theme={theme} fontSize={fontSize} />
        )}

        {active === 'transport' && <TransportTab request={request} />}
      </div>
    </div>
  );
}

/** Explains what the "secret" checkbox protects, and what it does not. */
function SecretToggleHint() {
  return (
    <p className="mt-2 text-[11px] text-subtle">
      Values marked secret are kept in the OS keychain, not in the workspace
      database. Anything typed into the URL or request body is stored as
      written; use a <code>{'{{variable}}'}</code> for those.
    </p>
  );
}
