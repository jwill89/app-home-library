<script setup lang="ts">
import { computed, onMounted, ref, useId } from 'vue'
import {
  KitDataTable,
  KitFormField,
  KitPageHeader,
  KitPagePanel,
} from '@jwill89/shared-components-vue'
import type { KitColumn } from '@jwill89/shared-components-vue'
import { storeToRefs } from 'pinia'
import Select from 'primevue/select'
import { api } from '@/api/client'
import type { BookRow, FinishedRead, ReadingStats, ReadingYear } from '@/types'
import { calendarDate, count } from '@/app/format'
import { below } from '@/app/columns'
import { useLibrary } from '@/stores/library'
import { useNotice } from '@/composables/useNotice'
import BookCover from '@/components/BookCover.vue'
import LibraryTabs from '@/components/LibraryTabs.vue'

// What is being read, and what has been: the books and pages finished each year, a book read
// twice counted twice.
const library = useLibrary()
const { books, loaded: listLoaded } = storeToRefs(library)
const notice = useNotice()
const id = useId()

const stats = ref<ReadingStats | null>(null)
onMounted(async () => {
  if (!listLoaded.value) {
    void library.load()
  }
  const { data, error } = await api.GET('/reading')
  if (error) {
    notice.failed(error)
    return
  }
  stats.value = data
  year.value = data.years?.[0]?.year ?? ''
})

const now = computed(() => books.value.filter((r) => r.readStatus === 'reading'))
const year = ref('')
const years = computed(() =>
  (stats.value?.years ?? []).map((y) => ({ value: y.year, label: y.year })),
)
const inYear = computed(() =>
  (stats.value?.finished ?? []).filter((f) => f.finishedOn.startsWith(year.value)),
)
const summary = computed(() => {
  const y = stats.value?.years?.[0]
  return y ? `${count(y.books, 'book')} finished in ${y.year}` : ''
})

const nowColumns: KitColumn<BookRow>[] = [{ key: 'title', label: 'Book', rowHeader: true }]
const yearColumns: KitColumn<ReadingYear>[] = [
  { key: 'year', label: 'Year', rowHeader: true },
  { key: 'books', label: 'Books' },
  { key: 'pages', label: 'Pages', text: (y) => y.pages.toLocaleString() },
]
const readColumns: KitColumn<FinishedRead>[] = [
  { key: 'title', label: 'Book', rowHeader: true },
  { key: 'finishedOn', label: 'Finished', text: (r) => calendarDate(r.finishedOn) },
  {
    key: 'pages',
    label: 'Pages',
    hideBelow: below.sm,
    text: (r) => (r.pages ? String(r.pages) : ''),
  },
]
</script>

<template>
  <div class="mx-auto max-w-page">
    <LibraryTabs />
    <KitPageHeader title="Reading" :description="summary" />

    <div class="flex flex-col gap-6">
      <KitPagePanel title="Reading now">
        <KitDataTable
          :rows="now"
          :columns="nowColumns"
          row-key="id"
          label="Reading now"
          :loading="!listLoaded"
          empty-title="Nothing is being read"
        >
          <template #cell-title="{ row: b }">
            <div class="flex items-start gap-3">
              <BookCover :cover="b.cover" :title="b.title" :width="48" />
              <div class="min-w-0">
                <RouterLink :to="`/books/${b.id}`" class="row-link">{{ b.title }}</RouterLink>
                <div class="text-sm font-normal text-ink-muted">{{ b.authors }}</div>
              </div>
            </div>
          </template>
        </KitDataTable>
      </KitPagePanel>

      <KitPagePanel title="Each year">
        <KitDataTable
          :rows="stats?.years ?? []"
          :columns="yearColumns"
          row-key="year"
          label="Each year"
          :loading="!stats"
          empty-title="No book has been finished yet"
        />
      </KitPagePanel>

      <KitPagePanel v-if="years.length" title="Finished">
        <KitFormField :id="`${id}-year`" v-slot="field" label="Year" class="mb-4 max-w-xs" group>
          <Select
            v-model="year"
            :input-id="field.id"
            :aria-labelledby="field.labelledBy"
            :options="years"
            option-label="label"
            option-value="value"
          />
        </KitFormField>
        <KitDataTable
          :rows="inYear"
          :columns="readColumns"
          :row-key="(r: FinishedRead) => `${r.bookId}-${r.finishedOn}`"
          :label="`Finished in ${year}`"
        >
          <template #cell-title="{ row: r }">
            <RouterLink :to="`/books/${r.bookId}`" class="row-link">{{ r.title }}</RouterLink>
          </template>
        </KitDataTable>
      </KitPagePanel>
    </div>
  </div>
</template>
