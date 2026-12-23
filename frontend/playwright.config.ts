import { defineConfig } from "@playwright/test";

const testDatabase = process.env.TEST_DATABASE_URL;
if (!testDatabase)
  throw new Error("TEST_DATABASE_URL is not set; run make e2e");
const database = new URL(testDatabase);
database.pathname = "/nba2k_e2e"; // recreated by backend/cmd/e2edb

// Not the development ports, so both can run at once.
const api = "127.0.0.1:8081";
const web = "http://127.0.0.1:5174";

export default defineConfig({
  testDir: "e2e",
  workers: 1, // the tests share one database, and 01-smoke runs first to see it empty
  forbidOnly: Boolean(process.env.CI),
  reporter: process.env.CI ? [["list"], ["html", { open: "never" }]] : "list",
  use: { baseURL: web, trace: "retain-on-failure" },
  webServer: [
    {
      command: "go run ./cmd/e2edb && go run ./cmd/server",
      cwd: "../backend",
      env: {
        DATABASE_URL: database.href,
        HTTP_ADDR: api,
        VISION_PROVIDER: "fake",
        DISCORD_WEBHOOK_URL: "", // never the real channel
        UPLOAD_DIR: "../frontend/test-results/uploads",
      },
      url: `http://${api}/api/v1/health`,
      timeout: 120_000,
      reuseExistingServer: false,
    },
    {
      // Vite allows one server per project unless told otherwise; a separate cache keeps the two apart.
      command:
        "npx vite --host 127.0.0.1 --port 5174 --strictPort --bypass-lock",
      env: {
        API_URL: `http://${api}`,
        VITE_CACHE_DIR: "node_modules/.vite-e2e",
      },
      url: web,
      reuseExistingServer: false,
    },
  ],
});
