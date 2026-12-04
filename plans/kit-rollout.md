# Plan: moving onto the component kit

Written 2026-12-01 against shared-components-vue v0.16.1, from Home Library's code. The kit's own plan, and the order every app moves in, is shared-components-vue's `PLAN.md`; this file covers only what is Home Library's.

**Status:** next of the apps to move (decided 2026-12-02), and moved: steps 1 to 9 are done, the last on 2026-12-04, when PrimeVue came out with its last control, the book's rating. The American English change and the dependency updates, which touched the backend, were committed on 2026-12-02, so the move starts from a clean tree in a pass of its own (components.md).

## Why Home Library goes next

It gives the most for the least of any app left:

- **PrimeVue and `@primeuix/themes` leave.** 58 files import PrimeVue: Button 44, DataTable and Column 22, InputText 21, Dialog 18, Select 17, SelectButton 11, Textarea 7, ToggleSwitch 6, InputNumber 6, AutoComplete 2, IconField 2, Rating 1, ProgressBar 1. The built table chunk alone is 270 KB and the button chunk 106 KB, minified.
- **The kit already does what Home Library asked of it.** Pages over the rows as well as under them, a choice of page size, group rows, several choices at once in a segmented control, `ask()` with three answers for `useStaleSave`, a toast's own duration and KitDescriptionList from its `detail-list` were built in v0.13.0 and v0.14.0 from Home Library's own copies.
- **Its tests are ready.** The 22 Vitest specs test logic and mount nothing, and the only PrimeVue classes they name are `usePagedTable`'s paginator ones, which go with it. The end-to-end suite runs axe on 16 signed-in pages and finds things by role (205 `getByRole`, one class locator), so it passes before and after each screen moves.
- **It proves the Tailwind and PrimeVue setup for Kindred**, which shares its `tailwind.css` layer line, its preset shape and its PrimeVue options, and moves later on the same ground.

## What moves

| Home Library's | The kit's |
| --- | --- |
| PrimeVue Button | KitButton, KitIconButton, with `size` where PrimeVue's was small or large: PrimeVue's default `primary`, `secondary` the kit's default, a text button `quiet` (`plain` where it was secondary), a pressed toggle `pressed` |
| DataTable, Column, `usePagedTable` and its pass-through labels | KitDataTable: `pagesAbove`, `pageSizes`, `groupBy` for SuggestedChanges' subheader rows, and its three-press sort for the two removable ones |
| InputText, IconField, Textarea, InputNumber | KitTextField with its `before` place for the search icon, KitTextarea (which grows), KitNumberField |
| Dialog, `useConfirmAction`, `useStaleSave` | KitDialog, `confirm()`, `ask()` |
| Toast, `useNotice` | KitToastHost, `useToast()`, `setToastDurations()` |
| Select, AutoComplete (BookPicker, PaperPicker) | KitSelect, KitCombobox with the app's own search |
| SelectButton, three of them `multiple` | KitSegmentedControl, several at once where it was `multiple` |
| ToggleSwitch, ProgressBar and QueueProgress | KitSwitch, KitProgress |
| LibraryTabs (links drawn as tabs) | KitNavList, through the app's router |
| TagInput | KitTagInput, offering the names in use once something is typed (`suggestAfter`, Decisions) |
| `app/clipboard.ts` and its toasts | KitCopyButton, which copies text and HTML as this one did and says so on itself (Decisions) |
| The hidden file inputs in six files, with `capture` and `multiple` | KitFileField, which takes both |
| Every date input, a loan's two among them | KitDatePicker, a loan's due day held after the day lent by `min` (Decisions) |
| SubjectList and LateNote | KitBadge |
| The skip link, PageHeader, PagePanel, the plain `role="alert"` and `role="status"` lines | KitSkipLink, KitPageHeader, KitPagePanel, KitAlert and the empty, error and loading states |

