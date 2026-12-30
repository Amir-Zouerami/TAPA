import type { RefObject } from 'react';
import { Menu, ChevronDown, Command as CommandIcon } from 'lucide-react';

import { formatChord } from '@/shared/lib/keybindings';
import type { SidebarSection } from '@/shared/stores/useWorkspaceStore';

import { pageLabel } from './appConfig';

interface EnvOption {
  id: string;
  name: string;
}

interface AppHeaderProps {
  narrow: boolean;
  zenMode: boolean;
  workspaceName: string;
  sidebarSection: SidebarSection;
  activeEnvId: string;
  activeEnvName?: string;
  envOptions: EnvOption[];
  envMenuOpen: boolean;
  envHighlight: number;
  envMenuRef: RefObject<HTMLDivElement | null>;
  effectiveTheme: 'dark' | 'light';
  onToggleSidebar: () => void;
  onOpenCommandPalette: () => void;
  onToggleEnvMenu: () => void;
  onSetEnvMenuOpen: (open: boolean) => void;
  onSetEnvHighlight: (updater: number | ((prev: number) => number)) => void;
  onSelectEnv: (id: string) => void;
  onManageEnvs: () => void;
  onExportEnvs: () => void;
  onToggleTheme: () => void;
  kbd: (commandId: string) => string;
}

/**
 * Top bar showing the breadcrumb, command palette trigger, keyboard-navigable
 * environment selector, and theme toggle.
 */
