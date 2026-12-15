interface AppStatusBarProps {
  workspaceName: string;
  workspaceColor: string;
  activeEnvName?: string;
  storageBackend: 'sqlite' | 'postgres';
  kbd: (commandId: string) => string;
}

/**
 * Bottom 28px status bar displaying active workspace, environment, storage
 * backend, and key shortcut hints.
 */
export function AppStatusBar({
  workspaceName,
  workspaceColor,
  activeEnvName,
  storageBackend,
  kbd,
}: AppStatusBarProps) {
  return (
    <footer
      data-tour="statusbar"
      data-workspace-color={workspaceColor ? 'true' : undefined}
      className="cl-statusbar"
    >
      <div className="flex items-center gap-4 truncate">
        <span>
          Workspace: <strong className="font-semibold">{workspaceName}</strong>
        </span>
        <span>
          Env:{' '}
          <strong className="font-semibold text-ink">
            {activeEnvName ?? 'None'}
          </strong>
        </span>
        <span className="hidden sm:inline">
          Storage:{' '}
          <strong className="font-semibold text-ink">
            {storageBackend === 'postgres' ? 'PostgreSQL' : 'SQLite'}
          </strong>
        </span>
      </div>
      <div className="hidden items-center gap-3 md:flex">
        <span className="flex items-center gap-1">
          <kbd className="cl-kbd">{kbd('send_request')}</kbd> Send
        </span>
        <span className="flex items-center gap-1">
          <kbd className="cl-kbd">{kbd('command_palette')}</kbd> Palette
        </span>
        <span className="flex items-center gap-1">
          <kbd className="cl-kbd">{kbd('toggle_zen')}</kbd> Sidebar
        </span>
      </div>
    </footer>
  );
}
