import { describe, expect, it } from 'vitest'
import { measured, shelfLacks } from '@/app/shelves'
import type { ShelfInput } from '@/types'

/** A shelf as a form starts one, with the measurements given. */
function shelf(widthMm: number, heightMm: number, depthMm: number): ShelfInput {
  return { widthMm, heightMm, depthMm, braceWidthMm: 0, braceHeightMm: 0 }
}

describe('shelfLacks', () => {
  it('lacks nothing on a shelf measured', () => {
    expect(shelfLacks(shelf(800, 300, 250), 'in')).toEqual({ width: '', height: '', depth: '' })
  })

  it('asks for each measurement too small, with the least it takes in the unit chosen', () => {
    expect(shelfLacks(shelf(0, 0, 0), 'cm')).toEqual({
      width: 'Give its width, at least 10 cm.',
      height: 'Give its height, at least 5 cm.',
      depth: 'Give its depth, at least 5 cm.',
    })
  })

  it('takes a measurement of exactly the least', () => {
    expect(shelfLacks(shelf(100, 50, 49), 'cm')).toEqual({
      width: '',
      height: '',
      depth: 'Give its depth, at least 5 cm.',
    })
  })
})

describe('measured', () => {
  it('is whether a shelf lacks nothing', () => {
    expect(measured(shelf(800, 300, 250))).toBe(true)
    expect(measured(shelf(800, 0, 250))).toBe(false)
  })
})
