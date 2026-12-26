package workspaceinit

import (
	"os"
	"testing"

	gokeyring "github.com/zalando/go-keyring"
)

// TestMain swaps the OS keychain for an in-memory one so tests never touch a real keychain
// and behave the same on machines without a secret service.
func TestMain(m *testing.M) {
	gokeyring.MockInit()
	os.Exit(m.Run())
}
