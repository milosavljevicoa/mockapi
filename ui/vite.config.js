import { defineConfig } from 'vite'
import tailwindcss from '@tailwindcss/vite'
import { exec } from 'child_process'

function rescriptPlugin() {
  return {
    name: 'rescript-on-save',
    configureServer(server) {
      let building = false
      let queued = false
      let debounce = null

      const build = () => {
        if (building) { queued = true; return }
        building = true
        exec('npx rescript build', { cwd: process.cwd() }, (err, stdout, stderr) => {
          building = false
          if (err) process.stderr.write(stderr)
          else process.stdout.write(stdout || 'rescript: ok\n')
          if (queued) { queued = false; build() }
        })
      }

      const TRIGGER = '.rescript-save'
      server.watcher.add(TRIGGER)
      server.watcher.on('change', (file) => {
        if (!file.endsWith(TRIGGER)) return
        clearTimeout(debounce)
        debounce = setTimeout(build, 50)
      })
    },
  }
}

export default defineConfig({
  plugins: [tailwindcss(), rescriptPlugin()],

  server: {
    proxy: {
      // Proxy API calls to the Go backend during dev so the UI can be
      // developed with `vite dev` without CORS issues or path rewrites.
      '/_/api': 'http://localhost:9000',
    },
  },

  build: {
    outDir: 'static',
    // Do NOT wipe ui/static/ — index.html must stay for the Go embed directive.
    emptyOutDir: false,
    rollupOptions: {
      input: 'index.html',
      output: {
        // Stable names so the HTML shell's hard-coded script/link tags always
        // resolve without hashed filenames (no asset-manifest needed).
        entryFileNames: 'main.js',
        chunkFileNames: '[name].js',
        // Preserve source filename so CSS outputs as styles.css (not a hashed name).
        assetFileNames: '[name][extname]',
      },
    },
  },
})
