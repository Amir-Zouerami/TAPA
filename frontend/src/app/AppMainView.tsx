import { GuideView } from '@/features/guide/GuideView';
import { HistoryView } from '@/features/history/HistoryView';
import { RealtimeView } from '@/features/realtime/RealtimeView';
import { SettingsView } from '@/features/settings/SettingsView';
import { WorkbenchView } from '@/features/workbench/WorkbenchView';
import type { SidebarSection } from '@/shared/stores/workspaceTypes';
import { EnvironmentsView } from '@/features/environments/EnvironmentsView';
import { IntegrationsView } from '@/features/integrations/IntegrationsView';

interface AppMainViewProps {
  section: SidebarSection;
}

/** Switches the active main workspace view based on the selected sidebar section. */
export function AppMainView({ section }: AppMainViewProps) {
  switch (section) {
    case 'realtime':
      return <RealtimeView />;
    case 'environments':
      return <EnvironmentsView />;
    case 'history':
      return <HistoryView />;
    case 'integrations':
      return <IntegrationsView />;
    case 'guide':
      return <GuideView />;
    case 'settings':
      return <SettingsView />;
    default:
      return <WorkbenchView />;
  }
}
