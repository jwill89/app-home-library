// @vitest-environment node
// It reads the stylesheets as files: Vitest hands an imported stylesheet over empty, and under
// jsdom import.meta.url is a page's address rather than this file's.
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import { contrast } from '@/app/theme/contrast'

const read = (name: string) =>
  readFileSync(
    fileURLToPath(new URL(`../../../app/theme/${name}`, import.meta.url)),
    'utf8',
  ).replaceAll('\r', '')
const palette = read('palette.css')
const preset = read('preset.ts')
const tailwind = read('tailwind.css')

// WCAG 2.2 AAA, computed from the palette. A pair the pages put together is listed here; a new
// pair is added in the same change that uses it.

/** The colors a rule of the palette sets, by name, each written #rrggbb. */
function colors(selector: string): Map<string, string> {
  const rule = palette.split(`\n${selector} {`)[1]?.split('\n}')[0] ?? ''
  return new Map(
    [...rule.matchAll(/--([a-z-]+): (#[0-9a-f]+);/g)].map(([, name = '', hex = '']) => [
      name,
      hex.length === 4 ? hex.replace(/[0-9a-f]/g, '$&$&') : hex,
    ]),
  )
}

const schemes = { light: colors(':root'), dark: colors('.scheme-dark') }

const TEXT = 7 // 1.4.6, body text
const EDGE = 3 // 1.4.11, control boundaries, focus rings, states, meaningful icons

// Text and the surfaces it is set on.
const text: [string, string[]][] = [
  ['ink', ['page', 'panel', 'sunken', 'raised', 'highlight']],
  ['ink-muted', ['page', 'panel', 'sunken', 'raised', 'highlight']],
  ['accent', ['page', 'panel', 'raised']],
  ['danger', ['page', 'panel', 'raised']],
  ['success', ['page', 'panel', 'raised']],
  ['warning', ['page', 'panel', 'sunken', 'raised']],
  ['info', ['page', 'panel', 'sunken', 'raised']],
  ['highlight-ink', ['highlight']],
  ['accent-contrast', ['accent', 'accent-hover']],
  ['wood-ink', ['wood']],
  ['danger-contrast', ['danger', 'danger-hover']],
]

// Edges and states and what they sit against.
const edges: [string, string[]][] = [
  ['outline', ['page', 'panel', 'sunken']],
  ['accent', ['page', 'panel', 'raised', 'shelf-back']], // the focus ring; a chosen segment beside the others
  // A switch says on or off by where its handle sits, so the handle is what must stand out
  // from the track, off and on; the two track colors need not differ from each other by 3:1.
  ['panel', ['outline', 'accent']],
]

describe('the palette', () => {
  it('sets every color in both schemes', () => {
    expect(schemes.light.size).toBeGreaterThan(0)
    expect([...schemes.dark.keys()].sort()).toEqual([...schemes.light.keys()].sort())
  })

  // A color misspelled in a var() is no color at all, and nothing else would say so.
  it.each([
    ['preset.ts', preset],
    ['tailwind.css', tailwind.split('@layer base {')[0] ?? ''],
  ])('holds every color %s names', (_file, source) => {
    const named = [...source.matchAll(/var\(--([a-z-]+)\)/g)].map(([, name = '']) => name)
    expect(named.length).toBeGreaterThan(0)
    expect(named.filter((name) => !schemes.light.has(name))).toEqual([])
  })
})

describe.each(['light', 'dark'] as const)('%s scheme', (name) => {
  const color = (key: string) => schemes[name].get(key) ?? ''
  for (const [fg, bgs] of text) {
    for (const bg of bgs) {
      it(`${fg} on ${bg} is at least ${TEXT}:1`, () => {
        expect(contrast(color(fg), color(bg))).toBeGreaterThanOrEqual(TEXT)
      })
    }
  }
  for (const [fg, bgs] of edges) {
    for (const bg of bgs) {
      it(`${fg} against ${bg} is at least ${EDGE}:1`, () => {
        expect(contrast(color(fg), color(bg))).toBeGreaterThanOrEqual(EDGE)
      })
    }
  }
})
