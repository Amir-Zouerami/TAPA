package services

import (
	"context"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

// Host-only controls are plain functions rather than Suite methods on purpose: the desktop
// shell exposes every exported method of the service to the web view (and so to any script that
// might ever run in it). Anything that only the host process may do must stay out of that surface.

// AttachFileSaver installs the native "Save as" dialog used by SaveResponseToFile and SaveTextFile.
func AttachFileSaver(s *Suite, saver ports.FileSaver) {
	s.setFileSaver(saver)
}

// AttachURLOpener installs the browser launcher used by OpenReleasePage.
func AttachURLOpener(s *Suite, opener ports.URLOpener) {
	s.opener = opener
}

// AttachFilePicker installs the native "Open" dialog used to choose a backup to restore.
func AttachFilePicker(s *Suite, picker ports.FilePicker) {
	s.picker = picker
}

// AttachFolderOpener installs the launcher that shows the data folder in the file manager.
func AttachFolderOpener(s *Suite, opener ports.FolderOpener) {
	s.folders = opener
}

// AttachWorkspaceHost installs the workspace registry and isolated store opener.
func AttachWorkspaceHost(s *Suite, host WorkspaceHost, closeCurrent func() error) {
	activeID := domain.DefaultWorkspaceID
	if host != nil {
		if state, err := host.Load(); err == nil && state.ActiveID != "" {
			activeID = state.ActiveID
		}
	}
	s.workspaces.setHost(host, activeID, closeCurrent)
}

// AttachEventBus installs the change-event bus used to notify the desktop UI of live updates.
func AttachEventBus(s *Suite, bus ports.EventBus) {
	s.bus = bus
}

// AttachLoadTestSink installs a host callback that streams live load test telemetry snapshots.
func AttachLoadTestSink(s *Suite, sink func(ev domain.LoadTestProgressEvent)) {
	s.loadTestSink = sink
}

// AttachSessionLister installs the live agent session tracker for Settings > Agents (MCP).
func AttachSessionLister(s *Suite, sessions ports.SessionLister) {
	s.sessions = sessions
}

// AttachAgentHTTPStatus installs the reporter of the loopback HTTP MCP server for Settings > Agents.
func AttachAgentHTTPStatus(s *Suite, status ports.AgentHTTPStatusProvider) {
	s.httpStatus = status
}

// ResolveAgentHTTPToken reads the loopback HTTP MCP bearer token from the keychain for the host
// process only. Keeping this out of Suite prevents the web view or agents from reading it.
func ResolveAgentHTTPToken(ctx context.Context, s *Suite) string {
	p, err := s.portsFor(ctx)
	if err != nil || !p.vault.available() {
		return ""
	}

	tok, err := p.vault.fetch(ctx, "HTTP MCP bearer token", domain.AgentHTTPTokenSecretKey)
	if err != nil {
		return ""
	}

	return tok
}

// SetPendingLaunchArgs records the OS command-line arguments (tapa:// URIs or .tapa file paths)
// the application was started with, for the UI to pick up once it is ready.
func SetPendingLaunchArgs(s *Suite, args []string) {
	s.setPendingLaunchArgs(args)
}

// Shutdown releases active realtime sockets, the mock server, capture proxies and in-flight
// executions when the application exits.
func Shutdown(ctx context.Context, s *Suite) {
	s.shutdown(ctx)
}