These stay Home Library's: the book cover, the shelf and spine drawings, and the perspective crop. Rating in BookForm, kept here while the kit had no rating, is the kit's KitRating since step 9 (v0.21.0, Decisions).

## Colors

### The palette leaves the preset

Home Library's colors live in PrimeVue's preset (`app/theme/preset.ts`, `schemes.light` and `schemes.dark`), and `tailwind.css` reads them back from the `--p-*` variables PrimeVue writes. Those variables go when PrimeVue does, and every color with them. So the first step moves the palette into a stylesheet of its own (`app/theme/palette.css`): each color once per scheme under `:root` and `.scheme-dark`, the class `app/scheme.ts` already sets on `<html>`. The preset then reads the palette, rather than the palette coming out of the preset, until the preset goes. `contrast.spec.ts` reads `palette.css` from then on.

### What points where

`kit-theme.css`, unlayered on `:root` beside the palette (a custom property is worked out on the element that declares it, and the scheme class sits on `<html>`, which teleported dialogs and toasts still inherit from):

| Kit token | Home Library's |
| --- | --- |
| `surface`, `surface-raised`, `surface-sunken` | page, panel, sunken |
| `text`, `text-muted` | ink, inkMuted |
| `accent`, `on-accent`, `focus-ring` | accent, accentContrast, accent |
| `danger`, `on-danger`, `success` | danger, dangerContrast, success |
| `control-border`, `hairline` | outline, hairline |
| `warning` | **new**: ochre, `#664a00` light and `#f2cf7a` dark |
| `info` | **new**: ink blue, `#1d4b7a` light and `#a3cdf5` dark |

Home Library's danger is already one color for words and fills, as the kit's is, so nothing moves there. It has **no warning or info color**: its toasts draw both in ink. Each gets a value in both schemes (decided 2026-12-02): ochre and ink blue, the candidates furthest from danger and from the accent. Measured on 2026-12-02 with the kit's `pairRatio()`, all 81 of its pairs pass in both schemes with them, and both read at 7:1 on Home Library's own raised surface too, a hovered row. `contrast.spec.ts` holds them, running the kit's `TOKEN_PAIRS` in both schemes, as MathBot's does. Success in the light scheme is the thinnest, 7.08:1 on the page; the spec watches it. In the light scheme warning and danger look nearly alike with red-green color blindness, as any warm color that dark would, so each tone's icon and words carry the difference.

## Shapes and type

`--kit-radius-sm: var(--radius-cover)` (3 px) and `--kit-radius-md: var(--radius-control)` (6 px). The fonts are the same system stacks as the kit's, set from Home Library's own so they stay one. The text sizes are the kit's own, at the owner's word of 2026-12-03, so a page's title and a box's heading are larger than the app's were.

## The cascade

`tailwind.css` line 5 names the layers as `theme, base, primevue, components, utilities`. With no `kit` there, the kit's stylesheet would land after `utilities` and beat every Tailwind class on a kit component. The line becomes `@layer theme, base, primevue, kit, components, utilities;`, so Tailwind's base and PrimeVue sit under the kit and a utility class still wins. About 64 Tailwind classes sit on PrimeVue components in 33 files; each is checked as its component moves, since a class falls on whichever element the kit's component takes it on.

## Stacking

PrimeVue raises its overlays from z-index 1000 and its dialogs from 1100; the kit's dialog is 50, its toasts 60 and its popups 70. While both are on the page, a kit toast or menu would show under a PrimeVue dialog. `kit-theme.css` sets `--kit-layer-dialog`, `-toast` and `-popup` above PrimeVue's until its last import goes, then back to the kit's scale.

