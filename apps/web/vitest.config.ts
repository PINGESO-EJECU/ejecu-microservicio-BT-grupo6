import { defineConfig } from "vitest/config"

export default defineConfig({
  test: {
    environment: "jsdom",
    coverage: {
      provider: "v8",
      reporter: ["text", "lcov"],
      reportsDirectory: "coverage",
      exclude: [
        "src/mocks/**",
        "src/pruebas/**",
        "public/**",
        "src/main.tsx",
        "src/paquete.ts",
      ],
    },
  },
})
