import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

const apiPort = process.env.PORT ?? "8080";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  build: {
    outDir: "../internal/webui/dist/app",
    emptyOutDir: true,
  },
  server: {
    port: Number(process.env.VITE_PORT ?? "5173"),
    strictPort: true,
    proxy: { "/api": `http://127.0.0.1:${apiPort}` },
  },
  test: {
    include: ["src/**/*.test.{ts,tsx}"],
    environment: "node",
    passWithNoTests: true,
    coverage: {
      provider: "v8",
      include: ["src/domain/**"],
      exclude: ["src/**/*.test.{ts,tsx}"],
      reportsDirectory: "../bin/coverage-web",
      reporter: ["text-summary"],
      thresholds: { lines: 80 },
    },
  },
});