**A dialog moves whole, with every list in it.** Tried in a browser on 2026-12-02, under the page's policy: a kit list, toast and question each work in or over a PrimeVue dialog, but Escape on a kit list there closes the dialog with it. A PrimeVue list in a kit dialog is worse: a modal of the kit's takes presses away from the rest of the page (`pointer-events: none` on the body), which a PrimeVue list is drawn on, so it shows and can't be pressed. No z-index changes either, so a dialog and the selects and pickers in it move in one change. Seven dialogs hold one: AreaDialog, CopyGoneDialog, CourseCopyDialog, CourseDialog, LoanDialog, the one in ShareLinks, and BookView's for a copy, through CopyFields. BookPicker, PaperPicker and CopyFields stand on pages too, and move for both at once.

## Toasts sit at the top

Every toast sits at the top, as the kit has it (decided 2026-12-02, done the same day): until then Home Library's showed at the bottom, centered above the tab bar, with a second group at the top, centered, for scanning.

- `kit-theme.css` sets `--kit-toast-inset-top: var(--spacing-bar)`, the height of the sticky bar at the top, so a toast clears it.
- The kit's stack is up to 26rem wide (`--kit-width-toast`): the whole width of a phone, and the right-hand end of a wider screen, where PrimeVue's were centered.
- The scanning group is the one stack's. `scanned()` keeps the id its last toast was given, for the whole app, and dismisses it before it raises the next, so only the latest shows, as `removeGroup('scan')` did.
- `useNotice` passes each toast the length it had (`duration`: 6, 3 or 2.5 seconds).
- The rule in `tailwind.css` that lifted a bottom toast over the tab bar went with PrimeVue's.
- The owner saw them there and kept them (2026-12-02), knowing a toast covers the right-hand end of the page's header while it shows: a series' Mark read and Rename at 1280 px, the line under the title at 390 px.
- Their icons are the app's own Font Awesome icons, given to KitToastHost through its `icon` slot in `App.vue` (decided 2026-12-02, done the same day): the scanner's notes' for success, information and error (`faCircleCheck`, `faCircleInfo`, `faCircleExclamation`), and `faTriangleExclamation` for a warning. The kit takes no Font Awesome kit of its own.

## Tests

- **AAA axe first**: done, 2026-12-02. `a11y.e2e.ts` runs with `'wcag2aaa'`, as the Gallery's and TarotGen.io's do, in both color schemes and after the other specs have filled the library (it was first by name, so it met an empty one), so the move is measured against the standard's target.
- **What it found**: no contrast finding in either scheme. Buttons whose name left out the words they show (WCAG 2.5.3, level A), fixed on the pages the run opens and, by reading every template, in the dialogs and pages it doesn't. Axe run by hand at 390 and 1280 px in both schemes, on the main pages, the book, series, paper and shelf-check pages, the edit pages and 21 buttons' dialogs, found two links in sentences with no underline, fixed with the three more the templates hold, and one finding that is the dialog's: PrimeVue leaves the page behind an open dialog in reach of axe, so a button there counts as covered. It goes with PrimeVue's Dialog. Not opened: a course's page (the test library has none), the setup page, and the dialogs a source's answer or a camera opens.
- The end-to-end flows already reach the catalog, documents, shelves, stacks (with the 44 px check), the stale save, upkeep, sign-in and offline. Each screen is moved with its flow green before and after.
- `useStaleSave.spec.ts` mocks the kit's `ask()`, which throws with no KitConfirmHost, and hears the toasts through `onToast()`, with `dismissAllToasts()` after each test, as MathBot's `setup.ts` does (done, 2026-12-02). The kit doesn't export its `toastManager`, so a spec takes a toast back that way rather than stubbing the manager. `useNotice.spec.ts` stands in for `useToast()`, to see the last scan's toast taken back before the next one shows.

## Steps

