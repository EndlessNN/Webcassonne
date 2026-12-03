// E2E у браузері (ADR-0009): лише Chromium, один воркер, свіжий сервер з демо-кімнатою на окремому порту.
import { defineConfig, devices } from '@playwright/test'

const PORT = 8091

export default defineConfig({
  testDir: 'e2e',
  workers: 1, // на сервері одна демо-кімната
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  reporter: process.env.CI ? [['list'], ['html', { open: 'never' }]] : 'list',
  timeout: 60_000,
  expect: { timeout: 10_000 },
  use: {
    baseURL: `http://localhost:${PORT}`,
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  projects: [
    {
      name: 'chromium',
      use: {
        ...devices['Desktop Chrome'],
        // NixOS: Chromium з nixpkgs (ADR-0009); на інших системах — браузер, встановлений Playwright.
        launchOptions: process.env.E2E_CHROMIUM_PATH ? { executablePath: process.env.E2E_CHROMIUM_PATH } : {},
      },
    },
  ],
  webServer: {
    // Свіжа збірка UI і сервер; змінні нижче мають пріоритет над .env розробника.
    command: 'npm run build && go -C ../server run ./cmd/server',
    url: `http://localhost:${PORT}/api/health`,
    reuseExistingServer: false,
    timeout: 180_000,
    env: { PORT: String(PORT), WEB_DIR: '../web/dist', DEMO_ROOM: '1', DEMO_DECK_SIZE: '6' },
  },
})
