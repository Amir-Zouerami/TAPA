// Package assetpolicy sets the Content-Security-Policy on every document the app serves to its
// web view, so the UI can only run its own bundled script and talk to its own origin.
package assetpolicy

import "net/http"

// VisualizerPath is the isolated sandbox document for user-authored visualizer templates. It
// carries its own policy (inline script, no network), so it is exempt from the app policy.
const VisualizerPath = "/visualizer.html"

// Policy is the app-wide Content-Security-Policy.
const Policy = "default-src 'self'; " +
	"script-src 'self'; " +
	"style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob:; " +
	"font-src 'self' data:; " +
	"worker-src 'self' blob:; " +
	"connect-src 'self'; " +
	"frame-src 'self'; " +
	"object-src 'none'; " +
	"base-uri 'self'; " +
	"form-action 'none'"

// Middleware adds Policy to every response except the visualizer sandbox document.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != VisualizerPath {
			w.Header().Set("Content-Security-Policy", Policy)
		}

		next.ServeHTTP(w, r)
	})
}
