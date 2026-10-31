package domain

import (
	"fmt"
	"net/url"
	"strings"
)

// Deep link and launch action kinds. They are untyped constants on purpose: the fields stay plain
// strings in the generated frontend bindings.
const (
	DeepLinkRequest    = "request"
	DeepLinkCollection = "collection"
	DeepLinkEnv        = "env"
	DeepLinkSchematica = "schematica"
	DeepLinkSend       = "send"

	LaunchNone     = "none"
	LaunchDeepLink = "deeplink"
	LaunchArchive  = "archive"
)

// DeepLinkAction represents a parsed tapa:// URI intent for opening workspaces or requests.
type DeepLinkAction struct {
	Kind      string `json:"kind"` // "request", "collection", "env", "schematica", "send"
	TargetID  string `json:"targetId,omitempty"`
	Secondary string `json:"secondary,omitempty"`
	Method    string `json:"method,omitempty"`
	URL       string `json:"url,omitempty"`
}

// LaunchAction describes a startup OS deep-link or .tapa archive argument to apply once the UI boots.
type LaunchAction struct {
	Kind     string          `json:"kind"` // "none", "deeplink", "archive"
	DeepLink *DeepLinkAction `json:"deepLink,omitempty"`
	FilePath string          `json:"filePath,omitempty"`
}

// ParseDeepLink parses a tapa:// URI such as:
//   - tapa://request/req-123
//   - tapa://collection/col-abc
//   - tapa://schematica/inst-1/proj-2
//   - tapa://send?method=POST&url=https://api.example.com
func ParseDeepLink(rawURI string) (DeepLinkAction, error) {
	u, err := url.Parse(strings.TrimSpace(rawURI))
	if err != nil {
		return DeepLinkAction{}, fmt.Errorf("invalid URI: %w", err)
	}

	if !strings.EqualFold(u.Scheme, "tapa") {
		return DeepLinkAction{}, fmt.Errorf("unsupported URI scheme %q", u.Scheme)
	}

	kind := strings.ToLower(strings.TrimSpace(u.Host))
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")

	switch kind {
	case DeepLinkRequest, DeepLinkCollection, DeepLinkEnv:
		if len(parts) == 0 || parts[0] == "" {
			return DeepLinkAction{}, fmt.Errorf("missing target ID for %s link", kind)
		}

		return DeepLinkAction{Kind: kind, TargetID: parts[0]}, nil
	case DeepLinkSchematica:
		if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
			return DeepLinkAction{}, fmt.Errorf("schematica deep link requires <instanceId>/<projectId>")
		}

		return DeepLinkAction{Kind: kind, TargetID: parts[0], Secondary: parts[1]}, nil
	case DeepLinkSend:
		q := u.Query()

		method := strings.ToUpper(q.Get("method"))
		if method == "" {
			method = "GET"
		}

		// A link opened from a browser may pre-fill a request, so it must not be able to point at
		// file:, javascript: or other non-HTTP targets.
		target := strings.TrimSpace(q.Get("url"))
		if target != "" {
			parsed, parseErr := url.Parse(target)
			if parseErr != nil || (!strings.EqualFold(parsed.Scheme, "http") && !strings.EqualFold(parsed.Scheme, "https")) {
				return DeepLinkAction{}, fmt.Errorf("send link url must be http or https")
			}
		}

		return DeepLinkAction{Kind: DeepLinkSend, Method: method, URL: target}, nil
	default:
		return DeepLinkAction{}, fmt.Errorf("unknown deep link target %q", kind)
	}
}
