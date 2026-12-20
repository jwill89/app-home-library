import { expect, test } from '@playwright/test'
import type { Book, Suggestions } from '../src/types'
import { bookToInput } from '../src/app/book'
import { addBook, toasts } from './library'

test('a book added by hand is in the library, on its own page', async ({ page }) => {
  await page.goto('/add')
  await page.getByRole('button', { name: 'By hand' }).click()
  await page.getByRole('button', { name: 'Start the form' }).click()
  await page.getByLabel(/^Title/).fill('The Name of the Wind')
  await page.getByRole('button', { name: 'Save the book' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'The Name of the Wind' })).toBeVisible()
  await page.goto('/')
  await expect(page.getByText('The Name of the Wind').first()).toBeVisible()
})

test('a copy lent, then back', async ({ page, request }) => {
  const id = await addBook(request, { title: 'A Lent Book' })
  await page.goto(`/books/${id}`)
  await page.getByRole('button', { name: /^Lend copy/ }).click()
  // Lent too soon: the dialog says who is missing, beside the field, and goes to it.
  await page.getByRole('button', { name: 'Lend it' }).click()
  await expect(page.getByText('Say who has it.')).toBeVisible()
  await expect(page.getByLabel('Lent to')).toBeFocused()
  await page.getByLabel('Lent to').fill('Sam')
  await expect(page.getByText('Say who has it.')).toBeHidden()
  await page.getByRole('button', { name: 'Lend it' }).click()
  await expect(page.getByText(/Lent to Sam on/)).toBeVisible()
  await page.getByRole('button', { name: /is back: mark it returned today/ }).click()
  await expect(page.getByRole('button', { name: /^Lend copy/ })).toBeVisible()
})

test('a loan’s days are typed in their parts, or the due day set by a tap', async ({
  page,
  request,
}) => {
  const id = await addBook(request, { title: 'Lent By The Day' })
  await page.goto(`/books/${id}`)
  const lend = page.getByRole('button', { name: /^Lend copy/ })
  const dialog = page.getByRole('dialog')
  const lent = dialog.getByRole('group', { name: /^Lent on/ }).getByRole('spinbutton')
  // Escape in a date's part closes the dialog, as from any other field.
  await lend.click()
  await lent.first().focus()
  await page.keyboard.press('Escape')
  await expect(dialog).toBeHidden()
  await lend.click()
  await dialog.getByLabel('Lent to').fill('Ana')
  await lent.first().click()
  await page.keyboard.type('11012026')
  await expect(lent).toHaveText(['11', '01', '2026'])
  await dialog.getByRole('button', { name: 'Due in 2 weeks' }).click()
  const due = dialog.getByRole('group', { name: 'Due back' }).getByRole('spinbutton')
  await expect(due).toHaveText(['11', '15', '2026'])
  await dialog.getByRole('button', { name: 'Lend it' }).click()
  await expect(dialog).toBeHidden()
  const book = (await (await request.get(`/api/v1/books/${id}`)).json()) as Book
  const loan = book.copies?.[0]?.loan
  expect([loan?.lentOn, loan?.dueOn]).toEqual(['2026-11-01', '2026-11-15'])
})

test('a wanted book waits on the wishlist until it is got', async ({ page, request }) => {
  await addBook(request, { title: 'Something Wanted' }, true)
  await page.goto('/wishlist')
  await expect(page.getByRole('link', { name: 'Something Wanted' })).toBeVisible()
  await page.getByRole('button', { name: /^Got it: put Something Wanted/ }).click()
  await expect(page.getByRole('link', { name: 'Something Wanted' })).toBeHidden()
  await page.goto('/')
  await expect(page.getByText('Something Wanted').first()).toBeVisible()
})

