import { Keyboard } from 'lucide-react';

import { SecretInput } from '@/shared/ui/SecretInput';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import type {
  ThemeMode,
  ProxyMode,
  AccentPreset,
  UserSettings,
} from '@/shared/types/domain';

import { NumberField } from './NumberField';
import { SETTING_RANGES } from './settingsLogic';
import { LABEL_CLASS, SECTION_CLASS, MONO_INPUT_CLASS } from './fieldStyles';

export { StorageSyncSection } from './StorageSyncSection';

interface SectionProps {
  settings: UserSettings;
  patch: (edits: Partial<UserSettings>) => void;
}

const ACCENT_SWATCHES: ReadonlyArray<{
  id: AccentPreset;
  label: string;
  swatch: string;
}> = [
  { id: 'blue', label: 'Blue', swatch: '#3b6cf0' },
  { id: 'indigo', label: 'Indigo', swatch: '#6366f1' },
  { id: 'flame', label: 'Flame', swatch: '#f26a1b' },
  { id: 'emerald', label: 'Emerald', swatch: '#10b981' },
  { id: 'ocean', label: 'Ocean', swatch: '#0ea5e9' },
  { id: 'berry', label: 'Berry', swatch: '#c026d3' },
];

const THEME_OPTIONS = [
  { value: 'dark' as const, label: 'Dark (Default)' },
  { value: 'light' as const, label: 'Light' },
  { value: 'system' as const, label: 'Follow system' },
];

/** Theme, accent preset swatches, and font-size controls. */
export function AppearanceSection({ settings, patch }: SectionProps) {
  const activeAccent = settings.accent ?? 'blue';

  return (
    <section className={`flex flex-col gap-6 ${SECTION_CLASS}`}>
      <div className="grid grid-cols-1 gap-5 sm:grid-cols-3">
        <div className="flex flex-col gap-1.5 text-xs">
          <span className={LABEL_CLASS}>Theme</span>
          <CustomSelect<ThemeMode>
            ariaLabel="Surface Theme"
            value={settings.theme}
            options={THEME_OPTIONS}
            onChange={(theme) => {
              patch({ theme });
            }}
          />
        </div>

        <NumberField
          label="UI Font Size (px)"
          value={settings.uiFontSize}
          range={SETTING_RANGES.uiFontSize}
          onCommit={(uiFontSize) => {
            patch({ uiFontSize });
          }}
        />

        <NumberField
          label="Editor Font Size (px)"
          value={settings.editorFontSize}
          range={SETTING_RANGES.editorFontSize}
          onCommit={(editorFontSize) => {
            patch({ editorFontSize });
          }}
        />
      </div>

      <div className="h-px bg-line" />

      <div className="flex flex-col gap-2.5">
        <span className={LABEL_CLASS}>Accent colour</span>
        <div className="flex flex-wrap gap-2.5">
          {ACCENT_SWATCHES.map((item) => {
            const selected = activeAccent === item.id;
            return (
              <button
                key={item.id}
                type="button"
                aria-pressed={selected}
                onClick={() => {
                  patch({ accent: item.id });
                }}
                className={`inline-flex h-9 items-center gap-2 rounded-lg border px-3 text-[12.5px] font-semibold transition-colors ${
                  selected
                    ? 'border-accent bg-accent-soft text-accent-ink'
                    : 'border-line text-muted hover:bg-sunken hover:text-ink'
                }`}
              >
                <span
                  className="h-3.5 w-3.5 rounded-full"
                  style={{ background: item.swatch }}
                />
                <span>{item.label}</span>
              </button>
            );
          })}
        </div>
      </div>
    </section>
  );
}

