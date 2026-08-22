import { defineConfig } from 'vite';

export default defineConfig({
  root: '.',
  // Definisce il percorso di base in sintonia con le rotte statiche di Echo
  base: '/static/',
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    rollupOptions: {
      // Definiamo il punto di ingresso per TypeScript
      input: 'src/main.ts',
      output: {
        // Rimuoviamo l'hash dal nome del file per permettere un caricamento statico prevedibile
        entryFileNames: 'main.js',
        assetFileNames: '[name].[ext]',
        chunkFileNames: '[name].js',
      }
    }
  },
  // added an /api DEV proxy to vite to handle API calls
  server: {
    port: 4200,
    cors: true,
    proxy: {
      '/api': {
        target: 'http://backend:8080',
        changeOrigin: true,
        secure: false,
      },
      '/ws': {
        target: 'ws://backend:8080',
        ws: true,
        changeOrigin: true,
        secure: false,
      },
    },
  },
});