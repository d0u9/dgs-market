import { defineConfig } from "vite";

export default defineConfig({
  resolve: { dedupe: ["react", "react-dom"] },
  // emptyOutDir would remove the tracked placeholder; public/.gitkeep puts it back.
  build: { emptyOutDir: true },
  server: { proxy: { "/sync": "http://127.0.0.1:8080", "/page.css": "http://127.0.0.1:8080" } },
});
