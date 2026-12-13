import { defineConfig } from "vitest/config";

// Unit tests only. The e2e scenario needs a live Aztec network: `npm run test:e2e`.
export default defineConfig({
  test: { include: ["tests/**/*.test.ts"], exclude: ["tests/e2e/**", "node_modules/**"] },
});
