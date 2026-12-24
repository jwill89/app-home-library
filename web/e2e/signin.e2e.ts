import type { BrowserContext, Page } from '@playwright/test'
import { expect, test } from './fixtures'

// The passkey ceremonies as a browser runs them, with a virtual authenticator in place of the
// device's own: a device set up with a code from the host, signed out, and signed in again. The
// server reads what a real browser sends, which no Go test can make without an authenticator.

async function who(page: Page): Promise<string> {
  const me = (await (await page.request.get('/api/v1/me')).json()) as { role: string }
  return me.role
}

/** A page in device, with a virtual authenticator that says yes to every ceremony. */
async function withAuthenticator(device: BrowserContext): Promise<Page> {
  const page = await device.newPage()
  const cdp = await device.newCDPSession(page)
  await cdp.send('WebAuthn.enable')
  await cdp.send('WebAuthn.addVirtualAuthenticator', {
    options: {
      protocol: 'ctap2',
      transport: 'internal',
      hasResidentKey: true,
      hasUserVerification: true,
      isUserVerified: true,
      automaticPresenceSimulation: true,
    },
  })
  return page
}

/** Sets the device page is in up with code, naming it name. */
async function setUp(page: Page, code: string, name: string) {
  await page.goto('/setup')
  await page.getByLabel('Setup code').fill(code)
  await page.getByLabel('Name for this device').fill(name)
  await page.getByRole('button', { name: 'Make a passkey' }).click()
}

test('a device set up with a code signs out and back in', async ({ browser }) => {
  const code = process.env.E2E_SETUP_CODE ?? ''
  expect(code, 'the setup code the server setup made').not.toBe('')
  const device = await browser.newContext({ storageState: { cookies: [], origins: [] } })
  const page = await withAuthenticator(device)
  await setUp(page, code, 'Test browser')
  await expect(page).toHaveURL('/')
  expect(await who(page)).toBe('owner')

  await page.goto('/settings')
  await expect(page.getByText('Test browser')).toBeVisible()
  await page.getByRole('button', { name: 'Sign out' }).click()
  await expect(page).toHaveURL('/sign-in')
  expect(await who(page)).toBe('none')

  await page.getByRole('button', { name: 'Sign in with a passkey' }).click()
  await expect(page).toHaveURL('/')
  expect(await who(page)).toBe('owner')
  await device.close()
})

test('a setup code takes a passkey to confirm after an older sign-in, then is made', async ({
  browser,
  request,
}) => {
  const made = (await (await request.post('/api/v1/setup-codes')).json()) as { code: string }
  const device = await browser.newContext({ storageState: { cookies: [], origins: [] } })
  const page = await withAuthenticator(device)
  await setUp(page, made.code, 'An older sign-in')
  await expect(page).toHaveURL('/')
  await page.goto('/settings')

  // No test waits ten minutes: the first answer is the one an older sign-in gets, and the
  // rest is the server's own.
  await page.route(
    '**/api/v1/setup-codes',
    (route) =>
      route.fulfill({
        status: 403,
        contentType: 'application/problem+json',
        headers: { 'X-Content-Type-Options': 'nosniff', 'Referrer-Policy': 'same-origin' },
        json: {
          type: 'tag:books.jamescwill.com,2026:sign-in-not-recent',
          title: 'Sign-in not recent',
          status: 403,
        },
      }),
    { times: 1 },
  )
  const session = async () =>
    (await device.cookies()).find((cookie) => cookie.name.endsWith('hl_session'))?.value
  const before = await session()
  await page.getByRole('button', { name: 'Set up another device or address' }).click()
  await page
    .getByRole('alertdialog', { name: "Confirm it's you" })
    .getByRole('button', { name: 'Use your passkey' })
    .click()
  await expect(page.getByText(/^[A-Z2-9]{4}-[A-Z2-9]{4}$/)).toBeVisible()
  expect(await who(page)).toBe('owner')
  // Confirming is a sign-in of its own, with a session of its own.
  expect(await session()).not.toBe(before)
  await device.close()
})

test('a visitor who types a wrong setup code stays a visitor, on the page', async ({
  browser,
  request,
}) => {
  const made = await request.post('/api/v1/shares', {
    data: {
      name: 'Sign-in test',
      expiresAt: '',
      scope: {
        books: 'all',
        categories: [],
        bookIds: [],
        wishlist: true,
        papers: 'none',
        courseIds: [],
        paperIds: [],
      },
    },
  })
  const { token } = (await made.json()) as { token: string }
  const visitor = await browser.newContext({ storageState: { cookies: [], origins: [] } })
  const page = await visitor.newPage()
  await page.goto(`/s/${token}`)
  expect(await who(page)).toBe('visitor')

  await page.goto('/setup')
  await page.getByLabel('Setup code').fill('ABCD-EFGH')
  await page.getByRole('button', { name: 'Make a passkey' }).click()
  await expect(page.getByRole('alert')).toContainText('That code is wrong, used, or expired')
  await expect(page).toHaveURL('/setup')
  expect(await who(page)).toBe('visitor')
  await visitor.close()
})
