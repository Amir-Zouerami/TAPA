package domain

import (
	"runtime"
	"strconv"
	"strings"
)

// Version is the TAPA release this build was made from. It is kept equal to the version in
// build/config.yml, which names the installers (a test checks they agree).
var Version = "1.0.0"

// ReleasesURL is the public page that lists TAPA releases.
const ReleasesURL = "https://github.com/Amir-Zouerami/TAPA/releases"

// AppInfo describes the running application.
type AppInfo struct {
	Version string `json:"version"`
	OS      string `json:"os"`
	Arch    string `json:"arch"`
}

// CurrentAppInfo reports this build.
func CurrentAppInfo() AppInfo {
	return AppInfo{Version: Version, OS: runtime.GOOS, Arch: runtime.GOARCH}
}

// ReleaseInfo is the newest published release, as reported by the release feed.
type ReleaseInfo struct {
	Tag         string `json:"tag"`
	URL         string `json:"url"`
	Notes       string `json:"notes,omitempty"`
	PublishedAt string `json:"publishedAt,omitempty"`
}

// UpdateStatus is the outcome of an update check.
type UpdateStatus struct {
	Current   string `json:"current"`
	Latest    string `json:"latest,omitempty"`
	Available bool   `json:"available"`
	// Skipped is true when the user turned update checks off and the check was not manual,
	// so nothing was sent anywhere.
	Skipped bool   `json:"skipped,omitempty"`
	URL     string `json:"url,omitempty"`
	Notes   string `json:"notes,omitempty"`
}

// IsNewerVersion reports whether candidate is a later release than current. Both are read as
// dotted numbers with an optional leading "v"; anything after a "-" or "+" is ignored, and a
// version that cannot be read is never newer.
func IsNewerVersion(candidate, current string) bool {
	a, okA := parseVersion(candidate)
	b, okB := parseVersion(current)

	if !okA || !okB {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}

	return false
}

func parseVersion(raw string) ([3]int, bool) {
	var out [3]int

	s := strings.TrimPrefix(strings.TrimSpace(raw), "v")
	if i := strings.IndexAny(s, "-+"); i >= 0 {
		s = s[:i]
	}

	parts := strings.Split(s, ".")
	if len(parts) == 0 || len(parts) > 3 {
		return out, false
	}

	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}

		out[i] = n
	}

	return out, true
}

// RestoreOutcome says what happened when the user asked to restore from a backup file.
type RestoreOutcome struct {
	// Staged is true when a backup was checked and queued; it replaces the data on the next start.
	Staged bool `json:"staged"`
	// File is the backup that was chosen. Empty when the user cancelled.
	File string `json:"file,omitempty"`
}

// SecretsExportOutcome says what an export of the keychain secrets wrote.
type SecretsExportOutcome struct {
	// Path is where the file was saved; empty when the user cancelled.
	Path string `json:"path,omitempty"`
	// Count is how many secrets were written with their values.
	Count int `json:"count"`
	// Missing is how many secrets the keychain no longer had; they are listed in the file with the reason.
	Missing int `json:"missing"`
}
