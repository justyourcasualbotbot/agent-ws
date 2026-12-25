import path from "node:path";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

const daemonTarget =
  process.env["AGENT_WS_DAEMON_URL"] ?? "http://host.docker.internal:20000";
const devHost = process.env["VITE_HOST"] ?? "0.0.0.0";
const devPort = Number(process.env["PORT"] ?? "20001");

export default defineConfig({
  base: "./",
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: {
      "@": path.resolve(import.meta.dirname, "src"),
    },
  },
  server: {
    host: devHost,
    port: devPort,
    strictPort: true,
    proxy: {
      "/p": {
        target: daemonTarget,
        changeOrigin: true,
        ws: true,
      },
      "/health": {
        target: daemonTarget,
        changeOrigin: true,
      },
    },
  },
  build: {
    sourcemap: false,
    rollupOptions: {
      output: {
        entryFileNames: "assets/[name]-[hash].js",
        chunkFileNames: "assets/[name]-[hash].js",
        assetFileNames: "assets/[name]-[hash][extname]",
      },
    },
  },
});
