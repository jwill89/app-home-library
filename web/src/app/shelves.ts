import type { ShelfInput } from '@/types'
import { lengthIn, type Unit } from './format'

/** The least a shelf measures inside before it counts as measured: a shelf narrower or lower holds no book. */
const least = { widthMm: 100, heightMm: 50, depthMm: 50 }

/** What a shelf's measurements still lack, as each one's message, or `''` where it has it. */
export function shelfLacks(s: ShelfInput, unit: Unit) {
  const atLeast = (mm: number) => lengthIn(mm, unit)
  return {
    width: s.widthMm >= least.widthMm ? '' : `Give its width, at least ${atLeast(least.widthMm)}.`,
    height:
      s.heightMm >= least.heightMm ? '' : `Give its height, at least ${atLeast(least.heightMm)}.`,
    depth: s.depthMm >= least.depthMm ? '' : `Give its depth, at least ${atLeast(least.depthMm)}.`,
  }
}

/** Whether a shelf is measured enough to be saved. */
export const measured = (s: ShelfInput) =>
  Object.values(shelfLacks(s, 'in')).every((message) => !message)
