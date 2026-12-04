import shared, { vueConventions, tsStylistic } from '@jwill89/lint-web'

// The shared front-end rules: the Vue style guide in full, typescript-eslint's strict and
// stylistic type-aware rules, accessibility in the templates, and the conventions every
// front end holds. Below them, what only this app needs. A rule is turned off here with
// its reason, or at the one line it does not fit with the reason beside it.
export default [
  {
    ignores: [
      'dist/**',
      'coverage/**',
      'test-results/**',
      // Generated from the API document: its shape is openapi-typescript's.
      'src/api/schema.d.ts',
      // Tooling run by node, in no tsconfig: the type-aware rules can't resolve them.
      '*.config.js',
      '*.config.mjs',
      'scripts/**',
      'public/**',
    ],
  },
  ...shared,
  vueConventions,
  tsStylistic,
  {
    name: 'home-library/kit',
    rules: {
      // Every control comes from the component kit now: PrimeVue, and its themes, are gone.
      'no-restricted-imports': [
        'error',
        {
          patterns: [
            {
              group: ['primevue', 'primevue/*', '@primeuix/*'],
              message: 'PrimeVue is gone: use the component kit, @jwill89/shared-components-vue.',
            },
          ],
        },
      ],
    },
  },
]
