import { defineConfig, devices } from "@playwright/test"

const webIntegracion = process.env.INTEGRACION_WEB_URL

export default defineConfig({
  testDir: "./e2e",
  testIgnore: webIntegracion ? [] : ["**/sesion-real.spec.ts"],
  use: { baseURL: webIntegracion ?? "http://localhost:5173" },
  webServer: webIntegracion
    ? undefined
    : {
        command: "pnpm dev",
        url: "http://localhost:5173",
        reuseExistingServer: !process.env.CI,
      },
  projects: [
    { name: "chromium", use: { ...devices["Desktop Chrome"] } },
    { name: "mobile", use: { ...devices["Pixel 7"] } },
  ],
})
