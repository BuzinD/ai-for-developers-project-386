import { fileURLToPath } from 'node:url'
import { defineConfig } from '@playwright/test'

const host = '127.0.0.1'
const apiAddress = `${host}:8105`
const apiOrigin = `http://${apiAddress}`
const webPort = 5105
const webOrigin = `http://${host}:${webPort}`

export default defineConfig({
  testDir: './e2e',
  workers: 1,
  use: {
    baseURL: webOrigin,
    browserName: 'chromium',
  },
  webServer: [
    {
      command: 'go run ./backend/cmd/server',
      cwd: fileURLToPath(new URL('../', import.meta.url)),
      env: { API_ADDR: apiAddress },
      url: `${apiOrigin}/api/health`,
    },
    {
      command: `npm run dev -- --port ${webPort}`,
      env: { API_URL: apiOrigin },
      url: webOrigin,
    },
  ],
})