1. Commit the American English change, so the move is a pass of its own: done, 2026-12-02.
2. Vue to 3.5.46 or later, the kit's peer: done, 3.5.46 on 2026-12-02.
3. The palette leaves the preset; `contrast.spec.ts` follows; warning and info get the values above: done, 2026-12-02. Every variable PrimeVue generates and every Tailwind color came out as before in both schemes.
4. AAA in the end-to-end run, in both schemes on a filled library, and what it finds fixed: done, 2026-12-02.
5. Install the kit from its release file, v0.17.0 or later; the `kit` layer in `tailwind.css`, `kit-theme.css` with its spec, the kit's `style.css`, `ConfigProvider` with the page's nonce (Reka's Select writes a `<style>` of its own), and the toast and confirm hosts: done, 2026-12-02, at v0.17.0, with no change on screen. No lightbox host: nothing in the app shows a picture large, so nothing calls `openLightbox()`.
6. The shared pieces, in four passes, each a session of its own:
   1. Toasts and questions: done, 2026-12-02. `useNotice` raises every toast through the kit's `useToast()`, every confirmation is the kit's `confirm()`, and the stale save's question is `ask()`, with Cancel beside its two answers. `useConfirmAction` is gone, each call now `confirm()` with the words it had ("Keep it" where it named no other). PrimeVue's two Toasts, its ConfirmDialog, ToastService, ConfirmationService, the preset's toast colors and the `.p-toast` rules in `tailwind.css` went with them. KitToastHost draws the app's Font Awesome icons through its `icon` slot.
   2. Buttons: done, 2026-12-02. All 212 of PrimeVue's Buttons, in 44 files, are the kit's: 211 KitButtons and one KitIconButton (a contributor's Remove). PrimeVue's default became `variant="primary"`, its secondary the kit's default, a text button `quiet`, or `plain` where it was secondary, a link-like `as="a"` a KitButton with `href`, and `aria-pressed` the kit's `pressed`, so a toggle that is on fills with the accent. A destructive text button, red words before, is `quiet` in the accent, at the owner's choice: the question it asks first keeps the red. The focus ring is 3 px, the kit's, at the owner's choice: the app's `:focus-visible` rule and the preset's `focusRing` went from 2 px. The preset keeps only the colors of the secondary text button PrimeVue's Dialog still draws as its close button, and the target-size rule in `tailwind.css` keeps `.p-button` for it, until the dialogs move.
   3. Fields and form fields, and each dialog together with the selects and pickers in it (Stacking): done, 2026-12-02. FormField is gone: every labeled control is in the kit's KitFormField, its slot's `field` bound onto the control (`v-bind="field"`), or, for a PrimeVue control still on a page, its `id` and `labelledBy` with `group`. InputText, Textarea and InputNumber are KitTextField, KitTextarea and KitNumberField, the two searches' IconField a KitTextField with the icon in its `before` place, and TagInput and LengthField take the slot's `field` too; an emptied length or number is `undefined`, as KitNumberField gives it. All 22 dialogs are KitDialog: those that send a form take `submit-label`, which makes the body a `<form novalidate>`; their help is the `description` under the title, and the headings inside them are h3 under its h2. The selects in them are KitSelect, and the pickers KitCombobox with the app's own search: BookPicker, PaperPicker, and the course in CourseCopyDialog and ShareLinks, which were filtered Selects. Pulling a book on the Stacks focuses its spine before the dialog opens, so closing it gives the focus back there. No save button is grayed out for a form not filled in, which closes AGENTS.md's gap of 2026-12-02: `useMissing` says what each form lacks, beside its field or, where nothing has a field of its own (a share link's choices, a lookup's undecided changes, a cover not chosen), in an alert line, and focuses the first field in error. `app/shelves.ts` holds what a shelf needs measured, for the bookcase and shelf dialogs. The crop dialog's Use button shows as busy while the photo loads, which is waiting, not something missing. The selects on pages, outside any dialog (the book form's category, format and contributors' roles, the paper form's kind and course, the Stacks' arrangement, the Library's and the Loans' filters and the rest), stay PrimeVue's until step 8. The preset's button colors and the `.p-button`, `.p-autocomplete-option`, `.p-inputnumber-*` and `.p-dialog-*` rules in `tailwind.css` went with the last of their components. It takes the kit's v0.17.1 (Kit work this needs), which it found the need of.
   4. The page header and panel, alerts, and the empty, failed and loading states: done, 2026-12-03. PageHeader and PagePanel are gone: every page's title and trail is KitPageHeader (its `details` slot the kit's `description` slot, its actions the `actions` slot), PublicPage's too, with the library's mark in its `icon` slot, and every box is KitPagePanel. The thirteen that group a form's fields take its `fieldset` form, named by the heading, an h3 in a dialog (Kit work this needs). The lines that said a condition in place are KitAlert, `live` where they appear while the page is open: an error with no field of its own, "No connection" over a kept list, an import's report, a calendar link, share link or setup code shown once, the labels sent to print, a book with no copy free to lend. A load in progress is KitLoadingState, a failed one KitErrorState with Try again, and a list that holds nothing outside a table KitEmptyState. The book, course, paper and series pages, the two Edit pages and the shelf check had no loading or failed state, showing nothing and a toast: each has both now, and a reload that fails with the record shown keeps it and says so in a toast. The search for a DOI tries again from its failed state. Settings' library search gives its error to its KitFormField. Left as they were: the live counts (a label sheet's, the Stacks' found), the answer to Where does this go?, a lookup's running progress, which is KitProgress's in step 8, and the scanners' hidden announcements, since the kit keeps `announce()` to itself. The tables' empty rows move with the tables in step 7. It takes the kit's v0.18.0 (Kit work this needs).
7. The lists, table by table onto KitDataTable, and LibraryTabs onto KitNavList: done, 2026-12-03. All 33 tables, in 21 files, are the kit's, and a table that holds nothing says so through its empty state, with what to do. The cell that names each row is its row header, and a row opens its record by the link in it alone: a press anywhere else on a row of the library, the papers, the courses and the wishlist opened it before (Decisions). A lesser column a phone has no room for is left out below a width the table measures (`hideBelow`), at `app/columns.ts`'s widths, each the table's on a page where the window stands at the breakpoint that hid it before, and the line in a cell standing in for it shows below the same width through a container query (`@table-md:hidden`); a table in a box leaves the column out a little sooner than it did. The lists with no column to sort, the gaps, the suggestions and the scans, stand in title order through `byTitle`, since the feed adds a new row at the end. The library keeps its page, page size and sort in its store, as the table's models. SuggestedChanges groups its rows by the record's place, so a book and a paper with the same number never share a heading. The book page's scanned copy keeps its accent bar, on the cell's own block, since the kit's rows take no class. The search for a DOI is no table but a list, each candidate with its This one button: a choice among a few candidates is a set of buttons (components.md). LibraryTabs is the kit's KitNavList in a row, the Books tab marked on its own page alone, its icons through the `icon` slot. `usePagedTable` is gone, its page turn the kit's, and with the tables the `.p-paginator-*` and `.p-datatable-*` rules in `tailwind.css`, and the reduced-motion rule for PrimeVue's spinner, which nothing draws now, with AGENTS.md's note on PrimeVue's icon style. It takes the kit's v0.19.0 (Kit work this needs).
8. The rest, in three passes, each a commit of its own:
   1. The choices: the selects and pickers outside a dialog, the segments and the switches: done, 2026-12-03. Every select on a page is KitSelect: the book form's category, format and contributors' roles, the paper form's kind, the Stacks' arrangement, the filters of the Library, the Loans' history, the missing details and the suggested changes, the reading year, the import's books not marked as owned, and a row's reading status. A select takes no blank value, so the book form's Category starts on "Worked out from the details", the first in its list, which saves the category empty as the × did (Decisions), and a format not known stays a choice of its own. The paper form's course is KitCombobox, found by typing as in the course dialogs, its × leaving the paper on no course. Every set of buttons that chose (SelectButton) is KitSegmentedControl, `multiple` where several are chosen (an area's categories and shelves, a share link's kinds); a book's "Add it to" takes words for its values, since a segment's value is a word or a number. A suggested change is Take it, Keep or Later, each starting on Later, and "Every one" is three buttons that set them all, Take every one, Keep every one and Later for all (Decisions). Every switch is KitSwitch, which says On or Off beside its thumb; the one in a course's table is named by a label only a screen reader hears, since the kit's switch puts an `aria-label` on its wrapper rather than the switch. The `.p-inputtext`, `.p-select` and `.p-togglebutton` sizes in `tailwind.css`, the reduced-motion rules for a select's list and a switch's handle with their two keyframes, and the preset's segment, switch, field and highlight colors went with them, and `contrast.spec.ts`'s pair for a switch's handle, which the kit's own pairs hold now.
   2. Dates and files: done, 2026-12-03. Every date is KitDatePicker in a `group` KitFormField, typed in its parts or picked from its calendar: a book's Started and Finished, a copy's Acquired on, the day a copy went, a loan's Lent on, Due back and Returned on, and a share link's Works through. A loan's two days stay two pickers, its due day and return held after the day lent by `min` (Decisions), as a share link's last day is from tomorrow. A required date left empty marks its parts invalid, so `useMissing` goes to the first of them. Every file chosen is KitFileField: a cover's or a page's photo (CoverPhoto, a field for the camera, `capture`, and one for an image file), a paper's files on its page and with a new paper (`multiple`, up to 40 MB each, the server's `catalog.FileLimit`, through `documentFileKinds` and `documentFileLimit`), the paper form's RIS export, and the Import page's export file. A field whose files the app sends as they are chosen binds no model and takes `add`; a new paper's files are the field's model, listed with a Remove each where the app's list had Leave out. Each says under its button what it takes (the RIS field how to make the file, the camera's nothing) and refuses a file of another kind in words, and every file field's button is the kit's bordered one, the Import page's no longer filled (Decisions). The photo buttons say what they photograph ("Take a photo of the cover"), since the button's words name the field's hidden input too. It takes the kit's v0.19.1 (Kit work this needs), which it found the need of: a dialog with a date in it stayed open on Escape from the date's month, day or year, and a date's calendar was "Event Date" to a screen reader.
   3. The small rest: progress, tags, badges, the clipboard and the skip link: done, 2026-12-03. QueueProgress, the lookup's progress on the Gaps, Library, Import and Suggestions pages, draws the kit's KitProgress under its line, the Import page's counts in the bar's line under it, and the whole is still a status. TagInput is the kit's KitTagInput inside the app's own component, since the API sends a list of none as `null` and a name already there in other capitals isn't added twice (`normalize`): each name is a chip under the field with its Remove, and the names in use are Add buttons under it once a letter is typed (`suggestAfter`, Decisions), where the browser's datalist offered them. SubjectList shows each subject as a KitBadge, and LateNote is a KitBadge in the error tone with its mark; both stay the app's components, as AGENTS.md names them. The three Copy buttons, a citation's, the calendar feed's link and a share link's, are KitCopyButton, which says "Copied" or "Couldn’t copy" on itself (Decisions); `app/clipboard.ts` and their toasts are gone. The skip link is KitSkipLink, which focuses `main-content` with no hash in the address, as AppShell's own did; the focus after a move to another page stays AppShell's. The `highlight-ink` token, which only the subjects used, went with them, and its pair in `contrast.spec.ts`, and the reduced-motion rule for PrimeVue's progress bar. The token check (`scripts/check-tokens.mjs`) took the add icon's slot, `#add-icon`, for the color `#add`, so a hex color now ends only where no letter, digit or hyphen follows. It takes the kit's v0.20.0 (Kit work this needs), which it found the need of: a suggestion pressed after a few letters were typed went in as those letters.
