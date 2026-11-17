package services

import (
	"fmt"
	"net/url"
	"strings"
)

// validateHTTPURL requires an absolute http(s) URL with a host; label names the field in the error.
func validateHTTPURL(raw, label string) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return fmt.Errorf("%s must be a valid http:// or https:// URL", label)
	}

	return nil
}
