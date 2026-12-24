import { confirm } from '@jwill89/shared-components-vue'
import { ProblemError } from '@/app/problem'
import { useSession } from '@/stores/session'

/** The problem that refuses a new way in because the owner signed in too long ago for it. */
const notRecent = 'tag:books.jamescwill.com,2026:sign-in-not-recent'

/** Whether a request was refused because the owner's sign-in isn't recent. */
export function isNotRecent(error: unknown): boolean {
  return error instanceof ProblemError && error.type === notRecent
}

/**
 * The one way a page does what takes a sign-in from the last ten minutes, which is adding a
 * passkey or making a setup code. It tries `step`, and when the sign-in is older, asks the owner
 * to confirm it's them with their passkey, then tries again.
 *
 * It gives back what `step` did, or nothing when the owner thought better of confirming, and
 * throws whatever else went wrong, in `step` or in signing in.
 */
export function useRecentSignIn() {
  const session = useSession()
  return async <T>(step: () => Promise<T>): Promise<T | undefined> => {
    try {
      return await step()
    } catch (e) {
      if (!isNotRecent(e)) {
        throw e
      }
    }
    // The press that answers this is also what lets a browser show its passkey prompt.
    const going = await confirm({
      title: "Confirm it's you",
      message: 'You signed in a while ago, and this makes a new way to sign in.',
      confirmLabel: 'Use your passkey',
    })
    if (!going) {
      return undefined
    }
    try {
      await session.signIn()
    } catch (e) {
      // Closing the passkey prompt is a choice, not a failure.
      if (e instanceof Error && e.name === 'NotAllowedError') {
        return undefined
      }
      throw e
    }
    return await step()
  }
}
