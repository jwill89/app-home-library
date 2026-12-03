import { expect, type APIRequestContext, type Page } from '@playwright/test'
import type { BookInput } from '../src/types'
import { emptyBook, emptyCopy } from '../src/app/book'

/**
 * The toasts on screen. A toast is found in here, never by its words or the alert role alone:
 * while it shows, Reka keeps its words in an alert of its own beside it, for screen readers.
 */
export function toasts(page: Page) {
  return page.getByRole('region', { name: /^Notifications/ })
}

/** Adds a book through the API, as the owner, for a test to work on; it returns the book. */
export async function addBook(
  request: APIRequestContext,
  book: Partial<BookInput>,
  wanted = false,
): Promise<number> {
  const res = await request.post('/api/v1/books', {
    data: {
      book: { ...emptyBook(), contributors: [], ...book },
      copy: emptyCopy(),
      coverUrl: '',
      wanted,
    },
  })
  expect(res.status(), await res.text()).toBe(201)
  return ((await res.json()) as { id: number }).id
}
