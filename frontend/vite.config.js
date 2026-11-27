import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// base "./" membuat hasil build bisa dibuka dari sub-folder mana pun,
// termasuk GitHub Pages (https://muhamadivan1.github.io/izin-kerja/).
export default defineConfig({
  plugins: [react()],
  base: "./",
  server: {
    port: 5173,
    // Saat "npm run dev", request /api diteruskan ke backend Go lokal,
    // jadi tidak perlu mengatur CORS selama pengembangan.
    proxy: { "/api": "http://localhost:8080", "/healthz": "http://localhost:8080" },
  },
  test: { environment: "node" },
});
