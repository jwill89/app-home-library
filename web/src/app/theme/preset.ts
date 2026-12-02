import { definePreset } from '@primeuix/themes'
import Aura from '@primeuix/themes/aura'

// PrimeVue's theme, pointed at the app's colors (palette.css), which follow the scheme
// themselves, so a component's tokens are the same in both. The three ramps are the steps
// PrimeVue takes a color from where the theme leaves one to it.

// The accent's, book cloth.
const cloth = {
  50: '#fdf3f3',
  100: '#fbe5e6',
  200: '#f6cfd1',
  300: '#eea9ad',
  400: '#e27a81',
  500: '#d0505a',
  600: '#b73742',
  700: '#9a2a35',
  800: '#852630',
  900: '#6d232c',
  950: '#3d0f14',
}

// The light scheme's, paper and ink.
const paper = {
  0: '#ffffff',
  50: '#faf9f7',
  100: '#f3f1ed',
  200: '#e6e2db',
  300: '#d3cdc3',
  400: '#a8a196',
  500: '#7c766c',
  600: '#5e5951',
  700: '#46423c',
  800: '#2f2c28',
  900: '#1e1c19',
  950: '#12110f',
}

// The dark scheme's, slate.
const slate = {
  0: '#ffffff',
  50: '#f6f7f9',
  100: '#eceef2',
  200: '#d5d9e0',
  300: '#b1b8c4',
  400: '#8791a2',
  500: '#687387',
  600: '#535d6f',
  700: '#444c5b',
  800: '#2b313b',
  900: '#1c2028',
  950: '#111419',
}

/** A component's tokens in both schemes: the colors they name follow the scheme. */
const both = <T>(tokens: T) => ({ light: tokens, dark: tokens })

function semantic(surface: Record<number, string>) {
  return {
    surface,
    primary: {
      color: 'var(--accent)',
      contrastColor: 'var(--accent-contrast)',
      hoverColor: 'var(--accent-hover)',
      activeColor: 'var(--accent-hover)',
    },
    highlight: {
      background: 'var(--highlight)',
      focusBackground: 'var(--highlight)',
      color: 'var(--highlight-ink)',
      focusColor: 'var(--highlight-ink)',
    },
    text: {
      color: 'var(--ink)',
      hoverColor: 'var(--ink)',
      mutedColor: 'var(--ink-muted)',
      hoverMutedColor: 'var(--ink)',
    },
    content: {
      background: 'var(--panel)',
      hoverBackground: 'var(--raised)',
      borderColor: 'var(--hairline)',
      color: 'var(--ink)',
      hoverColor: 'var(--ink)',
    },
    formField: {
      background: 'var(--sunken)',
      disabledBackground: 'var(--raised)',
      filledBackground: 'var(--raised)',
      filledHoverBackground: 'var(--raised)',
      filledFocusBackground: 'var(--sunken)',
      borderColor: 'var(--outline)',
      hoverBorderColor: 'var(--ink-muted)',
      focusBorderColor: 'var(--accent)',
      invalidBorderColor: 'var(--danger)',
      color: 'var(--ink)',
      disabledColor: 'var(--ink-muted)',
      placeholderColor: 'var(--ink-muted)',
      invalidPlaceholderColor: 'var(--danger)',
      floatLabelColor: 'var(--ink-muted)',
      floatLabelFocusColor: 'var(--accent)',
      floatLabelActiveColor: 'var(--ink-muted)',
      floatLabelInvalidColor: 'var(--danger)',
      iconColor: 'var(--ink-muted)',
    },
  }
}

