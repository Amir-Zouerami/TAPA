import { URL, fileURLToPath } from "node:url";

import babel from "@rolldown/plugin-babel";
import tailwindcss from "@tailwindcss/vite";
import { type Plugin, defineConfig } from "vite";
import wails from "@wailsio/runtime/plugins/vite";
import react, { reactCompilerPreset } from "@vitejs/plugin-react";

/**
 * Content-Security-Policy for the packaged app. Everything TAPA runs is bundled (Monaco's
 * workers come in through `?worker`, syntax highlighting uses the JS regex engine), so nothing is
 * allowed to load from, or talk to, anywhere else. Calls to the Go backend go through the Wails
 * runtime on the app's own origin. Inline styles stay allowed because Monaco injects them.
 *
 * Applied to production builds only: the dev server needs inline scripts and a websocket for HMR.
 */
const CONTENT_SECURITY_POLICY = [
  "default-src 'self'",
  "script-src 'self'",
  "worker-src 'self' blob:",
  "style-src 'self' 'unsafe-inline'",
  "img-src 'self' data: blob:",
  "font-src 'self' data:",
  "connect-src 'self'",
  "object-src 'none'",
  "base-uri 'none'",
  "form-action 'none'",
].join("; ");

function contentSecurityPolicy(): Plugin {
  return {
    name: "tapa-content-security-policy",
    apply: "build",
    transformIndexHtml() {
      return [
        {
          tag: "meta",
          attrs: {
            "http-equiv": "Content-Security-Policy",
            content: CONTENT_SECURITY_POLICY,
          },
          injectTo: "head-prepend",
        },
      ];
    },
  };
}

export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },
  resolve: {
    alias: {
      "@": fileURLToPath(new URL("./src", import.meta.url)),
    },
  },
  plugins: [
    tailwindcss(),
    react(),
    babel({
      presets: [reactCompilerPreset()],
    }),
    wails("./bindings"),
    contentSecurityPolicy(),
  ],
});
