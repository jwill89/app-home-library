import { readFileSync } from 'node:fs'
import path from 'node:path'
import { expect, test } from '@playwright/test'
import { attackApi } from '../../shared/test/e2e/api.js'
import { origin, statePath } from './server'

// Made-up requests to every operation of the API, as a visitor and as the owner.
test('the API stands up to made-up requests', async () => {
  const state = JSON.parse(readFileSync(statePath, 'utf8')) as {
    cookies: { name: string; value: string }[]
  }
  const problems = await attackApi({
    spec: path.resolve(import.meta.dirname, '../src/api/openapi.json'),
    url: `${origin}/api/v1`,
    users: {
      visitor: {},
      owner: { Cookie: state.cookies.map((c) => `${c.name}=${c.value}`).join('; ') },
    },
    // Taking a setup code signs in anew, which ends the session it was taken in.
    endsSession: ['POST /auth/logout', 'POST /auth/setup'],
    emptyIsLeftOut: true,
  })
  expect(problems).toEqual([])
})
