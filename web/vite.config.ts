import { writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { fileURLToPath, URL } from 'node:url'
import { defineConfig, type Plugin } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

// The compiled SPA is written straight into the Go package that embeds it.
const outDir = fileURLToPath(new URL('../internal/webui/dist', import.meta.url))

// emptyOutDir wipes the tracked placeholder; restore it so `go build` always
// finds the embed directory, even on a fresh clone without a frontend build.
function keepEmbedPlaceholder(): Plugin {
  return {
    name: 'budgeteate-keep-embed-placeholder',
    closeBundle() {
      writeFileSync(join(outDir, '.gitkeep'), '')
    },
  }
}

export default defineConfig({
  plugins: [react(), tailwindcss(), keepEmbedPlaceholder()],
  build: {
    outDir,
    emptyOutDir: true,
    sourcemap: false,
    target: 'es2020',
  },
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
})
