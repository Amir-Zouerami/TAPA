import { defineConfig } from '@playwright/test';

const chromePath = process.env.TAPA_E2E_CHROME?.trim();

export default defineConfig({
  testDir: './e2e',
  timeout: 45_000,
  retries: 0,
  use: {
    baseURL: 'http://127.0.0.1:18899',
    headless: true,
    launchOptions: chromePath
      ? { executablePath: chromePath, args: ['--no-sandbox'] }
      : { args: ['--no-sandbox'] },
  },
  webServer: {
    command: 'cd .. && go run ./cmd/tapa-e2e',
    url: 'http://127.0.0.1:18899/__e2e/info',
    reuseExistingServer: !process.env.CI,
    timeout: 180_000,
  },
});
