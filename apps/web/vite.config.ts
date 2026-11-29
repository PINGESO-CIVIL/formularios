import react from "@vitejs/plugin-react"
import tailwindcss from "@tailwindcss/vite"
import { defineConfig } from "vitest/config"
import { fileURLToPath } from "node:url"
export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
  test: {
    include: ["src/**/*.test.tsx"],
    coverage: {
      provider: "v8",
      include: ["src/**/*.{ts,tsx}"],
      reportsDirectory: "coverage",
      reporter: [
        "text",
        ["lcovonly", { projectRoot: fileURLToPath(new URL("../../", import.meta.url)) }],
      ],
    },
  },
})
