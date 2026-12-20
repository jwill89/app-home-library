import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import type { BookRow } from '@/types'
import { matching, useLibrary } from '@/stores/library'

const row = (over: Partial<BookRow>): BookRow => ({
  id: 1,
  workId: 1,
  title: '',
  subtitle: '',
  authors: '',
  series: '',
  seriesId: 0,
  hadAs: 0,
  category: 'fiction',
  seriesNumber: '',
  isbn13: '',
  format: '',
  ddc: '',
  lcc: '',
  published: '',
  publisher: '',
  readStatus: 'unread',
  sections: '',
  cover: { id: '', widths: [], color: '' },
  wantedOn: '',
  copies: 1,
  barcode: '',
  addedAt: '',
  subjects: [],
  genres: '',
  credits: '',
  callNumber: [],
  shelfKey: '',
  authorSort: '',
  heightMm: 0,
  thicknessMm: 0,
  sizeEstimated: false,
  ...over,
})

describe('library search', () => {
  it('finds a book by its subjects, genres, translators, and class', () => {
    const odyssey = row({
      title: 'The Odyssey',
      authors: 'Homer',
      credits: 'Emily Wilson',
      subjects: ['Epic poetry, Greek', 'Odysseus (Greek mythology) -- Poetry'],
      genres: 'Classics',
      lcc: 'PA4025.A5',
    })
    for (const q of ['epic greek', 'mythology', 'wilson', 'classics', 'pa4025', 'homer odyssey']) {
      expect(matching(q)(odyssey), q).toBe(true)
    }
    expect(matching('romance')(odyssey)).toBe(false)
  })
})

describe('the books in the house', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('leaves out a book whose copies have all gone, which the list keeps', () => {
    const library = useLibrary()
    library.rows = [
      row({ id: 1, title: 'Here' }),
      row({ id: 2, title: 'Given away', copies: 0 }),
      row({ id: 3, title: 'Wanted', copies: 0, wantedOn: '2026-12-01' }),
    ]
    expect(library.here.map((b) => b.title)).toEqual(['Here'])
    expect(library.filtered.map((b) => b.title)).toEqual(['Here', 'Given away'])
  })
})
