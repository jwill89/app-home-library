import { useToast } from '@jwill89/shared-components-vue'
import type { ScanNote } from '@/app/barcodes'
import { messageOf } from '@/app/problem'
import type { ErrorModel } from '@/types'

const tone = { good: 'success', info: 'info', bad: 'error' } as const

// The scan toast on screen, which the next scan's takes the place of, from whichever page the
// scan was on.
let lastScan: string | undefined

/** A toast for a failure, one for a success, and one for each scan. */
export function useNotice() {
  const toast = useToast()
  return {
    /** What a scan came to. Only the latest shows: scanning a shelf quickly must not stack them up. */
    scanned(note: ScanNote) {
      if (lastScan !== undefined) {
        toast.dismiss(lastScan)
      }
      // A problem stays long enough to read what to do about it.
      const duration = note.tone === 'bad' ? 6000 : 2500
      lastScan = toast[tone[note.tone]](note.text, undefined, { duration })
    },
    failed(error: unknown) {
      // Signed out or a link ended: the router has moved to the page that says so.
      if (error && typeof error === 'object' && (error as ErrorModel).status === 401) {
        return
      }
      toast.error(messageOf(error), undefined, { duration: 6000 })
    },
    done(summary: string) {
      toast.success(summary, undefined, { duration: 3000 })
    },
  }
}