test('a copy that has gone keeps its record, and comes back', async ({ page, request }) => {
  const id = await addBook(request, { title: 'Given Away' })
  await page.goto(`/books/${id}`)
  await page.getByRole('button', { name: /has left the library$/ }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByLabel('How it went').click()
  await page.getByRole('option', { name: 'Donated' }).click()
  await dialog.getByLabel('Note').fill('To the school library')
  await dialog.getByRole('button', { name: 'Mark it gone' }).click()
  await expect(page.getByText(/Donated on .*: To the school library/)).toBeVisible()
  // The owner's list keeps it and says so; the stacks don't stand it on a shelf.
  await page.goto('/')
  const row = page.getByRole('row', { name: /Given Away/ })
  await page.getByRole('searchbox', { name: 'Search the library' }).fill('Given Away')
  await expect(row).toContainText('No longer in the library')
  await page.goto('/stacks')
  await expect(page.locator('[id^="spine-"]').first()).toBeVisible()
  await expect(page.locator(`#spine-${id}`)).toHaveCount(0)
  await page.goto(`/books/${id}`)
  await page.getByRole('button', { name: /^Bring it back:/ }).click()
  await expect(page.getByText(/Donated on/)).toBeHidden()
})

test('a series says which volume is missing', async ({ page, request }) => {
  await addBook(request, { title: 'Run, the first', series: 'A Test Run', seriesNumber: '1' })
  await addBook(request, { title: 'Run, the third', series: 'A Test Run', seriesNumber: '3' })
  await page.goto('/series')
  const row = page.getByRole('row', { name: /A Test Run/ })
  await expect(row).toContainText('2')
  await expect(row).toContainText('4')
})

test('a book read again keeps its earlier read', async ({ page, request }) => {
  const id = await addBook(request, {
    title: 'Read Twice',
    readStatus: 'read',
    startedOn: '2025-04-01',
    finishedOn: '2025-05-01',
  })
  await page.goto(`/books/${id}`)
  await page.getByRole('button', { name: 'Read it again' }).click()
  await expect(page.getByRole('heading', { name: 'Earlier reads' })).toBeVisible()
  await expect(page.getByText('May 1, 2025')).toBeVisible()
  // Being read again, and finished before: it is in both lists.
  await page.goto('/reading')
  await expect(page.getByRole('link', { name: 'Read Twice' })).toHaveCount(2)
})

test('the details a book lacks are listed', async ({ page, request }) => {
  await addBook(request, { title: 'Thin Record' })
  await page.goto('/gaps')
  await expect(page.getByRole('heading', { level: 1, name: 'Missing details' })).toBeVisible()
  await expect(page.getByRole('link', { name: 'Thin Record' })).toBeVisible()
})

test('a book marked read from the library list, without opening it', async ({ page, request }) => {
  await addBook(request, { title: 'Marked From the List' })
  await page.goto('/')
  await page.getByLabel('Reading status of Marked From the List').click()
  await page.getByRole('option', { name: 'Read', exact: true }).click()
  await expect(page).toHaveURL(/\/$/)
  await page.reload()
  await expect(page.getByLabel('Reading status of Marked From the List')).toHaveText('Read')
})

test('a whole series marked read, with no day made up', async ({ page, request }) => {
  const ids = [
    await addBook(request, { title: 'Saga, the first', series: 'A Read Saga', seriesNumber: '1' }),
    await addBook(request, { title: 'Saga, the second', series: 'A Read Saga', seriesNumber: '2' }),
  ]
  await page.goto('/series')
  await page.getByRole('link', { name: 'A Read Saga', exact: true }).click()
  await page.getByRole('button', { name: 'Mark read' }).click()
  await page.getByRole('button', { name: 'Mark them read' }).click()
  await expect(toasts(page).getByText('Marked 2 books of A Read Saga read')).toBeVisible()
  for (const id of ids) {
    const book = (await (await request.get(`/api/v1/books/${id}`)).json()) as {
      readStatus: string
      finishedOn: string
    }
    expect(book).toMatchObject({ readStatus: 'read', finishedOn: '' })
  }
})

test('going back to the library lands on the page it was on', async ({ page, request }) => {
  for (let i = 1; i <= 55; i++) {
    await addBook(request, { title: `Paged ${String(i).padStart(3, '0')}` })
  }
  await page.goto('/')
  await page.getByPlaceholder(/^Title, author/).fill('Paged')
  // The pages are turned from above the list and from below it; from below, the list goes back
  // to its top, the focus with it.
  const above = page.getByRole('button', { name: 'Page 2' }).first()
  await page.getByRole('button', { name: 'Page 2' }).last().click()
  await expect(above).toBeFocused()
  await expect(above).toBeInViewport()
  await page.getByRole('link', { name: 'Paged 051' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Paged 051' })).toBeVisible()
  await page.goBack()
  await expect(page.getByRole('link', { name: 'Paged 051' })).toBeVisible()
  await expect(above).toHaveAttribute('aria-current', 'page')
})

test('a book edited from a series: Back goes to the list and the series, not the edit', async ({
  page,
  request,
}) => {
  await addBook(request, { title: 'Back Button Book', series: 'A Back Series', seriesNumber: '1' })
  await page.goto('/series')
  await page.getByRole('link', { name: 'A Back Series', exact: true }).click()
  await page.getByRole('link', { name: 'Back Button Book' }).click()
  await page.getByRole('button', { name: 'Edit', exact: true }).click()
  await page.getByLabel('Subtitle').fill('Now With a Subtitle')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('Now With a Subtitle').first()).toBeVisible()
  await expect(page).toHaveURL(/\/books\/\d+$/)
  await page.goBack()
  await expect(page).toHaveURL(/\/series\/\d+$/)
  await expect(page.getByRole('link', { name: 'Back Button Book' })).toBeVisible()
  await page.goBack()
  await expect(page).toHaveURL(/\/series$/)
})

test('a book removed: Back does not lead to it', async ({ page, request }) => {
  const id = await addBook(request, { title: 'Soon Removed' })
  await page.goto('/')
  await page.getByPlaceholder(/^Title, author/).fill('Soon Removed')
  await page.getByRole('link', { name: 'Soon Removed' }).click()
  await page.getByRole('button', { name: 'Remove the book' }).click()
  await page.getByRole('button', { name: 'Remove the book' }).last().click()
  await expect(page).toHaveURL(/\/$/)
  await page.goBack()
  await expect(page).not.toHaveURL(new RegExp(`/books/${id}$`))
})

test('the trail over a book leads to its series and the library', async ({ page, request }) => {
  const id = await addBook(request, {
    title: 'Trail Book',
    series: 'A Trail Series',
    seriesNumber: '2',
  })
  await page.goto(`/books/${id}/edit`)
  const trail = page.getByRole('navigation', { name: 'Breadcrumb' })
  await expect(trail.getByRole('link')).toHaveText(['Library', 'A Trail Series', 'Trail Book'])
  await trail.getByRole('link', { name: 'A Trail Series' }).click()
  await expect(page).toHaveURL(/\/series\/\d+$/)
  await expect(page.getByRole('heading', { level: 1, name: 'A Trail Series' })).toBeVisible()
  await expect(page.getByRole('link', { name: 'Trail Book' })).toBeVisible()
})

test('a book taken out of its series stays out, and a series said to be none', async ({
  page,
  request,
}) => {
  await addBook(request, { title: 'Line One', series: 'A Publisher Line', seriesNumber: '1' })
  const out = await addBook(request, {
    title: 'Line Two',
    series: 'A Publisher Line',
    seriesNumber: '2',
  })
  await page.goto('/series')
  await page.getByRole('link', { name: 'A Publisher Line', exact: true }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'A Publisher Line' })).toBeVisible()
  await page.getByRole('button', { name: 'Not in this series: Line Two' }).click()
  await page.getByRole('button', { name: 'Take it out' }).click()
  await expect(page.getByRole('link', { name: 'Line Two' })).toBeHidden()
  await expect(page.getByRole('link', { name: 'Line One' })).toBeVisible()
  const book = (await (await request.get(`/api/v1/books/${out}`)).json()) as {
    series: string
    sources: Record<string, string>
  }
  expect(book.series).toBe('')
  expect(book.sources.series).toBe('owner')

  await page.getByRole('button', { name: 'Not a series' }).click()
  await page.getByRole('button', { name: 'It is not a series' }).click()
  await expect(page).toHaveURL(/\/series$/)
  await expect(page.getByRole('link', { name: 'A Publisher Line', exact: true })).toBeHidden()
  // A source's series put aside takes no book; the owner typing it makes it a series again.
  const fromSource = await addBook(request, {
    title: 'Line Three',
    series: 'A Publisher Line',
    sources: { series: 'openlibrary' },
  })
  const again = (await (await request.get(`/api/v1/books/${fromSource}`)).json()) as {
    series: string
  }
  expect(again.series).toBe('')
})

