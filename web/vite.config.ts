import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// The Go API runs on :8080 and the dev server on :5173. Proxying /api keeps
// both on one origin in development, so there is no CORS to configure and
// cookies (the refresh token) are sent as same-site.
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      "/api": { target: "http://localhost:8080", changeOrigin: true },
      "/ws": { target: "ws://localhost:8080", ws: true },
    },
  },
});
