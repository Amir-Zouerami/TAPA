import { SwitchRow } from '@/shared/ui/Switch';

interface AgentsSwitchRowProps {
  label: string;
  description: string;
  checked: boolean;
  onChange: (next: boolean) => void;
  disabled?: boolean;
}

/** Single accessible toggle row matching the Campfire Lantern flat settings layout. */
export function AgentsSwitchRow(props: AgentsSwitchRowProps) {
  return <SwitchRow {...props} />;
}