test('a wanted book had in another edition says so, and comes off the list', async ({
  page,
  request,
}) => {
  const author = [{ name: 'Ann Twiceprinted', role: 'author' as const }]
  const had = await addBook(request, { title: 'Two Printings', contributors: author })
  await addBook(request, { title: 'Two Printings: A Second Edition', contributors: author }, true)
  await addBook(
    request,
    { title: 'Two Printings', contributors: [{ name: 'Other Hand', role: 'author' as const }] },
    true,
  )
  await page.goto('/wishlist')
  await expect(page.getByRole('link', { name: 'another edition' })).toHaveAttribute(
    'href',
    `/books/${had}`,
  )
  await page.getByRole('button', { name: 'Remove the one you have' }).click()
  await page.getByRole('button', { name: 'Remove it' }).click()
  await expect(page.getByRole('link', { name: 'Two Printings: A Second Edition' })).toBeHidden()
  // Another author's book of the same title is still wanted, and the one had is still had.
  await expect(page.getByRole('link', { name: 'Two Printings', exact: true })).toBeVisible()
  await page.goto(`/books/${had}`)
  await expect(page.getByRole('heading', { level: 1, name: 'Two Printings' })).toBeVisible()
})

test('the library by category: worked out, chosen, and filtered', async ({ page, request }) => {
  const manga = await addBook(request, {
    title: 'A Category Manga',
    series: 'A Category Manga (Manga)',
    seriesNumber: '1',
  })
  await addBook(request, { title: 'A Category Novel', ddc: '823.92' })
  await page.goto('/')
  await page.getByRole('button', { name: /^Manga \d+$/ }).click()
  await expect(page.getByRole('button', { name: /^Manga \d+$/ })).toHaveAttribute(
    'aria-pressed',
    'true',
  )
  await expect(page.getByRole('link', { name: 'A Category Manga' })).toBeVisible()
  await expect(page.getByRole('link', { name: 'A Category Novel' })).toBeHidden()
  await page.getByRole('button', { name: /^All \d+$/ }).click()

  // Chosen on the Edit page, it is kept whatever its details say.
  await page.goto(`/books/${manga}/edit`)
  await expect(page.getByText('From its class number, subjects, and publisher')).toBeVisible()
  await page.getByLabel('Category').click()
  await page.getByRole('option', { name: 'Light novel' }).click()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page).toHaveURL(new RegExp(`/books/${manga}$`))
  await page.reload()
  const facts = page.locator('.detail-list')
  await expect(facts.getByText('Light novel')).toBeVisible()
  await expect(facts.getByText('from you')).toBeVisible()

  // Left to the details again, the first choice in the list, it is worked out from them anew.
  await page.goto(`/books/${manga}/edit`)
  await page.getByLabel('Category').click()
  await expect(page.getByRole('option').first()).toHaveText('Worked out from the details')
  await page.getByRole('option', { name: 'Worked out from the details' }).click()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page).toHaveURL(new RegExp(`/books/${manga}$`))
  await page.goto(`/books/${manga}/edit`)
  await expect(page.getByLabel('Category')).toHaveText('Manga')
  await expect(page.getByText('From its class number, subjects, and publisher')).toBeVisible()
})

