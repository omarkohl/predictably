import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

import { defineConfig } from "@playwright/test";

const port = process.env.E2E_PORT ?? "18080";
// Workers load this file again; they inherit the main process's directory.
const dataDir = (process.env.E2E_DATA_DIR ??= mkdtempSync(join(tmpdir(), "predictably-e2e-")));
const executablePath = process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE;
const ci = process.env.CI !== undefined;

export default defineConfig({
  testDir: "e2e",
  globalTeardown: "./e2e/teardown.ts",
  forbidOnly: ci,
  reporter: ci ? "github" : "list",
  use: {
    baseURL: `http://127.0.0.1:${port}`,
    trace: ci ? "retain-on-failure" : "off",
  },
  projects: [
    {
      name: "phone",
      use: {
        browserName: "chromium",
        viewport: { width: 390, height: 844 },
        deviceScaleFactor: 3,
        isMobile: true,
        hasTouch: true,
        launchOptions: executablePath === undefined ? {} : { executablePath },
      },
    },
  ],
  webServer: {
    command: process.env.E2E_SERVER_COMMAND ?? "../bin/predictably",
    url: `http://127.0.0.1:${port}/api/health`,
    reuseExistingServer: false,
    gracefulShutdown: { signal: "SIGTERM", timeout: 10_000 },
    env: {
      ADMIN_PASSWORD: "e2e",
      PORT: port,
      DATA_DIR: dataDir,
    },
  },
});
