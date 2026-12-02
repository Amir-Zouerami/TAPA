package commands

import (
	"context"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

type safeSettingsOutput struct {
	Theme            domain.ThemeMode      `json:"theme"`
	Accent           domain.AccentPreset   `json:"accent,omitempty"`
	UIFontSize       int                   `json:"uiFontSize"`
	EditorFontSize   int                   `json:"editorFontSize"`
	MaxHistory       int                   `json:"maxHistory"`
	DefaultTimeoutMs int                   `json:"defaultTimeoutMs"`
	VerifySSLDefault bool                  `json:"verifySslDefault"`
	FollowRedirects  bool                  `json:"followRedirects"`
	MaxRedirects     int                   `json:"maxRedirects"`
	ProxyMode        domain.ProxyMode      `json:"proxyMode"`
	ProxyBypass      string                `json:"proxyBypass,omitempty"`
	Agent            *domain.AgentSettings `json:"agent,omitempty"`
}

type safeSettingsUpdateInput struct {
	workspaceArg
	Theme            *domain.ThemeMode    `json:"theme,omitempty" jsonschema:"dark, light, or system"`
	Accent           *domain.AccentPreset `json:"accent,omitempty" jsonschema:"blue, indigo, flame, emerald, ocean, or berry"`
	UIFontSize       *int                 `json:"uiFontSize,omitempty" jsonschema:"UI font size in pixels"`
	EditorFontSize   *int                 `json:"editorFontSize,omitempty" jsonschema:"Editor font size in pixels"`
	MaxHistory       *int                 `json:"maxHistory,omitempty" jsonschema:"Max history entries"`
	DefaultTimeoutMs *int                 `json:"defaultTimeoutMs,omitempty" jsonschema:"Default timeout in milliseconds"`
	VerifySSLDefault *bool                `json:"verifySslDefault,omitempty" jsonschema:"Verify TLS certificates by default"`
	FollowRedirects  *bool                `json:"followRedirects,omitempty" jsonschema:"Follow redirects by default"`
	MaxRedirects     *int                 `json:"maxRedirects,omitempty" jsonschema:"Max redirect hops"`
	ProxyMode        *domain.ProxyMode    `json:"proxyMode,omitempty" jsonschema:"system, none, or custom"`
	ProxyBypass      *string              `json:"proxyBypass,omitempty" jsonschema:"Comma-separated proxy bypass list"`
}

func settingsCommands() []Command {
	return []Command{
		Define("settings_get",
			"Read safe application settings (theme, fonts, transport defaults, proxy mode). Secrets and DSNs are omitted.",
			`{}`, domain.AgentScopeRead,
			func(ctx context.Context, r *Registry, _ CallContext, _ workspaceArg) (safeSettingsOutput, error) {
				s, err := r.svc.GetSettings(ctx)
				if err != nil {
					return safeSettingsOutput{}, err
				}
				agent := s.Agent
				agent.HTTPToken = ""

				return safeSettingsOutput{
					Theme:            s.Theme,
					Accent:           s.Accent,
					UIFontSize:       s.UIFontSize,
					EditorFontSize:   s.EditorFontSize,
					MaxHistory:       s.MaxHistory,
					DefaultTimeoutMs: s.DefaultTimeoutMs,
					VerifySSLDefault: s.VerifySSLDefault,
					FollowRedirects:  s.FollowRedirects,
					MaxRedirects:     s.MaxRedirects,
					ProxyMode:        s.EffectiveProxyMode(),
					ProxyBypass:      s.ProxyBypass,
					Agent:            &agent,
				}, nil
			},
		),
		Define("settings_update",
			"Update safe appearance or transport defaults. Agent policy, storage backend, DSN, and proxy credentials cannot be changed by agents.",
			`{"theme":"dark","defaultTimeoutMs":15000}`, domain.AgentScopeEdit,
			func(ctx context.Context, r *Registry, _ CallContext, in safeSettingsUpdateInput) (safeSettingsOutput, error) {
				current, err := r.svc.GetSettings(ctx)
				if err != nil {
					return safeSettingsOutput{}, err
				}

				if in.Theme != nil {
					current.Theme = *in.Theme
				}
				if in.Accent != nil {
					current.Accent = *in.Accent
				}
				if in.UIFontSize != nil {
					current.UIFontSize = *in.UIFontSize
				}
				if in.EditorFontSize != nil {
					current.EditorFontSize = *in.EditorFontSize
				}
				if in.MaxHistory != nil {
					current.MaxHistory = *in.MaxHistory
				}
				if in.DefaultTimeoutMs != nil {
					current.DefaultTimeoutMs = *in.DefaultTimeoutMs
				}
				if in.VerifySSLDefault != nil {
					current.VerifySSLDefault = *in.VerifySSLDefault
				}
				if in.FollowRedirects != nil {
					current.FollowRedirects = *in.FollowRedirects
				}
				if in.MaxRedirects != nil {
					current.MaxRedirects = *in.MaxRedirects
				}
				if in.ProxyMode != nil {
					current.ProxyMode = *in.ProxyMode
				}
				if in.ProxyBypass != nil {
					current.ProxyBypass = *in.ProxyBypass
				}

				saved, err := r.svc.SaveSettings(ctx, current)
				if err != nil {
					return safeSettingsOutput{}, err
				}

				return safeSettingsOutput{
					Theme:            saved.Theme,
					Accent:           saved.Accent,
					UIFontSize:       saved.UIFontSize,
					EditorFontSize:   saved.EditorFontSize,
					MaxHistory:       saved.MaxHistory,
					DefaultTimeoutMs: saved.DefaultTimeoutMs,
					VerifySSLDefault: saved.VerifySSLDefault,
					FollowRedirects:  saved.FollowRedirects,
					MaxRedirects:     saved.MaxRedirects,
					ProxyMode:        saved.EffectiveProxyMode(),
					ProxyBypass:      saved.ProxyBypass,
				}, nil
			},
		),
	}
}