test('a link to the documents of before goes to the papers', async ({ page }) => {
  await page.goto('/documents')
  await expect(page).toHaveURL(/\/papers$/)
  await expect(page.getByRole('heading', { level: 1, name: 'Papers' })).toBeVisible()
})

test('the library shows a change made elsewhere without being reloaded', async ({
  page,
  request,
}) => {
  const id = await addBook(request, { title: 'Changed Elsewhere' })
  await page.goto('/')
  const row = page.getByRole('row', { name: /Changed Elsewhere/ })
  await expect(row).toContainText('Unread')
  // Another device marks it begun, and adds a book: the open list hears of both.
  const res = await request.put(`/api/v1/books/${id}/read-status`, {
    data: { readStatus: 'reading', on: '2026-11-05' },
  })
  expect(res.ok(), await res.text()).toBe(true)
  await expect(row).toContainText('Reading')
  await addBook(request, { title: 'Added Elsewhere' })
  await expect(page.getByRole('row', { name: /Added Elsewhere/ })).toBeVisible()
})

// The cover detection's worker, as built, in a browser: it loads OpenCV and finds the cover.
// opencv-js 5 exports its module as a promise, and a worker that does not wait on it fails
// every detection in silence, leaving the owner to place the corners by hand.
test('a photo of a cover: its edges are found and the corners put on them', async ({
  page,
  request,
}) => {
  const id = await addBook(request, { title: 'Edges Found' })
  await page.goto(`/books/${id}`)
  // A light cover on a dark table, drawn in the page and chosen as the image.
  const png = await page.evaluate(() => {
    const canvas = document.createElement('canvas')
    canvas.width = 800
    canvas.height = 600
    const ctx = canvas.getContext('2d')
    if (!ctx) {
      throw new Error('no 2d canvas')
    }
    ctx.fillStyle = '#232323'
    ctx.fillRect(0, 0, 800, 600)
    ctx.fillStyle = '#d2d2d2'
    ctx.fillRect(160, 100, 480, 400)
    return canvas.toDataURL('image/png').split(',')[1] ?? ''
  })
  await page.getByLabel('Choose an image of the cover').setInputFiles({
    name: 'cover.png',
    mimeType: 'image/png',
    buffer: Buffer.from(png, 'base64'),
  })
  // The first search loads OpenCV, several megabytes, so it is given the time a phone would be.
  await expect(page.getByText('The corners are on the cover that was found.')).toBeVisible({
    timeout: 30_000,
  })
})

