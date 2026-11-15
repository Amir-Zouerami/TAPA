//go:build windows

package httpx

import (
	"golang.org/x/sys/windows/registry"
)

func init() {
	osProxyConfig = func() *osProxy {
		key, err := registry.OpenKey(registry.CURRENT_USER,
			`Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
		if err != nil {
			return nil
		}
		defer key.Close()

		enabled, _, err := key.GetIntegerValue("ProxyEnable")
		if err != nil {
			return nil
		}

		server, _, _ := key.GetStringValue("ProxyServer")
		override, _, _ := key.GetStringValue("ProxyOverride")

		return parseWindowsProxy(enabled == 1, server, override)
	}
}
