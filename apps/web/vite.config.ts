import react from "@vitejs/plugin-react"
import tailwindcss from "@tailwindcss/vite"
import { loadEnv } from "vite"
import { defineConfig } from "vitest/config"
import { fileURLToPath } from "node:url"
export default defineConfig(({ mode }) => ({
  // El único archivo público es el service worker de MSW.
  publicDir:
    loadEnv(mode, process.cwd(), "VITE_").VITE_MOCKS === "true" ? "public" : false,
  plugins: [react(), tailwindcss()],
  resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
  test: {
    include: ["src/**/*.test.{ts,tsx}"],
    // lcov para SonarQube (sonar.javascript.lcov.reportPaths=apps/web/coverage/lcov.info)
    coverage: {
      provider: "v8",
      reporter: [
        "text-summary",
        ["lcov", { projectRoot: fileURLToPath(new URL("../../", import.meta.url)) }],
      ],
      reportsDirectory: "coverage",
      include: ["src/**/*.{ts,tsx}"],
      exclude: [
        "src/**/*.test.{ts,tsx}",
        "src/**/*.d.ts",
        "src/mocks/**",
        "src/main.tsx",
      ],
    },
  },
}))
