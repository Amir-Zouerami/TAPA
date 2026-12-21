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
    <label className="flex items-center gap-1.5 text-[11px] text-muted">
      <input
        type="checkbox"
        checked={checked}
        onChange={(e) => {
          onChange(e.target.checked);
        }}
        className="accent-accent"
      />
      Skip certificate verification (self-signed dev servers only)
    </label>
  );
}
