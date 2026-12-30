import { Command } from 'cmdk';
import { useState } from 'react';
import { Search } from 'lucide-react';

import { MethodBadge } from '@/shared/ui/MethodBadge';
import { SETTINGS_PAGES } from '@/shared/lib/settingsPages';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import {
  paletteScore,
  PALETTE_ID_SEPARATOR as SEP,
} from '@/shared/lib/paletteFilter';
import {
  formatChord,
  resolveChord,
  COMMAND_REGISTRY,
} from '@/shared/lib/keybindings';

interface CommandPaletteProps {
  onRunCommand: (commandId: string) => void;
}

const MAX_RECENT = 6;

/**
 * VS Code-style Command Palette (`Ctrl+P` / `Ctrl+K`) driven by the central
 * `COMMAND_REGISTRY`. Matches command labels and keyword aliases (for example
 * "preferences" finds Settings) and floats recently run commands first.
 */
export function CommandPalette({ onRunCommand }: CommandPaletteProps) {
  const open = useWorkspaceStore((s) => s.commandPaletteOpen);
  const setOpen = useWorkspaceStore((s) => s.setCommandPaletteOpen);
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const openRequestTab = useWorkspaceStore((s) => s.openRequestTab);
  const openSettingsPage = useWorkspaceStore((s) => s.openSettingsPage);
  const setActiveEnvId = useWorkspaceStore((s) => s.setActiveEnvId);
  const [recentIds, setRecentIds] = useState<string[]>([]);

  if (!open || !snapshot) return null;

  const bindings = snapshot.settings.keybindings;

  const triggerCommand = (commandId: string) => {
    setRecentIds((prev) =>
      [commandId, ...prev.filter((id) => id !== commandId)].slice(
        0,
        MAX_RECENT,
      ),
    );
    setOpen(false);
    onRunCommand(commandId);
  };

  const visibleCommands = COMMAND_REGISTRY.filter((c) => !c.hidden);
  const sortedCommands = [...visibleCommands].sort((a, b) => {
    const ai = recentIds.indexOf(a.id);
    const bi = recentIds.indexOf(b.id);
    if (ai !== -1 && bi !== -1) return ai - bi;
    if (ai !== -1) return -1;
    if (bi !== -1) return 1;
    return 0;
  });

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label="Command Palette"
      className="fixed inset-0 z-50 flex items-start justify-center bg-black/60 pt-24"
      onClick={() => {
        setOpen(false);
      }}
      onKeyDown={(e) => {
        if (e.key === 'Escape') {
          e.preventDefault();
          e.stopPropagation();
          setOpen(false);
        }
      }}
    >
      <div
        className="w-full max-w-xl overflow-hidden rounded-2xl border border-line-strong bg-surface shadow-modal"
        onClick={(e) => {
          e.stopPropagation();
        }}
      >
        <Command label="TAPA Command Palette" filter={paletteScore}>
          <div className="flex items-center gap-2.5 border-b border-line px-4 py-3">
            <Search className="h-4 w-4 shrink-0 text-muted" />
            <Command.Input
              autoFocus
              placeholder="Search requests, environments, or run a command..."
              className="w-full bg-transparent text-[14px] text-ink outline-none placeholder:text-subtle"
            />
          </div>
          <Command.List className="max-h-[380px] overflow-y-auto p-2 text-[13px]">
            <Command.Empty className="py-8 text-center text-[13px] text-muted">
              No matching command or request.
            </Command.Empty>

            <Command.Group
              heading="Commands"
              className="px-1 py-1 [&_[cmdk-group-heading]]:px-2 [&_[cmdk-group-heading]]:py-1.5 [&_[cmdk-group-heading]]:text-[10.5px] [&_[cmdk-group-heading]]:font-bold [&_[cmdk-group-heading]]:tracking-[0.08em] [&_[cmdk-group-heading]]:text-muted [&_[cmdk-group-heading]]:uppercase"
            >
              {sortedCommands.map((cmd) => {
                const chord = resolveChord(cmd.id, bindings);
                return (
                  <Command.Item
                    key={cmd.id}
                    value={`${cmd.label}${SEP}${cmd.id}`}
                    keywords={[cmd.keywords, '']}
                    onSelect={() => {
                      triggerCommand(cmd.id);
                    }}
                    className="flex cursor-pointer items-center justify-between gap-3 rounded-lg px-3 py-2 text-[13px] font-medium text-ink aria-selected:bg-sunken"
                  >
                    <span className="truncate">{cmd.label}</span>
                    {chord && (
                      <kbd className="cl-kbd shrink-0">
                        {formatChord(chord)}
                      </kbd>
                    )}
                  </Command.Item>
                );
              })}
            </Command.Group>

            <Command.Group
              heading="Settings"
              className="mt-2 px-1 py-1 [&_[cmdk-group-heading]]:px-2 [&_[cmdk-group-heading]]:py-1.5 [&_[cmdk-group-heading]]:text-[10.5px] [&_[cmdk-group-heading]]:font-bold [&_[cmdk-group-heading]]:tracking-[0.08em] [&_[cmdk-group-heading]]:text-muted [&_[cmdk-group-heading]]:uppercase"
            >
              {SETTINGS_PAGES.map((page) => (
                <Command.Item
                  key={page.id}
                  value={`Settings ${page.label}${SEP}${page.id}`}
                  keywords={[`preferences ${page.keywords}`, page.description]}
                  onSelect={() => {
                    setOpen(false);
                    openSettingsPage(page.id);
                  }}
                  className="flex cursor-pointer items-center justify-between gap-3 rounded-lg px-3 py-2 text-[13px] font-medium text-ink aria-selected:bg-sunken"
                >
                  <span className="shrink-0">Settings → {page.label}</span>
                  <span className="truncate text-[11.5px] text-muted">
                    {page.description}
                  </span>
                </Command.Item>
              ))}
            </Command.Group>

            <Command.Group
              heading="Requests"
              className="mt-2 px-1 py-1 [&_[cmdk-group-heading]]:px-2 [&_[cmdk-group-heading]]:py-1.5 [&_[cmdk-group-heading]]:text-[10.5px] [&_[cmdk-group-heading]]:font-bold [&_[cmdk-group-heading]]:tracking-[0.08em] [&_[cmdk-group-heading]]:text-muted [&_[cmdk-group-heading]]:uppercase"
            >
              {snapshot.requests.map((req) => (
                <Command.Item
                  key={req.id}
                  value={`${req.name}${SEP}${req.id}`}
                  keywords={[`open ${req.method} ${req.url}`, '']}
                  onSelect={() => {
                    openRequestTab(req);
                    setOpen(false);
                  }}
                  className="flex cursor-pointer items-center justify-between gap-3 rounded-lg px-3 py-2 text-[13px] text-ink aria-selected:bg-sunken"
                >
                  <div className="flex min-w-0 items-center gap-2.5">
                    <MethodBadge method={req.method} compact />
                    <span className="truncate font-medium">{req.name}</span>
                  </div>
                  <span className="truncate font-mono text-[11.5px] text-muted">
                    {req.url}
                  </span>
                </Command.Item>
              ))}
            </Command.Group>

            <Command.Group
              heading="Environments"
              className="mt-2 px-1 py-1 [&_[cmdk-group-heading]]:px-2 [&_[cmdk-group-heading]]:py-1.5 [&_[cmdk-group-heading]]:text-[10.5px] [&_[cmdk-group-heading]]:font-bold [&_[cmdk-group-heading]]:tracking-[0.08em] [&_[cmdk-group-heading]]:text-muted [&_[cmdk-group-heading]]:uppercase"
            >
              {snapshot.environments
                .filter((e) => !e.isGlobal)
                .map((env, idx) => (
                  <Command.Item
                    key={env.id}
                    value={`Environment ${env.name}${SEP}${env.id}`}
                    keywords={['env switch', '']}
                    onSelect={() => {
                      setActiveEnvId(env.id);
                      setOpen(false);
                    }}
                    className="flex cursor-pointer items-center justify-between gap-3 rounded-lg px-3 py-2 text-[13px] text-ink aria-selected:bg-sunken"
                  >
                    <span className="flex items-center gap-2.5">
                      <span className="h-2 w-2 rounded-full bg-ok" />
                      <span>Environment: {env.name}</span>
                    </span>
                    {idx < 9 && (
                      <kbd className="cl-kbd shrink-0">
                        {formatChord(`Mod+Alt+${String(idx + 1)}`)}
                      </kbd>
                    )}
                  </Command.Item>
                ))}
            </Command.Group>
          </Command.List>
        </Command>
      </div>
    </div>
  );
}
