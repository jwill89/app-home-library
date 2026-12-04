import { api, formData } from '@/api/client'
import type { KitFileKind } from '@jwill89/shared-components-vue'
import type { Document, DocumentInput } from '@/types'
import type { CiteWork } from '@/app/cite'

/** The kinds of file a document takes, for a file field. */
export const documentFileKinds: KitFileKind[] = [
  { type: 'application/pdf', name: 'PDF' },
  { type: 'image/jpeg', name: 'JPEG' },
  { type: 'image/png', name: 'PNG' },
  { type: 'image/webp', name: 'WebP' },
]

/** The most a document's file may be, as the server holds it (`catalog.FileLimit`). */
export const documentFileLimit = 40 * 1024 * 1024

/** The one way a file joins a document: the document comes back with it, its text to be read. */
export function addDocumentFile(id: number, file: Blob, name: string) {
  return api.POST('/documents/{id}/files', { params: { path: { id } }, ...formData(file, name) })
}

// A document's shapes: a blank one, a saved one back into the form, and the work a citation
// is made from.

export function emptyDocument(courseId = 0): DocumentInput {
  return {
    kind: 'other',
    title: '',
    authors: [],
    editors: [],
    container: '',
    volume: '',
    issue: '',
    pages: '',
    published: '',
    publisher: '',
    doi: '',
    url: '',
    courseId,
    abstract: '',
    notes: '',
    subjects: [],
  }
}

export function documentToInput(d: Document): DocumentInput {
  return {
    kind: d.kind,
    title: d.title,
    authors: [...(d.authors ?? [])],
    editors: [...(d.editors ?? [])],
    container: d.container,
    volume: d.volume,
    issue: d.issue,
    pages: d.pages,
    published: d.published,
    publisher: d.publisher,
    doi: d.doi,
    url: d.url,
    courseId: d.courseId,
    abstract: d.abstract,
    notes: d.notes,
    subjects: [...(d.subjects ?? [])],
    updatedAt: d.updatedAt,
  }
}

export function documentCite(d: Document): CiteWork {
  return {
    // A book review is cited as the article it is.
    kind:
      d.kind === 'review'
        ? 'article'
        : d.kind === 'article' || d.kind === 'chapter'
          ? d.kind
          : 'document',
    authors: d.authors ?? [],
    editors: d.editors ?? [],
    title: d.title,
    container: d.container,
    volume: d.volume,
    issue: d.issue,
    pages: d.pages,
    published: d.published,
    publisher: d.publisher,
    doi: d.doi,
    url: d.url,
  }
}
