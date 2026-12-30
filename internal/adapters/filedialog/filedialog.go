// Package filedialog implements ports.FileSaver with the desktop shell's native "Save as" dialog.
package filedialog

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Saver shows the native save dialog of a running Wails application.
type Saver struct {
	app    *application.App
	prompt func(suggestedName string) (string, error)
	pick   func(title string, extensions []string) (string, error)
}

// New returns a Saver bound to app.
func New(app *application.App) *Saver {
	return &Saver{
		app: app,
		prompt: func(suggestedName string) (string, error) {
			return app.Dialog.SaveFile().
				SetMessage("Save response").
				SetFilename(suggestedName).
				CanCreateDirectories(true).
				PromptForSingleSelection()
		},
		pick: func(title string, extensions []string) (string, error) {
			dlg := app.Dialog.OpenFile().SetTitle(title).CanChooseFiles(true).CanChooseDirectories(false)
			if len(extensions) > 0 {
				patterns := make([]string, len(extensions))
				for i, ext := range extensions {
					patterns[i] = "*." + strings.TrimPrefix(ext, ".")
				}

				dlg = dlg.AddFilter(strings.Join(extensions, ", "), strings.Join(patterns, ";"))
			}

			return dlg.PromptForSingleSelection()
		},
	}
}

// PickFile asks the user to choose an existing file. An empty path with a nil error means the
// user cancelled.
func (s *Saver) PickFile(ctx context.Context, title string, extensions []string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	path, err := s.pick(title, extensions)
	if err != nil {
		if errors.Is(err, context.Canceled) || isCancel(err) {
			return "", nil
		}

		return "", fmt.Errorf("show open dialog: %w", err)
	}

	return path, nil
}

// SaveFile asks the user for a destination and writes data there. The file is private to the user
// (0600) because a response can carry credentials. An empty path with a nil error means the user
// cancelled.
func (s *Saver) SaveFile(ctx context.Context, suggestedName string, data []byte) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	path, err := s.prompt(SafeFilename(suggestedName))
	if err != nil {
		if errors.Is(err, context.Canceled) || isCancel(err) {
			return "", nil
		}

		return "", fmt.Errorf("show save dialog: %w", err)
	}

	if path == "" {
		return "", nil
	}

	if err := writePrivateFile(path, data); err != nil {
		return "", err
	}

	return path, nil
}

// isCancel reports whether the dialog error just means "the user closed it".
func isCancel(err error) bool {
	msg := strings.ToLower(err.Error())

	return strings.Contains(msg, "cancel")
}

// writePrivateFile writes data to path, replacing a regular file but never following a symlink
// out of the directory the user picked.
func writePrivateFile(path string, data []byte) error {
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("%q exists and is not a regular file", path)
	}

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("save file: %w", err)
	}

	return nil
}

// SafeFilename reduces a suggestion to a plain, printable file name: no directories, no control
// characters, no characters that are illegal on common file systems, and never empty.
func SafeFilename(name string) string {
	name = filepath.Base(strings.ReplaceAll(strings.TrimSpace(name), "\\", "/"))

	var b strings.Builder

	for _, r := range name {
		switch {
		case unicode.IsControl(r), strings.ContainsRune(`<>:"/\|?*`, r):
			b.WriteRune('_')
		default:
			b.WriteRune(r)
		}
	}

	out := strings.Trim(b.String(), ". ")
	if out == "" {
		return "response"
	}

	const maxLen = 120

	if len(out) > maxLen {
		cut := maxLen
		for cut > 0 && !utf8.RuneStart(out[cut]) {
			cut--
		}

		out = out[:cut]
	}

	return out
}
