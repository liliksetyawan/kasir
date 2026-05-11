import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import { VitePWA } from 'vite-plugin-pwa';
import path from 'path';

// Vite config. The PWA plugin generates the service worker (Workbox-flavored)
// and the web manifest so the cashier UI installs to the home screen on
// tablets. The /api and /ws proxies let the dev server talk to the Go
// backend on :8095 without hard-coding the absolute URL across the SPA.
export default defineConfig({
  plugins: [
    react(),
    VitePWA({
      registerType: 'autoUpdate',
      includeAssets: ['favicon.svg'],
      manifest: {
        name: 'Kasir',
        short_name: 'Kasir',
        description: 'Point-of-sale terminal',
        theme_color: '#0f172a',
        background_color: '#0f172a',
        display: 'standalone',
        start_url: '/',
        icons: [
          { src: '/icon-192.png', sizes: '192x192', type: 'image/png' },
          { src: '/icon-512.png', sizes: '512x512', type: 'image/png' },
        ],
      },
      workbox: {
        navigateFallback: '/index.html',
        // The catalog is safe to cache (rarely changes); sales POSTs must
        // hit network — handled by app-level Dexie outbox, not Workbox.
        runtimeCaching: [
          {
            urlPattern: /\/api\/products$/,
            handler: 'StaleWhileRevalidate',
            options: { cacheName: 'kasir-products' },
          },
        ],
      },
    }),
  ],
  resolve: {
    alias: { '@': path.resolve(__dirname, './src') },
  },
  server: {
    port: 5173,
    proxy: {
      '/api': { target: 'http://localhost:8095', changeOrigin: true, rewrite: (p) => p.replace(/^\/api/, '') },
      '/ws': { target: 'ws://localhost:8095', ws: true, changeOrigin: true },
    },
  },
});
