package services

import (
	"reflect"
	"testing"
)

// The desktop shell binds every exported method of each focused service to the web view.
// Host-only controls must therefore never become methods; they live in host.go as plain functions.
func TestHostOnlyControlsAreNotExposedAsMethods(t *testing.T) {
	services := []any{
		&Suite{},
		&WorkspaceDataService{},
		&ExecutionService{},
		&ImportExportService{},
		&SyncService{},
		&StreamService{},
		&WorkspaceService{},
		&HostService{},
	}

	forbidden := []string{
		"Shutdown", "AttachURLOpener", "AttachFilePicker", "AttachFolderOpener", "SetPendingLaunchArgs", "SetFileSaver", "AttachFileSaver",
		"AttachWorkspaceHost", "AttachEventBus", "AttachSessionLister",
		"ResolveAgentHTTPToken", "setFileSaver", "setPendingLaunchArgs", "shutdown",
	}

	for _, svc := range services {
		typ := reflect.TypeOf(svc)
		for _, name := range forbidden {
			if m, ok := typ.MethodByName(name); ok && m.IsExported() {
				t.Errorf("%s.%s is exported and would be callable from the web view", typ, name)
			}
		}
	}
}
