import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// Wails serves the built files from the webview root, so asset URLs stay absolute.
export default defineConfig({
  plugins: [vue()],
  base: '/',
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    chunkSizeWarningLimit: 2000
  }
})
