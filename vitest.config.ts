// Shared by every TypeScript exercise. Vitest only looks for its configuration in the working directory, so the
// commands pass it with -c.
import { defineConfig } from "vitest/config";

export default defineConfig({
  test: {
    // Neither cache pays off for a few small tests per run. The results cache would be written next to the tests,
    // and the module cache would keep entries for every suite run's scratch directory.
    cache: false,
    fsModuleCache: false,
  },
});
