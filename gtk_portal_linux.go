//go:build linux

package main

import "os"

func init() {
	// Without GTK_USE_PORTAL=1, GTK draws its own old-looking file dialog
	// instead of the desktop's native one.
	_ = preferDesktopFilePicker(os.Getenv, os.Setenv)
}

func preferDesktopFilePicker(
	getenv func(string) string,
	setenv func(string, string) error,
) error {
	if getenv("GTK_USE_PORTAL") != "" {
		return nil
	}
	return setenv("GTK_USE_PORTAL", "1")
}
