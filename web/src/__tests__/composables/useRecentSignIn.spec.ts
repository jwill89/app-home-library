import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import type * as Kit from '@jwill89/shared-components-vue'
import type { KitQuestion } from '@jwill89/shared-components-vue'
import { ProblemError } from '@/app/problem'
import { isNotRecent, useRecentSignIn } from '@/composables/useRecentSignIn'
import { useSession } from '@/stores/session'

// The question is the kit's confirm(), which needs a KitConfirmHost on the page; here it is a
// stand-in that keeps what it was asked and gives the answer a test sets.
const asked = vi.hoisted(() => ({ questions: [] as unknown[], answer: true }))
vi.mock('@jwill89/shared-components-vue', async (original) => ({
  ...(await original<typeof Kit>()),
  confirm: (question: unknown) => {
    asked.questions.push(question)
    return Promise.resolve(asked.answer)
  },
}))

const refusal = () =>
  new ProblemError({
    type: 'tag:books.jamescwill.com,2026:sign-in-not-recent',
    status: 403,
    detail: 'You signed in more than ten minutes ago.',
  })
const readOnly = new ProblemError({
  type: 'about:blank',
  status: 403,
  detail: 'a shared view is read-only',
})

let signIn: ReturnType<typeof vi.fn<() => Promise<void>>>

beforeEach(() => {
  asked.questions = []
  asked.answer = true
  setActivePinia(createPinia())
  signIn = vi.fn(() => Promise.resolve())
  useSession().signIn = signIn
})

describe('isNotRecent', () => {
  it('knows the refusal by its type, not by its status', () => {
    expect(isNotRecent(refusal())).toBe(true)
    expect(isNotRecent(readOnly)).toBe(false)
    expect(isNotRecent(new Error('closed'))).toBe(false)
    expect(isNotRecent(undefined)).toBe(false)
  })
})

describe('useRecentSignIn', () => {
  it('asks nothing when the step goes through', async () => {
    const step = vi.fn(() => Promise.resolve('ABCD-2345'))
    expect(await useRecentSignIn()(step)).toBe('ABCD-2345')
    expect(step).toHaveBeenCalledOnce()
    expect(asked.questions).toEqual([])
  })

  it('confirms with the passkey after an older sign-in, then tries again', async () => {
    const step = vi.fn<() => Promise<string>>()
    step.mockRejectedValueOnce(refusal()).mockResolvedValueOnce('ABCD-2345')
    expect(await useRecentSignIn()(step)).toBe('ABCD-2345')
    expect((asked.questions[0] as KitQuestion).title).toBe("Confirm it's you")
    expect(signIn).toHaveBeenCalledOnce()
    expect(step).toHaveBeenCalledTimes(2)
  })

  it('gives nothing back when the owner thinks better of it', async () => {
    asked.answer = false
    const step = vi.fn<() => Promise<string>>().mockRejectedValue(refusal())
    expect(await useRecentSignIn()(step)).toBeUndefined()
    expect(signIn).not.toHaveBeenCalled()
    expect(step).toHaveBeenCalledOnce()
  })

  it('gives nothing back when the passkey prompt is closed', async () => {
    signIn.mockRejectedValue(Object.assign(new Error('closed'), { name: 'NotAllowedError' }))
    const step = vi.fn<() => Promise<string>>().mockRejectedValue(refusal())
    expect(await useRecentSignIn()(step)).toBeUndefined()
    expect(step).toHaveBeenCalledOnce()
  })

  it('throws what else goes wrong, in the step or in signing in', async () => {
    await expect(useRecentSignIn()(() => Promise.reject(readOnly))).rejects.toBe(readOnly)
    expect(asked.questions).toEqual([])
    const failed = new ProblemError({ type: 'about:blank', status: 401, detail: 'Refused.' })
    signIn.mockRejectedValue(failed)
    await expect(useRecentSignIn()(() => Promise.reject(refusal()))).rejects.toBe(failed)
  })
})