// PrimeVue's components draw some of their own colors from mid-gray steps of the surface,
// which fall short of AAA on these surfaces; each is pointed at a scheme color instead.
const buttons = {
  root: {
    secondary: {
      background: 'var(--raised)',
      hoverBackground: 'var(--hairline)',
      activeBackground: 'var(--hairline)',
      borderColor: 'var(--outline)',
      hoverBorderColor: 'var(--ink-muted)',
      activeBorderColor: 'var(--ink-muted)',
      color: 'var(--ink)',
      hoverColor: 'var(--ink)',
      activeColor: 'var(--ink)',
      focusRing: { color: 'var(--accent)', shadow: 'none' },
    },
    danger: {
      background: 'var(--danger)',
      hoverBackground: 'var(--danger-hover)',
      activeBackground: 'var(--danger-hover)',
      borderColor: 'var(--danger)',
      hoverBorderColor: 'var(--danger-hover)',
      activeBorderColor: 'var(--danger-hover)',
      color: 'var(--danger-contrast)',
      hoverColor: 'var(--danger-contrast)',
      activeColor: 'var(--danger-contrast)',
      focusRing: { color: 'var(--danger)', shadow: 'none' },
    },
  },
  text: {
    primary: {
      hoverBackground: 'var(--raised)',
      activeBackground: 'var(--raised)',
      color: 'var(--accent)',
    },
    secondary: {
      hoverBackground: 'var(--raised)',
      activeBackground: 'var(--raised)',
      color: 'var(--ink-muted)',
    },
    danger: {
      hoverBackground: 'var(--raised)',
      activeBackground: 'var(--raised)',
      color: 'var(--danger)',
    },
  },
}

// A choice in a set of buttons: the chosen one is filled with the accent, so the state is
// told by more than a shade of gray.
const toggleButtons = {
  root: {
    background: 'var(--raised)',
    checkedBackground: 'var(--raised)',
    hoverBackground: 'var(--raised)',
    borderColor: 'var(--outline)',
    checkedBorderColor: 'var(--outline)',
    color: 'var(--ink-muted)',
    hoverColor: 'var(--ink)',
    checkedColor: 'var(--accent-contrast)',
  },
  content: { checkedBackground: 'var(--accent)' },
  icon: {
    color: 'var(--ink-muted)',
    hoverColor: 'var(--ink)',
    checkedColor: 'var(--accent-contrast)',
  },
}

// A switch is drawn at the target size: the default is a third of it.
const switches = {
  root: {
    background: 'var(--outline)',
    hoverBackground: 'var(--ink-muted)',
    checkedBackground: 'var(--accent)',
    checkedHoverBackground: 'var(--accent-hover)',
  },
  handle: {
    background: 'var(--panel)',
    hoverBackground: 'var(--panel)',
    checkedBackground: 'var(--panel)',
    checkedHoverBackground: 'var(--panel)',
  },
}

// A toast sits on the panel color with a colored edge, so its words keep the panel's contrast.
const tone = (color: string) => ({
  background: 'var(--panel)',
  borderColor: color,
  color,
  detailColor: 'var(--ink)',
  closeButton: { hoverBackground: 'var(--raised)', focusRing: { color, shadow: 'none' } },
})
const toasts = {
  success: tone('var(--success)'),
  error: tone('var(--danger)'),
  info: tone('var(--ink)'),
  warn: tone('var(--ink)'),
}

export const preset = definePreset(Aura, {
  semantic: {
    primary: cloth,
    focusRing: {
      width: '2px',
      style: 'solid',
      color: '{primary.color}',
      offset: '2px',
      shadow: 'none',
    },
    colorScheme: {
      light: semantic(paper),
      dark: semantic(slate),
    },
  },
  components: {
    button: { colorScheme: both(buttons) },
    togglebutton: {
      colorScheme: both(toggleButtons),
    },
    toggleswitch: {
      root: { width: '4.5rem', height: '2.75rem', gap: '0.25rem' },
      handle: { size: '2.25rem' },
      colorScheme: both(switches),
    },
    // A toast's close button at the target size: the default is 28 pixels.
    toast: {
      closeButton: { width: '2.75rem', height: '2.75rem' },
      colorScheme: both(toasts),
    },
  },
})
