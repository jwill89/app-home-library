// @vitest-environment node
// It reads the stylesheet as a file, for contrast.spec.ts's reasons.
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import { below } from '@/app/columns'

const tailwind = readFileSync(
  fileURLToPath(new URL('../../app/theme/tailwind.css', import.meta.url)),
  'utf8',
)

describe('below', () => {
  it('leaves a column out at the widths a line standing in for it shows below', () => {
    const sizes = Object.fromEntries(
      [...tailwind.matchAll(/--container-table-([a-z]+): ([^;]+);/g)].map(
        ([, name = '', width = '']) => [name, width],
      ),
    )
    expect(sizes).toEqual(below)
  })
})
