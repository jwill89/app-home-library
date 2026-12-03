// The widths a table leaves a lesser column out below, for KitColumn's `hideBelow`: each a table's
// on a page where the window is at the breakpoint of the same name, where these columns were hidden
// before the tables were the kit's. A table in a box is a little narrower, so it leaves one out a
// little sooner. tailwind.css holds the same widths as `--container-table-*`, so a line in a cell
// that stands in for a column left out shows below the same width, the table an `@container`
// (`@table-md:hidden`); columns.spec.ts holds the two together.
export const below = {
  sm: '38rem',
  md: '45rem',
  lg: '61rem',
  xl: '75rem',
} as const
