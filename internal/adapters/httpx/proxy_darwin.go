//go:build darwin

package httpx

import (
	"context"
	"os/exec"
	"time"
)

func init() {
	osProxyConfig = func() *osProxy {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		out, err := exec.CommandContext(ctx, "/usr/sbin/scutil", "--proxy").Output()
		if err != nil {
			return nil
		}

		cfg := parseScutilProxy(string(out))
		if cfg == nil {
			return nil
		}

		return &osProxy{config: cfg}
	}
}