/** History retention and HTTP transport defaults. */
export function TransportSection({ settings, patch }: SectionProps) {
  return (
    <section
      className={`grid grid-cols-1 gap-4 sm:grid-cols-3 ${SECTION_CLASS}`}
    >
      <NumberField
        label="Max History Entries (default 300)"
        value={settings.maxHistory}
        range={SETTING_RANGES.maxHistory}
        onCommit={(maxHistory) => {
          patch({ maxHistory });
        }}
      />

      <NumberField
        label="Default Timeout (ms)"
        value={settings.defaultTimeoutMs}
        range={SETTING_RANGES.defaultTimeoutMs}
        onCommit={(defaultTimeoutMs) => {
          patch({ defaultTimeoutMs });
        }}
      />

      <NumberField
        label="Max Redirects"
        value={settings.maxRedirects}
        range={SETTING_RANGES.maxRedirects}
        onCommit={(maxRedirects) => {
          patch({ maxRedirects });
        }}
      />

      <div className="flex flex-col gap-1 text-xs sm:col-span-3">
        <span className={LABEL_CLASS}>Proxy</span>
        <CustomSelect<ProxyMode>
          ariaLabel="Proxy mode"
          value={settings.proxyMode ?? 'system'}
          options={PROXY_OPTIONS}
          onChange={(proxyMode) => {
            patch({ proxyMode });
          }}
          menuMinWidth="260px"
        />
        <span className="text-[12px] text-muted">
          {PROXY_HINTS[settings.proxyMode ?? 'system']}
        </span>
      </div>

      {(settings.proxyMode ?? 'system') === 'custom' && (
        <>
          <div className="flex flex-col gap-1 text-xs sm:col-span-3">
            <span className={LABEL_CLASS}>
              Proxy URL (http, https or socks5; may contain credentials)
            </span>
            <SecretInput
              ariaLabel="Proxy URL"
              value={settings.proxyUrl ?? ''}
              placeholder="http://127.0.0.1:8888"
              onChange={(proxyUrl) => {
                patch({ proxyUrl });
              }}
              className="flex-1"
              inputClassName={MONO_INPUT_CLASS}
            />
          </div>

          <label className="flex flex-col gap-1 text-xs sm:col-span-3">
            <span className={LABEL_CLASS}>
              Bypass proxy for (comma separated hosts, *.domain, or CIDR)
            </span>
            <input
              type="text"
              aria-label="Proxy bypass list"
              value={settings.proxyBypass ?? ''}
              placeholder="localhost, *.internal.example, 10.0.0.0/8"
              onChange={(e) => {
                patch({ proxyBypass: e.target.value });
              }}
              className={MONO_INPUT_CLASS}
            />
          </label>
        </>
      )}

      <label className="flex items-center gap-2 text-xs text-muted">
        <input
          type="checkbox"
          checked={settings.verifySslDefault}
          onChange={(e) => {
            patch({ verifySslDefault: e.target.checked });
          }}
          className="accent-accent"
        />
        Verify SSL certificates by default
      </label>

      <label className="flex items-center gap-2 text-xs text-muted">
        <input
          type="checkbox"
          checked={settings.followRedirects}
          onChange={(e) => {
            patch({ followRedirects: e.target.checked });
          }}
          className="accent-accent"
        />
        Follow HTTP redirects by default
      </label>
    </section>
  );
}

const PROXY_OPTIONS = [
  { value: 'system' as const, label: 'Use system proxy (default)' },
  { value: 'none' as const, label: 'No proxy' },
  { value: 'custom' as const, label: 'Custom proxy' },
];

const PROXY_HINTS: Record<ProxyMode, string> = {
  system:
    'Follows your operating system proxy, or the HTTP_PROXY / HTTPS_PROXY / NO_PROXY environment variables. A proxy set on a request still wins.',
  none: 'Connect directly and ignore any system proxy. A proxy set on a request still wins.',
  custom:
    'Send requests through this proxy. Requests to localhost and loopback addresses are not proxied.',
};

/** Editable keyboard shortcut list. */
export function KeybindingsSection({ settings, patch }: SectionProps) {
  return (
    <section className={SECTION_CLASS}>
      <div className="mb-3 flex items-center gap-2 text-xs font-semibold text-ink uppercase">
        <Keyboard className="h-4 w-4 text-accent" />
        Keyboard Shortcuts (Active Dynamically)
      </div>

      <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
        {settings.keybindings.map((kb) => (
          <div
            key={kb.action}
            className="flex items-center justify-between rounded border border-line/70 bg-canvas px-3 py-1.5 text-xs"
          >
            <span className="text-muted">{kb.label}</span>
            <input
              type="text"
              aria-label={`Shortcut for ${kb.label}`}
              value={kb.shortcut}
              onChange={(e) => {
                patch({
                  keybindings: settings.keybindings.map((item) =>
                    item.action === kb.action
                      ? { ...item, shortcut: e.target.value }
                      : item,
                  ),
                });
              }}
              className="w-28 rounded border border-line bg-surface px-2 py-0.5 text-center font-mono text-[11px] text-ink focus-visible:ring-1 focus-visible:ring-accent focus-visible:outline-none"
            />
          </div>
        ))}
      </div>
    </section>
  );
}
