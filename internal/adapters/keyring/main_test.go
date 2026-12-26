package keyring

import (
	"os"
	"testing"

	gokeyring "github.com/zalando/go-keyring"
)

// TestMain starts every test on an in-memory keychain so none can block on a real one (macOS and
// Windows runners prompt or hang). Tests that need a failing keychain call MockInitWithError.
func TestMain(m *testing.M) {
	gokeyring.MockInit()
	os.Exit(m.Run())
}
