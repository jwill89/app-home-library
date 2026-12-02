import { axeViolations, WCAG_22_AA } from '@jwill89/test-a11y'
import { expect, test } from '@playwright/test'

// Every main page passes axe at WCAG 2.2 AAA in both color schemes. The library is the one the
// other tests fill (playwright.config.ts runs them first), so the pages show their lists.
const tags = [...WCAG_22_AA, 'wcag2aaa']
const pages = [
  '/',
  '/wishlist',
  '/series',
  '/reading',
  '/papers',
  '/stacks',
  '/scan',
  '/add',
  '/loans',
  '/courses',
  '/shelves',
  '/labels',
  '/gaps',
  '/suggestions',
  '/import',
  '/settings',
]

for (const colorScheme of ['light', 'dark'] as const) {
  test.describe(colorScheme, () => {
    test.use({ colorScheme })

    for (const path of pages) {
      test(`${path} passes axe`, async ({ page }) => {
        await page.goto(path)
        await expect(page.locator('h1')).toHaveCount(1)
        await page.waitForLoadState('networkidle')
        expect(await axeViolations(page, { tags })).toEqual([])
      })
    }

    test.describe('signed out', () => {
      test.use({ storageState: { cookies: [], origins: [] } })

      test('/sign-in passes axe', async ({ page }) => {
        await page.goto('/sign-in')
        await expect(page.locator('h1')).toHaveCount(1)
        expect(await axeViolations(page, { tags })).toEqual([])
      })
    })
  })
}