9. PrimeVue and `@primeuix/themes` come out; ESLint refuses `primevue` (packages.md); `--kit-layer-*` goes back to the kit's scale; the `.p-*` sizing and motion rules in `@layer components` are deleted: done, 2026-12-04. The book's rating, PrimeVue's last control, is the kit's KitRating (Decisions): "No rating" and then five stars, one stop for Tab with the arrow keys choosing. `main.ts` no longer installs PrimeVue, `app/theme/preset.ts` is gone, and `tailwind.css` names the layers `theme, base, kit, components, utilities`; the last `.p-*` rule, the rating's star size, went with it, the others having gone with their components. `kit-theme.css` no longer raises the kit's dialogs, toasts and popups over PrimeVue's lists, so they take the kit's own 50, 60 and 70, over the app's bar at 10. ESLint refuses an import of `primevue` or `@primeuix/*` (`no-restricted-imports`), and the app's `label-has-for`, `form-control-has-label` and `no-autofocus` options, which named PrimeVue's controls and FormField, went with them: the shared rules hold, since no template has a bare field or an `autofocus` left. `contrast.spec.ts` checks the colors `tailwind.css` names, the preset's having gone. It takes the kit's v0.21.0 (Kit work this needs), which also brings a switch's press area to its full 44 px, short by 2 px before, as its sweep found.