export function AppHeader({
  narrow,
  zenMode,
  workspaceName,
  sidebarSection,
  activeEnvId,
  activeEnvName,
  envOptions,
  envMenuOpen,
  envHighlight,
  envMenuRef,
  effectiveTheme,
  onToggleSidebar,
  onOpenCommandPalette,
  onToggleEnvMenu,
  onSetEnvMenuOpen,
  onSetEnvHighlight,
  onSelectEnv,
  onManageEnvs,
  onExportEnvs,
  onToggleTheme,
  kbd,
}: AppHeaderProps) {
  return (
    <header className="flex h-[54px] shrink-0 items-center gap-3 border-b border-line px-6">
      {(narrow || zenMode) && (
        <button
          type="button"
          aria-label="Toggle sidebar"
          onClick={onToggleSidebar}
          className="grid h-8 w-8 place-items-center rounded-lg text-muted hover:bg-sunken hover:text-ink"
        >
          <Menu className="h-4 w-4" />
        </button>
      )}

      <div className="min-w-0 truncate text-[13px] text-muted">
        <span>{workspaceName}</span>
        <span className="mx-1.5 text-subtle">/</span>
        <b className="font-bold text-ink">{pageLabel(sidebarSection)}</b>
      </div>

      <div className="flex-1" />

      <button
        type="button"
        data-tour="palette"
        onClick={onOpenCommandPalette}
        className="hidden h-[34px] items-center gap-2 rounded-lg px-3 text-[12.5px] font-semibold whitespace-nowrap text-muted transition-colors hover:bg-sunken hover:text-ink sm:inline-flex"
      >
        <CommandIcon className="h-3.5 w-3.5" />
        <span className="hidden md:inline">Search or run a command</span>
        <kbd className="cl-kbd">{kbd('command_palette_alt')}</kbd>
      </button>

      <div
        ref={envMenuRef}
        data-tour="env"
        className="relative"
        onKeyDown={(e) => {
          if (!envMenuOpen) {
            if (e.key === 'ArrowDown') {
              e.preventDefault();
              onSetEnvMenuOpen(true);
              onSetEnvHighlight(
                Math.max(
                  0,
                  envOptions.findIndex((opt) => opt.id === activeEnvId),
                ),
              );
            }
            return;
          }
          if (e.key === 'Escape') {
            e.preventDefault();
            e.stopPropagation();
            onSetEnvMenuOpen(false);
          } else if (e.key === 'ArrowDown') {
            e.preventDefault();
            onSetEnvHighlight((i) => (i + 1) % envOptions.length);
          } else if (e.key === 'ArrowUp') {
            e.preventDefault();
            onSetEnvHighlight(
              (i) => (i - 1 + envOptions.length) % envOptions.length,
            );
          } else if (e.key === 'Enter') {
            e.preventDefault();
            const picked = envOptions[envHighlight];
            if (picked) {
              onSelectEnv(picked.id);
              onSetEnvMenuOpen(false);
            }
          }
        }}
      >
        <button
          type="button"
          aria-haspopup="listbox"
          aria-expanded={envMenuOpen}
          aria-label="Active Environment"
          title={`Select environment (${formatChord('Mod+E')})`}
          onClick={onToggleEnvMenu}
          className="inline-flex h-[34px] max-w-[14rem] items-center gap-2 rounded-lg px-3 text-[12.5px] font-semibold text-muted transition-colors hover:bg-sunken hover:text-ink"
        >
          <span
            className="h-2 w-2 shrink-0 rounded-full"
            style={{
              background: activeEnvName ? 'var(--cl-ok)' : 'var(--cl-subtle)',
            }}
          />
          <span className="truncate">{activeEnvName ?? 'No Environment'}</span>
          <ChevronDown className="h-3 w-3 shrink-0" />
        </button>

        {envMenuOpen && (
          <div
            role="listbox"
            className="cl-menu absolute top-[calc(100%+8px)] right-0 z-50 min-w-[260px]"
          >
            <div className="px-2.5 pt-1.5 pb-1 text-[10.5px] font-bold tracking-[0.08em] text-muted uppercase">
              Environments
            </div>
            {envOptions.map((opt, idx) => {
              const selected = opt.id === activeEnvId;
              return (
                <button
                  key={opt.id || 'none'}
                  type="button"
                  role="option"
                  aria-selected={selected}
                  data-highlighted={idx === envHighlight}
                  onMouseEnter={() => {
                    onSetEnvHighlight(idx);
                  }}
                  onClick={() => {
                    onSelectEnv(opt.id);
                    onSetEnvMenuOpen(false);
                  }}
                  className="cl-menu-item"
                >
                  <span
                    className="h-2 w-2 shrink-0 rounded-full"
                    style={{
                      background: opt.id ? 'var(--cl-ok)' : 'var(--cl-subtle)',
                    }}
                  />
                  <span className="truncate">{opt.name}</span>
                  {idx > 0 && idx <= 9 && (
                    <span className="ml-auto pl-4 font-mono text-[11px] font-medium whitespace-nowrap text-muted">
                      {formatChord(`Mod+Alt+${String(idx)}`)}
                    </span>
                  )}
                  {selected && (
                    <span className="font-bold text-accent">✓</span>
                  )}
                </button>
              );
            })}
            <div className="cl-menu-sep" />
            <button
              type="button"
              onClick={onManageEnvs}
              className="cl-menu-item"
            >
              <span>Manage environments…</span>
              <span className="ml-auto pl-4 font-mono text-[11px] font-medium whitespace-nowrap text-muted">
                {kbd('manage_environments')}
              </span>
            </button>
            <button
              type="button"
              onClick={onExportEnvs}
              className="cl-menu-item"
            >
              <span>Export environments…</span>
              <span className="ml-auto pl-4 font-mono text-[11px] font-medium whitespace-nowrap text-muted">
                {kbd('export_environments')}
              </span>
            </button>
          </div>
        )}
      </div>

      <button
        type="button"
        onClick={onToggleTheme}
        className="inline-flex h-[34px] items-center gap-1.5 rounded-lg px-3 text-[12.5px] font-semibold text-muted transition-colors hover:bg-sunken hover:text-ink"
        title={`Toggle theme (${kbd('toggle_theme')})`}
      >
        <span>◐</span>
        <span>{effectiveTheme === 'dark' ? 'Light' : 'Dark'}</span>
      </button>
    </header>
  );
}
