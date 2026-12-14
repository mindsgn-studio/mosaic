import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [react()],
  test: {
    // Unit tests are pure logic and server-rendered markup: no DOM needed.
    // Browser behaviour is covered by the end-to-end tests in e2e/.
    environment: "node",
    include: ["src/**/*.test.{ts,tsx}"],
  },
});