## Kit work this needs

shared-components-vue v0.21.0, for PrimeVue's removal (decided 2026-12-04):

- KitRating, a rating in stars in a `group` KitFormField: "No rating" and then a star a step, its value the stars given and 0 for none, as the API's `rating` is. Each star is pressed over 44 px and named in words, and the stars up to the one chosen are filled in the accent and the rest outlined, so it needs no new color token.
- KitGlyph draws the star, filled or outlined.
- A checkbox's box, a radio's ring and a switch's track are pressed over the full 44 px round them. The step's sweep found "No rating"'s ring reached only 40 px, and the switches 42: the press area was measured from inside the control's border.

shared-components-vue v0.20.0, for the small rest's pass (decided 2026-12-03):

- KitTagInput takes `suggestAfter`, how many characters are typed before any suggestion shows, for a long list in no order of likelihood, as a library's authors from A (Decisions).
- A suggestion pressed, or reached by Tab past the chips, goes in as itself: Reka added what was typed on any blur, so a press after a few letters added the letters instead. What was typed is added when the focus leaves the whole field, and a suggestion's button keeps the focus on a press.

shared-components-vue v0.19.1, for the dates and files pass (decided 2026-12-03):

- An Escape pressed in a date's or a time's part goes on to the dialog around it, which closes, as from any other field: Reka's part cancelled every key but Tab, so the Lend, It's gone, Add a copy and share link dialogs stayed open.
- A date's calendar is "Calendar" to a screen reader, with the month it shows, where Reka's default called every one "Event Date" (Decisions); a picker's `calendarLabel` names it otherwise.

