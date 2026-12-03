import { beforeEach, describe, expect, it, vi } from 'vitest'
import { scanNote } from '@/app/barcodes'
import type { ErrorModel } from '@/types'

// The kit's toasts, as a stand-in that keeps each call: the tone or `dismiss`, then what it was
// given. A toast's id is the number of calls made before it.
const calls = vi.hoisted(() => [] as unknown[][])
vi.mock('@jwill89/shared-components-vue', () => {
  const raise = (tone: string) => (title: string, detail?: string, options?: unknown) => {
    calls.push([tone, title, detail, options])
    return `toast-${String(calls.length)}`
  }
  return {
    useToast: () => ({
      success: raise('success'),
      error: raise('error'),
      warning: raise('warning'),
      info: raise('info'),
      dismiss: (id: string) => calls.push(['dismiss', id]),
    }),
  }
})

// useNotice keeps the scan toast on screen for the whole app, so each test loads it afresh.
async function notice() {
  return (await import('@/composables/useNotice')).useNotice()
}

beforeEach(() => {
  calls.length = 0
  vi.resetModules()
})

describe('useNotice', () => {
  it('tells a success for three seconds', async () => {
    ;(await notice()).done('Book removed')
    expect(calls).toEqual([['success', 'Book removed', undefined, { duration: 3000 }]])
  })

  it("tells a failure in the server's words for six seconds", async () => {
    const problem: ErrorModel = { type: 'about:blank', status: 503, title: 'No connection' }
    ;(await notice()).failed(problem)
    expect(calls).toEqual([['error', 'No connection', undefined, { duration: 6000 }]])
  })

  it('says nothing of a sign-in that ended, which its own page tells', async () => {
    ;(await notice()).failed({ type: 'about:blank', status: 401, title: 'Unauthorized' })
    expect(calls).toEqual([])
  })

  it('tells each scan in its tone, a problem for longer', async () => {
    const n = await notice()
    n.scanned(scanNote('Scanned 9780141439518. Looking it up…', 'good'))
    n.scanned(scanNote('Already in your library: Emma', 'info'))
    n.scanned(scanNote('That is not an ISBN', 'bad'))
    expect(calls.filter((c) => c[0] !== 'dismiss')).toEqual([
      ['success', 'Scanned 9780141439518. Looking it up…', undefined, { duration: 2500 }],
      ['info', 'Already in your library: Emma', undefined, { duration: 2500 }],
      ['error', 'That is not an ISBN', undefined, { duration: 6000 }],
    ])
  })

  it('shows only the latest scan, from whichever page it was on', async () => {
    const scan = await notice()
    const check = (await import('@/composables/useNotice')).useNotice()
    scan.scanned(scanNote('Found: Emma', 'good'))
    check.scanned(scanNote('Not on this shelf: Persuasion', 'info'))
    expect(calls.map((c) => c[0])).toEqual(['success', 'dismiss', 'info'])
    expect(calls[1]).toEqual(['dismiss', 'toast-1'])
  })

  it('leaves the other toasts to their time', async () => {
    const n = await notice()
    n.done('Saved')
    n.scanned(scanNote('Found: Emma', 'good'))
    n.failed(new Error('Failed to fetch'))
    expect(calls.map((c) => c[0])).toEqual(['success', 'success', 'error'])
  })
})
