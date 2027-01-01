import { readFileSync } from 'node:fs'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

const { version } = JSON.parse(readFileSync('package.json', 'utf8'))

export default defineConfig({
  define: { __APP_VERSION__: JSON.stringify(version) },
  server: {
    host: '127.0.0.1',
    port: Number(process.env.WAILS_VITE_PORT) || 9246,
    strictPort: true,
    // The translations are those of the engine, too.
    fs: { allow: ['..'] },
  },
  // Older targets turn light-dark() into colours that follow Windows and ignore the theme chosen in the app.
  build: { target: ['chrome130', 'safari18'] },
  plugins: [react()],
  // A test reads the colours of the themes.
  test: { css: true },
})
