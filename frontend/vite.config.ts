import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'

export default defineConfig({
  plugins: [svelte()],
  // Keep frontend/dist/.gitkeep (go:embed needs it on a fresh clone);
  // make clean wipes old assets instead.
  build: { emptyOutDir: false },
})