shared-components-vue v0.19.0, for the lists pass (decided 2026-12-03):

- A column takes `hideBelow`, the table's width below which it isn't drawn, for a lesser column a phone has no room for; the search, the filters, the sort and a CSV still read it.
- A page turned from the pages under the rows brings the pages over them into view, with the focus on the same control there (Next for Next), as `usePagedTable` did.

shared-components-vue v0.18.0, for the headers, panels, alerts and states pass (decided 2026-12-03):

- KitPagePanel takes `fieldset`, for a group of a form's fields: a `<fieldset>` named by its heading and described by its line.
- A crumb in KitPageHeader's trail is pressed over 44 px each way, where it was the height of its words.

shared-components-vue v0.17.1, for the fields and dialogs pass (decided 2026-12-02):

- A question asked through `confirm()` or `ask()` from inside a KitDialog opens over it. KitConfirmHost is mounted with the app, before any page's dialog, and on their one layer the dialog was drawn over the question, which couldn't be pressed.
- A field's input, a number field's buttons, and a combobox's input and button lie over the box's edge, so each is pressed over the full 44 px, where they were 42 px inside it.

## Decisions for the owner

None open. Decided 2026-12-04:

- **A book's rating is the kit's KitRating**, built in the kit first (v0.21.0), and step 9 waits for that release before it is committed: five stars after "No rating", rather than a KitRadioGroup of words, the fallback this plan named, which draws no stars, or a star rating of the app's own.

