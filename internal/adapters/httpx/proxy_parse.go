package httpx

import (
	"strings"

	"golang.org/x/net/http/httpproxy"
)

// parseWindowsProxy turns the Internet Settings registry values into a proxy config. server is
// "host:port" or "http=host:port;https=host:port;..."; override is a ";"-separated bypass list
// where "<local>" means plain hostnames without a dot.
func parseWindowsProxy(enabled bool, server, override string) *osProxy {
	server = strings.TrimSpace(server)
	if !enabled || server == "" {
		return nil
	}

	cfg := &httpproxy.Config{}

	if !strings.Contains(server, "=") {
		cfg.HTTPProxy, cfg.HTTPSProxy = server, server
	} else {
		for _, part := range strings.Split(server, ";") {
			scheme, addr, ok := strings.Cut(strings.TrimSpace(part), "=")
			if !ok {
				continue
			}

			switch strings.ToLower(scheme) {
			case "http":
				cfg.HTTPProxy = addr
			case "https":
				cfg.HTTPSProxy = addr
			}
		}

		if cfg.HTTPSProxy == "" {
			cfg.HTTPSProxy = cfg.HTTPProxy
		}
	}

	var bypass []string

	plain := false

	for _, entry := range strings.Split(override, ";") {
		entry = strings.TrimSpace(entry)

		switch entry {
		case "":
		case "<local>":
			// Plain host names skip the proxy; localhost always does, as for every proxy setting.
			plain = true
		default:
			bypass = append(bypass, entry)
		}
	}

	cfg.NoProxy = strings.Join(bypass, ",")

	return &osProxy{config: cfg, bypassPlainHosts: plain}
}

// parseScutilProxy reads the output of `scutil --proxy` (macOS).
func parseScutilProxy(out string) *httpproxy.Config {
	values := map[string]string{}
	var exceptions []string
	inExceptions := false

	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)

		switch {
		case strings.HasPrefix(line, "ExceptionsList"):
			inExceptions = true
		case inExceptions && line == "}":
			inExceptions = false
		case inExceptions:
			if _, v, ok := strings.Cut(line, ":"); ok {
				exceptions = append(exceptions, strings.TrimSpace(v))
			}
		default:
			if k, v, ok := strings.Cut(line, " : "); ok {
				values[strings.TrimSpace(k)] = strings.TrimSpace(v)
			}
		}
	}

	build := func(prefix string) string {
		if values[prefix+"Enable"] != "1" || values[prefix+"Proxy"] == "" {
			return ""
		}

		addr := values[prefix+"Proxy"]
		if port := values[prefix+"Port"]; port != "" {
			addr += ":" + port
		}

		return addr
	}

	cfg := &httpproxy.Config{
		HTTPProxy:  build("HTTP"),
		HTTPSProxy: build("HTTPS"),
		NoProxy:    strings.Join(exceptions, ","),
	}
	if cfg.HTTPProxy == "" && cfg.HTTPSProxy == "" {
		return nil
	}

	return cfg
}
