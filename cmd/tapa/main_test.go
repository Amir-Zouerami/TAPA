package main

import (
	"os"
	"testing"

	"github.com/Amir-Zouerami/TAPA/internal/ipc"
)

// TestMain points every test at an empty runtime folder. Without it the CLI would find the TAPA
// window that happens to be open on a developer's machine and run the test's commands in the real
// workspace.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "tapa-cli-test-")
	if err != nil {
		panic(err)
	}

	ipcEndpoint = func() (ipc.Endpoint, error) { return ipc.DefaultEndpoint(dir) }

	code := m.Run()

	_ = os.RemoveAll(dir)
	os.Exit(code)
}
