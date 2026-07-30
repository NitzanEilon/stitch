import { svelte } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';
import { VitePWA } from 'vite-plugin-pwa';

export default defineConfig(({ mode }) => {
  const isPagesBuild = mode === 'pages';

  return {
    plugins: [
      svelte(),
      tailwindcss(),
      VitePWA({
        registerType: 'autoUpdate',
        manifest: {
          name: 'Stitch',
          short_name: 'Stitch',
          description: 'A personal library for sewing patterns.',
          theme_color: '#3c2a33',
          background_color: '#fffaf7',
          display: 'standalone',
          icons: [{ src: 'stitch.svg', sizes: 'any', type: 'image/svg+xml' }]
        }
      })
    ],
    build: {
      outDir: isPagesBuild ? 'dist' : '../backend/internal/web/static',
      emptyOutDir: true
    },
    server: {
      proxy: {
        '/api': 'http://localhost:8080'
      }
    }
  };
});
