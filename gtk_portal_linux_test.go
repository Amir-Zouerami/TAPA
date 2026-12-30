//go:build linux

package main

import "testing"

func TestPreferDesktopFilePicker(t *testing.T) {
	t.Run("sets GTK_USE_PORTAL when unset", func(t *testing.T) {
		var gotKey, gotVal string
		err := preferDesktopFilePicker(
			func(string) string { return "" },
			func(k, v string) error {
				gotKey, gotVal = k, v
				return nil
			},
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if gotKey != "GTK_USE_PORTAL" || gotVal != "1" {
			t.Fatalf("expected GTK_USE_PORTAL=1, got %q=%q", gotKey, gotVal)
		}
	})

	t.Run("respects existing GTK_USE_PORTAL value", func(t *testing.T) {
		called := false
		err := preferDesktopFilePicker(
			func(key string) string {
				if key == "GTK_USE_PORTAL" {
					return "0"
				}
				return ""
			},
			func(string, string) error {
				called = true
				return nil
			},
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if called {
			t.Fatal("expected setenv not to be called when GTK_USE_PORTAL is already set")
		}
	})
}
