// Package appdir resolves the per-user directory where TAPA keeps its database, backups and
// fallback secrets, so every component agrees on one location and one set of permissions.
package appdir

import (
	"os"
	"path/filepath"
	"runtime"
)

const (
	appDirName = "TAPA"
	devSubdir  = "dev"

	// DirMode is the permission used for every directory TAPA creates under the app directory.
	DirMode os.FileMode = 0o700

	// FileMode is the permission used for the database, backups and secret files.
	FileMode os.FileMode = 0o600
)

// IsDev reports whether this process runs as a development build (TAPA_ENV=development).
func IsDev() bool {
	return os.Getenv("TAPA_ENV") == "development"
}

// BaseDir returns the platform data root without creating it. On Windows this is %LocalAppData%
// so the WAL database and secret files never travel with a roaming profile; elsewhere it is the
// user config directory.
func BaseDir() (string, error) {
	if runtime.GOOS == "windows" {
		if local := os.Getenv("LocalAppData"); local != "" {
			return filepath.Join(local, appDirName), nil
		}
	}

	cfg, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(cfg, appDirName), nil
}

// Dir returns the app directory for the current build flavour, creating it with 0700.
// Development builds live in a "dev" subdirectory so they never touch production data.
func Dir() (string, error) {
	base, err := BaseDir()
	if err != nil {
		return "", err
	}

	return Ensure(base)
}

// Ensure returns the flavour-specific directory beneath base, creating it with 0700 and
// tightening the mode of a pre-existing directory.
func Ensure(base string) (string, error) {
	dir := base
	if IsDev() {
		dir = filepath.Join(base, devSubdir)
	}

	if err := os.MkdirAll(dir, DirMode); err != nil {
		return "", err
	}

	// MkdirAll leaves an existing directory untouched, so older 0750 directories are fixed here.
	if err := os.Chmod(dir, DirMode); err != nil && runtime.GOOS != "windows" {
		return "", err
	}

	return dir, nil
}
