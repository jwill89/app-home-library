import { defineConfig } from '@playwright/test'
import e2e from './playwright.config'

// The attack on the API (e2e/api.attack.ts): the end-to-end tests' own server, new and empty,
// and no browser. On its own, since what it leaves in the library is made up.
export default defineConfig({
  ...e2e,
  testMatch: '*.attack.ts',
  timeout: 300_000,
  retries: 0,
  projects: [{ name: 'api' }],
})
