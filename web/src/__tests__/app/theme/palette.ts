import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

const palette = readFileSync(
  fileURLToPath(new URL('../../../app/theme/palette.css', import.meta.url)),
  'utf8',
).replaceAll('\r', '')

/** The colors a rule of the palette sets, by name, each written #rrggbb. */
export function paletteColors(selector: string): Map<string, string> {
  const rule = palette.split(`\n${selector} {`)[1]?.split('\n}')[0] ?? ''
  return new Map(
    [...rule.matchAll(/--([a-z-]+): (#[0-9a-f]+);/g)].map(([, name = '', hex = '']) => [
      name,
      hex.length === 4 ? hex.replace(/[0-9a-f]/g, '$&$&') : hex,
    ]),
  )
}
