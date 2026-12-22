import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// Hardened Vite configuration (Dec 2026 baseline):
// - Bind strictly to 127.0.0.1 (never '--host' or '0.0.0.0', mitigates CVE-2026-140097)
// - Disable sourcemaps in production artifacts
export default defineConfig({
  plugins: [react()],
  server: {
    host: '127.0.0.1',
    port: 5173,
    strictPort: true,
    proxy: {
      '/api': { target: 'http://127.0.0.1:8081', changeOrigin: false },
      '/auth': { target: 'http://127.0.0.1:8081', changeOrigin: false },
      '/healthz': { target: 'http://127.0.0.1:8081', changeOrigin: false },
      '/readyz': { target: 'http://127.0.0.1:8081', changeOrigin: false },
    },
  },
  preview: {
    host: '127.0.0.1',
    port: 4173,
    strictPort: true,
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    sourcemap: false,
    target: 'es2023',
  },
});