Decided 2026-12-03:

- **The Copy buttons are the kit's KitCopyButton**, saying "Copied" or "Couldn’t copy" on themselves, rather than the app's `copyText()` and a toast at the top: the words stay where the press was.
- **A list of names offers the names in use only once something is typed**, through the kit's `suggestAfter` (v0.20.0), and the small rest's pass waits for that release before it is committed: genres, authors and series come A to Z, so offering them before a letter is typed would list every author from A under the field.
- **Escape from a date's part is fixed in the kit** (v0.19.1), and the dates and files pass waits for that release before it is committed, rather than going ahead with the gap listed in AGENTS.md.
- **A date's calendar is "Calendar" to a screen reader**, with the month it shows, the kit's own word in v0.19.1, where Reka's default was "Event Date": every calendar in the app is called the same, which a person hears after pressing its field's "Choose a date" button.
- **A loan's two days stay two date pickers**, Lent on and Due back, the due day's calendar starting from the day lent, rather than the one range picker this plan named: Lent on is required with its own error and Due back optional with its own hint, which one field under one caption couldn't tell apart.
- **Every file field's button takes the kit's one look**, the bordered default: the Import page's loses its fill and the paper form's RIS button gains a border, rather than KitFileField gaining a `variant` in a kit release first.
- **A suggested change can be left for later as a choice of its own**: each detail is Take it, Keep or Later, starting on Later, and "Every one" is three buttons, Take every one, Keep every one and Later for all, since the kit's segmented control always holds a choice and can't be pressed back to none.
- **A book's category left to the details is a choice in its list**, "Worked out from the details", first and chosen while no category is set, since the kit's select has no × to clear it.

- **A phone leaves the lesser columns out**, as the app's tables did, through a column's `hideBelow` in the kit (v0.19.0), rather than the kit's rows stacked as cards below a width.
- **A row opens its record by its title's link alone**: a press anywhere else on a row of the library, the papers, the courses and the wishlist no longer opens it, as in the kit's table and every other list of the app.
- **A group of a form's fields stays a group** in the kit's panel, which gains a `fieldset` form (v0.18.0), rather than becoming a plain section; the headers, panels, alerts and states pass waits for that release before it is committed.
- **Page titles and boxes keep the kit's sizes**, seen beside the app's own: a page title 2rem where it was 1.5rem, a box's heading 1.25rem where it was 1.125rem, and a box's padding 1.5rem on a wide screen where it was 1rem, rather than the app's set through the kit's text tokens or new header and panel tokens.

Decided 2026-12-02:

- **A question over a dialog, and the fields' 44 px, are fixed in the kit** (v0.17.1), and the fields and dialogs pass waits for that release before it is committed, rather than the app working round the kit or taking 42 px fields for now.

- **Toasts sit at the top**, as the kit has them, rather than the kit gaining a bottom placement; seen there after the first pass, they stay at the right below the bar, over the page header's right-hand end while one shows.
- **Toasts show the app's Font Awesome icons** through the kit's `icon` slot, not the kit's own shapes: the kit takes no Font Awesome kit of its own.
- **The focus ring is 3 px wide**, the kit's, on every control, rather than the kit's set to the app's 2 px.
- **A destructive button is quiet, in the accent**, as the app's other text buttons, rather than the kit's filled red: the question it asks first carries the red.
- **Warning is ochre and info ink blue**, in the values above.
