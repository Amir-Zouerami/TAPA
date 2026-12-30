import { Switch } from '@/shared/ui/Switch';

interface InsecureTlsToggleProps {
  checked: boolean;
  onChange: (checked: boolean) => void;
}

/**
 * Opt-in for development servers with self-signed certificates. It stays off by default and says
 * plainly what it disables, because a skipped certificate check exposes the connection to
 * interception.
 */
export function InsecureTlsToggle({
  checked,
  onChange,
}: InsecureTlsToggleProps) {
  return (
    <div className="flex items-center gap-2.5 text-[12.5px] text-muted">
      <Switch
        checked={checked}
        onChange={onChange}
        label="Skip certificate verification (self-signed dev servers only)"
      />
      <span>Skip certificate verification (self-signed dev servers only)</span>
    </div>
  );
}
