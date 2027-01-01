import { useState } from 'react';
import { Group, Panel, Separator } from 'react-resizable-panels';

import { Button } from '@/shared/ui/Button';
import { TappyMascot } from '@/shared/ui/TappyMascot';
import { useMediaQuery } from '@/shared/lib/useMediaQuery';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { useCodegen } from './useCodegen';
import { RequestUrlBar } from './RequestUrlBar';
import { CodegenDialog } from './CodegenDialog';
import { useCurlPasteTab } from './useCurlPasteTab';
import { RequestTabStrip } from './RequestTabStrip';
import { useResolvedTheme } from './useResolvedTheme';
import { UnsavedTabDialog } from './UnsavedTabDialog';
import { ResponseInspector } from './ResponseInspector';
import { RequestEditorTabs } from './RequestEditorTabs';
import { VariableInspectorBar } from './VariableInspectorBar';
import { useVariableInspection } from './useVariableInspection';

/**
 * Multi-tab HTTP Workbench with pooled Monaco editor, cURL paste auto-detection,
 * variable scope preview, resizable request/response split, and codegen modal.
 */
export function WorkbenchView() {
  const fontSize = useWorkspaceStore(
    (s) => s.snapshot?.settings.editorFontSize,
  );
  const hasSnapshot = useWorkspaceStore((s) => s.snapshot !== null);
  const activeTab = useWorkspaceStore(
    (s) => s.tabs.find((t) => t.id === s.activeTabId) ?? null,
  );
  const createBlankTab = useWorkspaceStore((s) => s.createBlankTab);
  const theme = useResolvedTheme();
  const codegen = useCodegen();
  useCurlPasteTab();
  const inspection = useVariableInspection(activeTab);
  const [splitOrientation, setSplitOrientation] = useState<
    'horizontal' | 'vertical'
  >('horizontal');
  // Side-by-side panes get unusably narrow on small windows, so stack them there.
  const narrowViewport = useMediaQuery('(max-width: 900px)');
  const orientation = narrowViewport ? 'vertical' : splitOrientation;

  if (!hasSnapshot || fontSize === undefined) return null;

  return (
    <div className="flex h-full flex-col overflow-hidden">
      <RequestTabStrip />

      {!activeTab ? (
        <div className="flex flex-1 flex-col items-center justify-center gap-4 text-[13px] text-muted">
          <TappyMascot className="h-24 w-24 opacity-90" />
          <p>No request tab open.</p>
          <Button
            onClick={() => {
              createBlankTab();
            }}
            variant="primary"
          >
            New Request
          </Button>
        </div>
      ) : (
        <>
          <div className="bg-surface">
            <RequestUrlBar
              tab={activeTab}
              narrowViewport={narrowViewport}
              splitOrientation={splitOrientation}
              onToggleSplit={() => {
                setSplitOrientation((prev) =>
                  prev === 'horizontal' ? 'vertical' : 'horizontal',
                );
              }}
              onInspectVars={() => {
                void inspection.inspect();
              }}
              onOpenCodegen={() => {
                void codegen.generate(activeTab.request, codegen.target);
              }}
            />

            {inspection.vars && (
              <div className="px-[26px] pb-3">
                <VariableInspectorBar
                  vars={inspection.vars}
                  onDismiss={inspection.dismiss}
                />
              </div>
            )}

            {/* Single inset divider between address row and request/response panels */}
            <div className="mx-[26px] h-px bg-line" />
          </div>

          <Group orientation={orientation} className="min-h-0 flex-1 bg-surface">
            <Panel defaultSize={48} minSize={28}>
              <RequestEditorTabs
                tab={activeTab}
                theme={theme}
                fontSize={fontSize}
              />
            </Panel>

            <Separator
              className={
                orientation === 'horizontal'
                  ? 'w-px bg-line transition-colors hover:bg-accent'
                  : 'h-px bg-line transition-colors hover:bg-accent'
              }
            />

            <Panel defaultSize={52} minSize={28}>
              <ResponseInspector
                tabId={activeTab.id}
                requestId={activeTab.request.id}
                collectionId={activeTab.request.collectionId}
                method={activeTab.request.method}
                result={activeTab.result}
                executing={Boolean(activeTab.executingId)}
                error={activeTab.error}
                theme={theme}
                fontSize={fontSize}
              />
            </Panel>
          </Group>
        </>
      )}

      {codegen.open && activeTab && (
        <CodegenDialog
          target={codegen.target}
          snippet={codegen.snippet}
          theme={theme}
          fontSize={fontSize}
          onSelectTarget={(target) => {
            void codegen.generate(activeTab.request, target);
          }}
          onClose={codegen.close}
        />
      )}

      <UnsavedTabDialog />
    </div>
  );
}
