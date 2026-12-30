package domain

import "strings"

// SecretStorageStatus tells the UI whether secrets are protected by the OS keychain or a weaker fallback.
type SecretStorageStatus struct {
	Degraded bool   `json:"degraded"`
	Message  string `json:"message,omitempty"`
}

// KeychainPlaceholder stands in for a secret value that lives in the OS keychain.
const KeychainPlaceholder = "•••KEYCHAIN•••"

// PostgresDSNSecretKey is the keychain entry holding the PostgreSQL connection string.
const PostgresDSNSecretKey = "settings:postgres-dsn"

// DefaultMaxHistory is the default bounded retention count for request history.
const DefaultMaxHistory = 300

// ThemeMode controls the UI surface theme.
type ThemeMode string

const (
	ThemeLight  ThemeMode = "light"
	ThemeDark   ThemeMode = "dark"
	ThemeSystem ThemeMode = "system"
)

// Keybinding maps an application action identifier to a keyboard shortcut chord.
type Keybinding struct {
	Action   string `json:"action"`
	Label    string `json:"label"`
	Shortcut string `json:"shortcut"`
}

// AccentPreset controls the app-wide accent colour preset.
type AccentPreset string

const (
	AccentBlue    AccentPreset = "blue"
	AccentIndigo  AccentPreset = "indigo"
	AccentFlame   AccentPreset = "flame"
	AccentEmerald AccentPreset = "emerald"
	AccentOcean   AccentPreset = "ocean"
	AccentBerry   AccentPreset = "berry"
)

// ProxyMode controls how outbound HTTP requests choose a proxy.
type ProxyMode string

const (
	ProxySystem ProxyMode = "system"
	ProxyNone   ProxyMode = "none"
	ProxyCustom ProxyMode = "custom"
)

// EffectiveProxyMode resolves the proxy mode, treating settings saved before the mode existed as
// "custom" when they hold a proxy URL, so an existing setup keeps working.
func (s UserSettings) EffectiveProxyMode() ProxyMode {
	if s.ProxyMode == "" {
		if strings.TrimSpace(s.ProxyURL) != "" {
			return ProxyCustom
		}

		return ProxySystem
	}

	return s.ProxyMode
}

// UserSettings stores user-configurable application, editor, storage, and transport defaults.
type UserSettings struct {
	Theme            ThemeMode      `json:"theme"`
	Accent           AccentPreset   `json:"accent,omitempty"`
	EditorThemeLight string         `json:"editorThemeLight"`
	EditorThemeDark  string         `json:"editorThemeDark"`
	UIFontSize       int            `json:"uiFontSize"`
	EditorFontSize   int            `json:"editorFontSize"`
	MaxHistory       int            `json:"maxHistory"`
	DefaultTimeoutMs int            `json:"defaultTimeoutMs"`
	VerifySSLDefault bool           `json:"verifySslDefault"`
	FollowRedirects  bool           `json:"followRedirects"`
	MaxRedirects     int            `json:"maxRedirects"`
	StorageBackend   StorageBackend `json:"storageBackend"`
	PostgresDSN      string         `json:"postgresDsn,omitempty"`
	ProxyMode        ProxyMode      `json:"proxyMode,omitempty"`
	ProxyURL         string         `json:"proxyUrl,omitempty"`
	ProxyBypass      string         `json:"proxyBypass,omitempty"`
	BYOBSyncURL      string         `json:"byobSyncUrl,omitempty"`

	// CheckForUpdates lets TAPA ask GitHub, at start-up and once a day, whether a newer release
	// exists. It only ever reads; nothing about the user or the machine is sent.
	CheckForUpdates bool `json:"checkForUpdates"`

	// BYOBLastRevision is the newest sync bundle revision this device pulled or pushed. The service
	// maintains it; values sent by the UI are ignored.
	BYOBLastRevision int64 `json:"byobLastRevision,omitempty"`

	Agent AgentSettings `json:"agent"`

	Keybindings []Keybinding `json:"keybindings"`
}

// DefaultKeybindings returns TAPA's default keyboard shortcuts.
func DefaultKeybindings() []Keybinding {
	return []Keybinding{
		{Action: "send_request", Label: "Send Request", Shortcut: "Mod+Enter"},
		{Action: "new_tab", Label: "New Request", Shortcut: "Mod+N"},
		{Action: "close_tab", Label: "Close Tab", Shortcut: "Mod+W"},
		{Action: "save_request", Label: "Save Request", Shortcut: "Mod+S"},
		{Action: "command_palette", Label: "Command Palette", Shortcut: "Mod+P"},
		{Action: "toggle_zen", Label: "Toggle Sidebar / Focus Mode", Shortcut: "Mod+B"},
		{Action: "focus_url", Label: "Focus Address Bar", Shortcut: "Mod+L"},
		{Action: "format_body", Label: "Format Request Body", Shortcut: "Mod+Shift+F"},
	}
}

// DefaultSettings returns TAPA's opinionated out-of-the-box preferences.
func DefaultSettings() UserSettings {
	return UserSettings{
		Theme:            ThemeDark,
		Accent:           AccentBlue,
		EditorThemeLight: "github-light",
		EditorThemeDark:  "github-dark",
		UIFontSize:       14,
		EditorFontSize:   13,
		MaxHistory:       DefaultMaxHistory,
		DefaultTimeoutMs: 30000,
		VerifySSLDefault: true,
		FollowRedirects:  true,
		MaxRedirects:     10,
		CheckForUpdates:  true,
		StorageBackend:   StorageSQLite,
		// ProxyMode stays empty on purpose: settings are loaded on top of these defaults, and a
		// stored row from before the mode existed must still read as "custom" when it holds a
		// proxy URL. Empty means system; see EffectiveProxyMode.
		Agent:       DefaultAgentSettings(),
		Keybindings: DefaultKeybindings(),
	}
}
