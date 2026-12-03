<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { storeToRefs } from 'pinia'
import { faPlus, faTrash } from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { api } from '@/api/client'
import type { BookRow } from '@/types'
import { emptyCopy } from '@/app/book'
import { confirm, KitButton, KitDataTable, KitPageHeader } from '@jwill89/shared-components-vue'
import type { KitColumn } from '@jwill89/shared-components-vue'
import { below } from '@/app/columns'
import { calendarDate, count } from '@/app/format'
import { useLibrary } from '@/stores/library'
import { useNotice } from '@/composables/useNotice'
import { useSession } from '@/stores/session'
import BookCover from '@/components/BookCover.vue'
import LibraryTabs from '@/components/LibraryTabs.vue'

// The books wanted and not yet had. A visitor sees the list too: it is what to give.
const library = useLibrary()
const { wishlist, loaded } = storeToRefs(library)
const session = useSession()
const notice = useNotice()
onMounted(() => {
  if (!loaded.value) {
    void library.load()
  }
})

const summary = computed(() => {
  const n = wishlist.value.length
  return loaded.value ? `${count(n, 'book')} wanted` : ''
})
const columns = computed<KitColumn<BookRow>[]>(() => [
  { key: 'title', label: 'Book', rowHeader: true },
  {
    key: 'wantedOn',
    label: 'Wanted since',
    hideBelow: below.md,
    text: (r) => calendarDate(r.wantedOn),
  },
  ...(session.isOwner
    ? [
        {
          key: 'actions',
          label: 'Actions',
          hideLabel: true,
          align: 'end',
        } satisfies KitColumn<BookRow>,
      ]
    : []),
])

// Wanted books the house has in another edition (an import's hardcover of the owner's
// paperback): each says so, and they come off the list together, after asking.
const hadAlready = computed(() => wishlist.value.filter((r) => r.hadAs))
async function removeHad() {
  const had = hadAlready.value
  const n = had.length
  const sure = await confirm({
    title: `Remove the ${n === 1 ? 'book' : `${n} books`} you have?`,
    message: `${n === 1 ? 'It is another edition' : 'Each is another edition'} of a book in your library. ${n === 1 ? 'It comes' : 'They come'} off the wishlist and ${n === 1 ? 'is' : 'are'} deleted; the books you have stay as they are.`,
    confirmLabel: n === 1 ? 'Remove it' : `Remove ${n} books`,
    cancelLabel: n === 1 ? 'Keep it' : 'Keep them',
    danger: true,
  })
  if (!sure) {
    return
  }
  let removed = 0
  for (const r of had) {
    const { error } = await api.DELETE('/books/{id}', { params: { path: { id: r.id } } })
    if (error) {
      notice.failed(error)
      break
    }
    removed++
  }
  if (removed) {
    notice.done(`Removed ${count(removed, 'book')} you have`)
  }
  await library.load()
}

// Bought or given: the book gets its first copy, which takes it off the wishlist.
async function gotIt(r: BookRow) {
  const { error } = await api.POST('/books/{id}/copies', {
    params: { path: { id: r.id } },
    body: emptyCopy(''),
  })
  if (error) {
    notice.failed(error)
    return
  }
  notice.done(`${r.title} is in your library now`)
  await library.load()
}
</script>

<template>
  <div class="mx-auto max-w-page">
    <LibraryTabs />
    <KitPageHeader title="Wishlist" :description="summary">
      <template v-if="session.isOwner" #actions>
        <RouterLink v-slot="{ navigate }" to="/add?wishlist=1" custom>
          <KitButton variant="primary" @click="navigate"
            ><template #icon><FontAwesomeIcon :icon="faPlus" /></template>Add a book you
            want</KitButton
          >
        </RouterLink>
        <KitButton v-if="hadAlready.length" variant="quiet" @click="removeHad"
          ><template #icon><FontAwesomeIcon :icon="faTrash" /></template
          >{{
            hadAlready.length === 1
              ? 'Remove the one you have'
              : `Remove the ${hadAlready.length} you have`
          }}</KitButton
        >
      </template>
    </KitPageHeader>

    <KitDataTable
      :rows="wishlist"
      :columns="columns"
      row-key="id"
      label="Wishlist"
      :loading="!loaded"
      empty-title="Nothing wanted yet"
      empty-message="Add a book you want, or put one on the list from a scan."
    >
      <template #cell-title="{ row }">
        <div class="flex items-start gap-3">
          <BookCover :cover="row.cover" :title="row.title" :width="48" />
          <div class="min-w-0">
            <RouterLink :to="`/books/${row.id}`" class="row-link">{{ row.title }}</RouterLink>
            <div class="text-sm font-normal text-ink-muted">{{ row.authors }}</div>
            <p v-if="row.hadAs" class="text-sm font-normal">
              Had already, in
              <RouterLink :to="`/books/${row.hadAs}`" class="text-accent underline"
                >another edition</RouterLink
              >.
            </p>
          </div>
        </div>
      </template>
      <template #cell-actions="{ row }">
        <KitButton :aria-label="`Got it: put ${row.title} in the library`" @click="gotIt(row)"
          >Got it</KitButton
        >
      </template>
    </KitDataTable>
  </div>
</template>
