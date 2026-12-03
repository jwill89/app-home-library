import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { dismissAllToasts, onToast } from '@jwill89/shared-components-vue'
import type * as Kit from '@jwill89/shared-components-vue'
import type { KitQuestion, KitToast } from '@jwill89/shared-components-vue'
import { isStale, useStaleSave } from '@/composables/useStaleSave'
import type { ErrorModel } from '@/types'

// The question is the kit's ask(), which needs a KitConfirmHost on the page; here it is a
// stand-in that keeps what it was asked and gives the answer a test sets. The toasts are the
// kit's own, heard as they are raised.
const asked = vi.hoisted(() => ({ questions: [] as unknown[], answer: null as string | null }))
vi.mock('@jwill89/shared-components-vue', async (original) => ({
  ...(await original<typeof Kit>()),
  ask: (question: unknown) => {
    asked.questions.push(question)
    return Promise.resolve(asked.answer)
  },
}))
let toasts: Omit<KitToast, 'id'>[] = []
let stopListening: () => void = () => undefined

const words =
  'This book was changed on another device or page since you opened it. Load the latest to see the change, or save yours over it.'
const refusal: ErrorModel = {
  type: 'about:blank',
  status: 409,
  title: 'Conflict',
  detail: words,
  errors: [{ location: 'body.updatedAt', message: words }],
}
const duplicate: ErrorModel = {
  type: 'about:blank',
  status: 409,
  title: 'Conflict',
  detail: 'There is already a bookcase named Hall.',
  errors: [{ location: 'body.name', message: 'There is already a bookcase named Hall.' }],
}

interface Kept {
  id: number
  title: string
  updatedAt?: string
}

/** The choices a form gives, each recording that it ran. */
function form(latest: { data?: Kept; error?: unknown } = {}) {
  return {
    latest: vi.fn(() => Promise.resolve(latest)),
    load: vi.fn<(r: Kept) => unknown>(),
    overwrite: vi.fn<(updatedAt: string | undefined) => unknown>(),
  }
}

const question = () => asked.questions.at(-1) as KitQuestion
const settled = () => new Promise((resolve) => setTimeout(resolve, 0))

beforeEach(() => {
  asked.questions = []
  asked.answer = null
  toasts = []
  stopListening = onToast(({ tone, title, detail }) => {
    toasts.push({ tone, title, detail })
  })
})

// A toast raised with no host waits for the next host, which would be the next test's.
afterEach(() => {
  stopListening()
  dismissAllToasts()
})

describe('isStale', () => {
  it('knows a save refused because the record moved', () => {
    expect(isStale(refusal)).toBe(true)
  })

  it('takes nothing else for one', () => {
    expect(isStale(duplicate)).toBe(false)
    expect(isStale({ ...refusal, status: 422 })).toBe(false)
    expect(isStale({ type: 'about:blank', status: 409, errors: null })).toBe(false)
    expect(isStale(new Error('Failed to fetch'))).toBe(false)
    expect(isStale(undefined)).toBe(false)
  })
})

describe('useStaleSave', () => {
  it("asks what to do in the server's words, with the two choices", () => {
    const stale = useStaleSave()
    expect(stale(refusal, form())).toBe(true)
    expect(asked.questions).toHaveLength(1)
    expect(question()).toEqual({
      title: 'Changed since you opened it',
      message: words,
      answers: [
        { value: 'latest', label: 'Load the latest' },
        { value: 'mine', label: 'Save mine over it', primary: true },
      ],
    })
  })

  it('loads the latest into the form when the owner loads it', async () => {
    const latest = { id: 4, title: 'Middlemarch', updatedAt: '2026-11-16T10:00:05Z' }
    const choices = form({ data: latest })
    asked.answer = 'latest'
    useStaleSave()(refusal, choices)
    await settled()
    expect(choices.latest).toHaveBeenCalledOnce()
    expect(choices.load).toHaveBeenCalledWith(latest)
    expect(choices.overwrite).not.toHaveBeenCalled()
  })

  it("saves the form over the change with the latest record's stamp", async () => {
    const choices = form({
      data: { id: 4, title: 'Middlemarch', updatedAt: '2026-11-16T10:00:05Z' },
    })
    asked.answer = 'mine'
    useStaleSave()(refusal, choices)
    await settled()
    expect(choices.overwrite).toHaveBeenCalledWith('2026-11-16T10:00:05Z')
    expect(choices.load).not.toHaveBeenCalled()
  })

  it('leaves the form as it is when the owner cancels', async () => {
    const choices = form({ data: { id: 4, title: 'Middlemarch' } })
    useStaleSave()(refusal, choices)
    await settled()
    expect(choices.latest).not.toHaveBeenCalled()
    expect(choices.load).not.toHaveBeenCalled()
    expect(choices.overwrite).not.toHaveBeenCalled()
    expect(toasts).toEqual([])
  })

  it('says why when the latest cannot be fetched, and changes nothing', async () => {
    const choices = form({ error: { type: 'about:blank', status: 503, title: 'No connection' } })
    asked.answer = 'mine'
    useStaleSave()(refusal, choices)
    await settled()
    expect(choices.overwrite).not.toHaveBeenCalled()
    expect(toasts).toEqual([{ tone: 'error', title: 'No connection', detail: undefined }])
  })

  it('says so when the record was removed meanwhile', async () => {
    const choices = form({})
    asked.answer = 'latest'
    useStaleSave()(refusal, choices)
    await settled()
    expect(choices.load).not.toHaveBeenCalled()
    expect(toasts).toEqual([
      {
        tone: 'error',
        title: 'It is no longer here: it was removed on another device or page.',
        detail: undefined,
      },
    ])
  })

  it('leaves any other refusal to the form, and asks nothing', () => {
    const choices = form()
    expect(useStaleSave()(duplicate, choices)).toBe(false)
    expect(useStaleSave()(new Error('Failed to fetch'), choices)).toBe(false)
    expect(asked.questions).toHaveLength(0)
    expect(choices.latest).not.toHaveBeenCalled()
  })
})
