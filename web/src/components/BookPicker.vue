<script setup lang="ts">
import { computed, nextTick, onMounted, ref, useId, watch } from 'vue'
import {
  KitAlert,
  KitButton,
  KitCombobox,
  KitFormField,
  KitSelect,
} from '@jwill89/shared-components-vue'
import { faBarcodeRead } from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { api } from '@/api/client'
import type { Book, BookRow } from '@/types'
import { scanNote, type ScanNote } from '@/app/barcodes'
import { matching, useLibrary } from '@/stores/library'
import { messageOf } from '@/app/problem'
import { useNotice } from '@/composables/useNotice'
import { copyLabel } from '@/app/format'
import BarcodeScanner from './BarcodeScanner.vue'
import BookCover from './BookCover.vue'

// The one way to choose a book from the library, and then which of its copies: the search
// is the library list's own, and a scan of a copy's label or the book's ISBN chooses too.
// Choosing the book itself, as a share link does, says each one chosen and empties the box
// for the next.
const props = defineProps<{
  /** Only copies on the shelf can be chosen, as for a loan. */
  onShelf?: boolean
  /** The book itself is chosen, a wanted one among them, and no copy of it. */
  whole?: boolean
  label?: string
  hint?: string
  /** Whether the form was sent without a copy chosen, which the picker says where it lacks. */
  missing?: boolean
}>()
const emit = defineEmits<{ chosen: [book: BookRow] }>()
const copyId = defineModel<number>({ default: 0 })
const library = useLibrary()
const notice = useNotice()
const id = useId()

onMounted(() => {
  if (!library.loaded) {
    void library.load()
  }
})

// The book chosen, by its id, from the books that match what is typed.
const picked = ref<number | null>(null)
const matches = ref<BookRow[]>([])
const typed = ref('')
const options = computed(() =>
  matches.value.map((r) => ({ value: r.id, label: r.title, cover: r.cover, authors: r.authors })),
)
function search(query: string) {
  typed.value = query
  // Books in the house: a wanted one has no copy to lend or put on a course. A whole book may
  // be wanted too, but not one whose copies have all gone.
  const among = props.whole ? library.rows.filter((r) => r.copies > 0 || r.wantedOn) : library.books
  matches.value = among.filter(matching(query)).slice(0, 8)
}

const book = ref<Book | null>(null)
// The copies in the house: one that has gone can be neither lent nor put on a course.
const copies = computed(() =>
  (book.value?.copies ?? [])
    .filter((c) => !c.goneAs)
    .map((c) => ({
      value: c.id,
      label: copyLabel(c),
      disabled: props.onShelf && c.onLoan,
    })),
)

// The copy a scanned label named, chosen once its book has loaded.
const wanted = ref(0)

watch(picked, async (bookId) => {
  copyId.value = 0
  book.value = null
  const v = library.rows.find((r) => r.id === bookId)
  if (!v) {
    return
  }
  if (props.whole) {
    emit('chosen', v)
    // Emptied once the box has taken the choice: emptied at once, it never sees a change.
    void nextTick(() => (picked.value = null))
    return
  }
  const { data, error } = await api.GET('/books/{id}', { params: { path: { id: v.id } } })
  if (error) {
    notice.failed(error)
    return
  }
  book.value = data
  const free = copies.value.filter((c) => !c.disabled)
  const scannedCopy = free.find((c) => c.value === wanted.value)
  if (scannedCopy) {
    copyId.value = scannedCopy.value
  } else if (free.length === 1 && free[0]) {
    copyId.value = free[0].value
  }
})

const note = computed(() => {
  if (!book.value) {
    return ''
  }
  if (!copies.value.length) {
    return 'This book has no copy on record. Add one on its page first.'
  }
  if (copies.value.every((c) => c.disabled)) {
    return 'Every copy of this book is out on loan.'
  }
  const scannedCopy = copies.value.find((c) => c.value === wanted.value)
  if (scannedCopy?.disabled) {
    return `The copy you scanned is out: ${scannedCopy.label}.`
  }
  return ''
})

const bookError = computed(() => {
  if (!props.missing || copyId.value) {
    return ''
  }
  if (!book.value) {
    return 'Choose a book.'
  }
  return copies.value.some((c) => !c.disabled) ? '' : 'Choose a book with a copy to hand.'
})
const copyError = computed(() =>
  props.missing && !copyId.value && copies.value.some((c) => !c.disabled)
    ? 'Choose which copy.'
    : '',
)

const scanning = ref(false)
const said = ref<ScanNote | null>(null)
async function scanned(code: string) {
  const { data, error } = await api.GET('/codes/{code}', { params: { path: { code } } })
  if (error) {
    return (said.value = scanNote(messageOf(error), 'bad'))
  }
  if (!data.bookId) {
    const why = data.message || 'That book is not in your library.'
    return (said.value = scanNote(why, 'bad'))
  }
  if (!library.loaded) {
    await library.load()
  }
  const row = library.rows.find((r) => r.id === data.bookId)
  if (!row) {
    return (said.value = scanNote('That book is not in your library.', 'bad'))
  }
  wanted.value = data.kind === 'copy' ? data.copyId : 0
  // Among the matches, so the box can name it.
  matches.value = [row]
  picked.value = row.id
  scanning.value = false
  said.value = null
}
</script>

<template>
  <div class="flex flex-col gap-4">
    <KitFormField
      :id="`${id}-book`"
      v-slot="field"
      :label="label ?? 'Book'"
      :hint="hint ?? 'Type a title, an author, a series, an ISBN, or a barcode.'"
      :error="bookError"
      :required="!whole"
    >
      <KitCombobox
        v-model="picked"
        v-bind="field"
        :options="options"
        search
        :empty-text="typed.trim() ? 'No book in your library matches.' : 'Type to find a book.'"
        @search="search"
        @update:model-value="wanted = 0"
      >
        <template #option="{ option }">
          <span class="flex items-center gap-3">
            <BookCover :cover="option.cover" :title="option.label" :width="48" />
            <span class="min-w-0">
              <span class="block">{{ option.label }}</span>
              <span class="block text-sm text-ink-muted">{{ option.authors }}</span>
            </span>
          </span>
        </template>
      </KitCombobox>
    </KitFormField>
    <div>
      <KitButton @click="scanning = !scanning"
        ><template #icon><FontAwesomeIcon :icon="faBarcodeRead" /></template
        >{{ scanning ? 'Stop scanning' : 'Scan its label or ISBN' }}</KitButton
      >
    </div>
    <BarcodeScanner v-if="scanning" :note="said" @code="scanned" />
    <KitFormField
      v-if="copies.length > 1"
      :id="`${id}-copy`"
      v-slot="field"
      label="Copy"
      :error="copyError"
      required
    >
      <KitSelect v-model="copyId" v-bind="field" :options="copies" placeholder="Choose a copy" />
    </KitFormField>
    <KitAlert v-if="note" tone="warning" live>{{ note }}</KitAlert>
  </div>
</template>