test('a lookup’s changes each start on Later, and only those taken or kept are saved', async ({
  page,
  request,
}) => {
  // Look up again is offered a book with an ISBN, but one added with an ISBN is queued for the
  // background lookup, which asks the real sources and could change the book mid-test, or still
  // wait on them when the test is over. Given its ISBN by an edit, it is never queued.
  const id = await addBook(request, {
    title: 'Changes Offered',
    publisher: 'Own Press',
    pages: 100,
  })
  const book = async () => (await (await request.get(`/api/v1/books/${id}`)).json()) as Book
  const isbn = await request.put(`/api/v1/books/${id}`, {
    data: { ...bookToInput(await book()), isbn: '9781234567897' },
  })
  expect(isbn.status(), await isbn.text()).toBe(200)
  expect((await book()).enrichment).not.toBe('pending')
  // What the sources give now is the test's own, so the same two details differ every run.
  await page.route(`**/api/v1/books/${id}/refresh`, async (route) => {
    const now = await book()
    const suggested = { ...bookToInput(now), publisher: 'Their Press', pages: 120 }
    suggested.sources = { ...suggested.sources, publisher: 'openlibrary', pages: 'openlibrary' }
    const answer: Suggestions = { book: now, fields: ['publisher', 'pages'], suggested }
    await route.fulfill({ json: answer })
  })
  await page.goto(`/books/${id}`)
  await page.getByRole('button', { name: 'Look up again' }).click()
  const dialog = page.getByRole('dialog', { name: 'What the sources say now' })
  const publisher = dialog.getByRole('group', { name: 'Publisher' })
  const pages = dialog.getByRole('group', { name: 'Pages' })
  for (const detail of [publisher, pages]) {
    await expect(detail.getByRole('button', { name: 'Later' })).toHaveAttribute(
      'aria-pressed',
      'true',
    )
  }

  // Nothing decided is nothing to save.
  await dialog.getByRole('button', { name: 'Save the decisions' }).click()
  await expect(dialog.getByText('Take or keep at least one of them first.')).toBeVisible()

  await dialog.getByRole('button', { name: 'Take every one' }).click()
  await expect(pages.getByRole('button', { name: 'Take it' })).toHaveAttribute(
    'aria-pressed',
    'true',
  )
  await pages.getByRole('button', { name: 'Keep' }).click()
  await dialog.getByRole('button', { name: 'Save 2 decisions' }).click()
  await expect(toasts(page).getByText('Made 1 change. Kept 1 detail as it was.')).toBeVisible()
  const saved = await book()
  expect([saved.publisher, saved.pages]).toEqual(['Their Press', 100])
})

