import { useState, useEffect } from 'react';

import { SwitchRow } from '@/shared/ui/Switch';
import { SecretInput } from '@/shared/ui/SecretInput';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import { formatChord, chordFromEvent } from '@/shared/lib/keybindings';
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
        <div className="flex flex-col gap-1.5">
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
      className={`grid grid-cols-1 gap-x-6 gap-y-5 sm:grid-cols-3 ${SECTION_CLASS}`}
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

      <div className="flex flex-col gap-1.5 sm:col-span-3">
        <span className={LABEL_CLASS}>Proxy</span>
        <div className="max-w-[360px]">
        <CustomSelect<ProxyMode>
          ariaLabel="Proxy mode"
          value={settings.proxyMode ?? 'system'}
          options={PROXY_OPTIONS}
          onChange={(proxyMode) => {
            patch({ proxyMode });
          }}
          menuMinWidth="260px"
        />
        </div>
        <p className="mt-1.5 max-w-[620px] text-[13px] leading-relaxed text-muted">
          {PROXY_HINTS[settings.proxyMode ?? 'system']}
        </p>
      </div>

      {(settings.proxyMode ?? 'system') === 'custom' && (
        <>
          <div className="flex flex-col gap-1.5 sm:col-span-3">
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

          <label className="flex flex-col gap-1.5 sm:col-span-3">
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

      <div className="sm:col-span-3">
        <SwitchRow
          label="Follow redirects"
          description="Redirect hops are shown in the Network tab."
          checked={settings.followRedirects}
          onChange={(followRedirects) => {
            patch({ followRedirects });
          }}
        />
        <SwitchRow
          label="Verify TLS certificates"
          description="Turn off only for local development servers."
          checked={settings.verifySslDefault}
          onChange={(verifySslDefault) => {
            patch({ verifySslDefault });
          }}
        />
      </div>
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

/** Keyboard shortcut list: press Change, then the new keys. */
export function KeybindingsSection({ settings, patch }: SectionProps) {
  const [recording, setRecording] = useState<string | null>(null);

  useEffect(() => {
    if (recording === null) return;

    // Tells the global shortcut handler to stand aside while keys are being recorded.
    document.body.dataset.recordingShortcut = '1';

    const onKeyDown = (e: KeyboardEvent) => {
      e.preventDefault();
      e.stopPropagation();
      if (e.key === 'Escape') {
        setRecording(null);
        return;
      }

      const chord = chordFromEvent(e);
      if (!chord) return;

      patch({
        keybindings: settings.keybindings.map((item) =>
          item.action === recording ? { ...item, shortcut: chord } : item,
        ),
      });
      setRecording(null);
    };

    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => {
      delete document.body.dataset.recordingShortcut;
      window.removeEventListener('keydown', onKeyDown, { capture: true });
    };
  }, [recording, settings.keybindings, patch]);

  return (
    <section className={`flex flex-col gap-4 ${SECTION_CLASS}`}>
      <p className="text-[13px] text-muted">
        Click Change, then press the new keys. Press Esc to cancel.
      </p>
      <table className="w-full border-collapse text-[13px]">
        <thead>
          <tr>
            <th className="border-b border-line px-2 py-2 text-left text-[10.5px] font-bold tracking-[0.07em] text-muted uppercase">
              Action
            </th>
            <th className="border-b border-line px-2 py-2 text-left text-[10.5px] font-bold tracking-[0.07em] text-muted uppercase">
              Shortcut
            </th>
            <th className="border-b border-line" />
          </tr>
        </thead>
        <tbody>
          {settings.keybindings.map((kb) => (
            <tr key={kb.action} className="hover:bg-sunken/55">
              <td className="border-b border-line px-2 py-2.5 text-ink">
                {kb.label}
              </td>
              <td className="border-b border-line px-2 py-2.5">
                {recording === kb.action ? (
                  <span className="text-[12.5px] text-accent">
                    Press the new keys…
                  </span>
                ) : (
                  <kbd className="cl-kbd">{formatChord(kb.shortcut)}</kbd>
                )}
              </td>
              <td className="border-b border-line px-2 py-2.5 text-right">
                <button
                  type="button"
                  aria-label={`Change shortcut for ${kb.label}`}
                  onClick={() => {
                    setRecording(recording === kb.action ? null : kb.action);
                  }}
                  className="inline-flex h-[30px] items-center rounded-[9px] px-3 text-[12px] font-bold text-muted hover:text-ink"
                >
                  {recording === kb.action ? 'Cancel' : 'Change'}
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}
