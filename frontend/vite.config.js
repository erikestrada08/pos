import { writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

const KEEP_FILE = fileURLToPath(new URL('./dist/.gitkeep', import.meta.url))

// main.go embebe frontend/dist; el .gitkeep mantiene la carpeta en Git aunque Vite la vacíe.
const keepDistFolderInGit = {
  name: 'keep-dist-folder-in-git',
  apply: 'build',
  closeBundle() {
    writeFileSync(KEEP_FILE, '')
  },
}

export default defineConfig({
  plugins: [vue(), tailwindcss(), keepDistFolderInGit],
})