test('a genre in use is offered once something is typed, and taken whatever its capitals', async ({
  page,
  request,
}) => {
  await addBook(request, { title: 'Genre Giver', genres: ['Solarpunk'] })
  const id = await addBook(request, { title: 'Genre Taker' })
  await page.goto(`/books/${id}/edit`)
  const genres = page.getByRole('textbox', { name: 'Genres' })
  const offered = page.getByRole('group', { name: 'Suggestions' })
  // The genres in use run A to Z, so none is offered before anything is typed.
  await genres.click()
  await expect(offered).toBeHidden()
  await genres.fill('solarp')
  await expect(offered.getByRole('button')).toHaveText(['Solarpunk'])
  await offered.getByRole('button', { name: 'Add Solarpunk' }).click()
  await expect(page.getByRole('button', { name: 'Remove Solarpunk' })).toBeVisible()
  await expect(offered).toBeHidden()
  // Typed again in other capitals, it is the same genre, not a second one.
  await genres.fill('SOLARPUNK')
  await genres.press('Enter')
  await expect(page.getByRole('button', { name: /^Remove / })).toHaveCount(1)
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page).toHaveURL(new RegExp(`/books/${id}$`))
  const book = (await (await request.get(`/api/v1/books/${id}`)).json()) as Book
  expect(book.genres).toEqual(['Solarpunk'])
})

test('a citation copied: the button says so, and the clipboard holds it', async ({
  page,
  request,
  context,
}) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write'])
  const id = await addBook(request, { title: 'A Citation To Copy' })
  await page.goto(`/books/${id}`)
  await page.getByRole('button', { name: 'Copy the citation' }).click()
  await expect(page.getByRole('button', { name: 'Copied' })).toBeVisible()
  expect(await page.evaluate(() => navigator.clipboard.readText())).toContain('A Citation To Copy')
  // A moment later its words are its own again.
  await expect(page.getByRole('button', { name: 'Copy the citation' })).toBeVisible()
})

test('a rating given by a star, moved by an arrow key, and taken back by No rating', async ({
  page,
  request,
}) => {
  const id = await addBook(request, { title: 'Rated Book', readStatus: 'read' })
  const saved = async () =>
    ((await (await request.get(`/api/v1/books/${id}`)).json()) as Book).rating
  await page.goto(`/books/${id}/edit`)
  const rating = page.getByRole('radiogroup', { name: 'Rating' })
  const answer = (name: string) => rating.getByRole('radio', { name, exact: true })
  await expect(answer('No rating')).toBeChecked()
  await answer('3 stars').click()
  await expect(answer('3 stars')).toBeChecked()
  await page.keyboard.press('ArrowRight')
  await expect(answer('4 stars')).toBeFocused()
  await expect(answer('4 stars')).toBeChecked()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page).toHaveURL(new RegExp(`/books/${id}$`))
  expect(await saved()).toBe(4)
  // No rating, pressed by its words, saves none.
  await page.goto(`/books/${id}/edit`)
  await expect(answer('4 stars')).toBeChecked()
  await rating.getByText('No rating').click()
  await expect(answer('No rating')).toBeChecked()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page).toHaveURL(new RegExp(`/books/${id}$`))
  expect(await saved()).toBe(0)
})
