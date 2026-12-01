/// <reference types="vitest/config" />
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// Wails v2 sirve dist/ embebido; en desarrollo (`wails dev`) usa este servidor.
export default defineConfig({
  plugins: [react(), tailwindcss()],
  base: "./",
  // La app se carga desde el disco (embebida en Wails): un único paquete de ~500 kB no penaliza.
  build: { outDir: "dist", emptyOutDir: true, chunkSizeWarningLimit: 700 },
  server: { port: 5173, strictPort: true },
  test: {
    environment: "jsdom",
    globals: true,
    setupFiles: ["./src/test/setup.ts"],
    css: false,
    restoreMocks: true,
    maxWorkers: 2, // cada uno pasa de 300 MB: con 12 núcleos, una batería se comía la memoria del equipo
    testTimeout: 20_000, // los recorridos largos pasan de 5 s con el equipo cargado
    exclude: ["**/node_modules/**", "scripts/**"],
  },
});
