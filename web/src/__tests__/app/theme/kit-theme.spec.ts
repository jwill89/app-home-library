// @vitest-environment node
// It reads the stylesheets as files, for contrast.spec.ts's reasons.
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import {
  COLOR_TOKENS,
  KIT_TOKENS,
  TOKEN_PAIRS,
  describePair,
  pairRatio,
  parseHex,
} from '@jwill89/shared-components-vue/contrast'
import { paletteColors } from './palette'

const read = (path: string) =>
  readFileSync(fileURLToPath(new URL(`../../../${path}`, import.meta.url)), 'utf8').replaceAll(
    '\r',
    '',
  )
const theme = read('app/theme/kit-theme.css')
const tailwind = read('app/theme/tailwind.css')

/** The kit's tokens the theme sets, by name without `--kit-`, with what each is pointed at. */
const mapped = new Map(
  [...theme.matchAll(/--kit-([a-z0-9-]+): ([^;]+);/g)].map(([, name = '', value = '']) => [
    name,
    value,
  ]),
)
/** The token of the app's own one points at: `var(--ink)` is `ink`. */
const target = (token: string) => /^var\(--([a-z-]+)\)$/.exec(mapped.get(token) ?? '')?.[1] ?? ''

const schemes = { light: paletteColors(':root'), dark: paletteColors('.scheme-dark') }

describe('the kit’s theme', () => {
  it('sets every color the kit draws with, to one of the palette’s', () => {
    const unset = COLOR_TOKENS.filter((token) => !schemes.light.has(target(token)))
    expect(unset).toEqual([])
  })

  it('sets no token the kit never reads', () => {
    expect([...mapped.keys()].filter((token) => !KIT_TOKENS.includes(token))).toEqual([])
  })

  it('points each at a token the app has, the stacking apart', () => {
    const ours = (name: string) =>
      schemes.light.has(name) || new RegExp(`^ {2}--${name}: `, 'm').test(tailwind)
    const missing = [...mapped.keys()].filter(
      (token) => !token.startsWith('layer-') && !ours(target(token)),
    )
    expect(missing).toEqual([])
  })
})

describe.each(['light', 'dark'] as const)('the kit in the %s scheme', (scheme) => {
  it.each(TOKEN_PAIRS.map((pair) => [describePair(pair), pair] as const))(
    '%s holds its floor',
    (_, pair) => {
      const color = (token: string) => parseHex(schemes[scheme].get(target(token)) ?? '')
      expect(pairRatio(pair, color)).toBeGreaterThanOrEqual(pair.floor)
    },
  )
})

describe('the cascade’s layers', () => {
  it('sets the kit over the base styles and PrimeVue, and under the utilities', () => {
    expect(tailwind).toMatch(
      /^@layer theme, base, primevue, kit, components, utilities;\n\n@import/m,
    )
  })

  it('are named before the kit’s stylesheet is read', () => {
    const imports = [...read('main.ts').matchAll(/^import '([^']+\.css)'$/gm)].map(
      ([, path = '']) => path,
    )
    const [ours, kits] = ['./app/theme/tailwind.css', '@jwill89/shared-components-vue/style.css']
    expect(imports).toContain(kits)
    expect(imports.indexOf(ours)).toBeLessThan(imports.indexOf(kits))
    expect(imports).toContain(ours)
  })
})
