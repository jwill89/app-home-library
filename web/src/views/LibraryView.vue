<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { storeToRefs } from 'pinia'
import {
  KitAlert,
  KitButton,
  KitDataTable,
  KitErrorState,
  KitPageHeader,
  KitPagePanel,
  KitTextField,
} from '@jwill89/shared-components-vue'
import type { KitColumn } from '@jwill89/shared-components-vue'
import Select from 'primevue/select'
import {
  faListCheck,
  faShelves,
  faMagnifyingGlass,
  faPlus,
  faTags,
} from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { api } from '@/api/client'
import type { BookRow } from '@/types'
import { categories, formats, readStatuses } from '@/constants'
import { below } from '@/app/columns'
import { count, day, formatLabel, seriesLine } from '@/app/format'
import { useFeed } from '@/composables/useFeed'
import { ALL, useLibrary } from '@/stores/library'
import { useQueue } from '@/composables/useQueue'
import { useSession } from '@/stores/session'
import BookCover from '@/components/BookCover.vue'
import LibraryTabs from '@/components/LibraryTabs.vue'
import QueueProgress from '@/components/QueueProgress.vue'
import ReadStatusChoice from '@/components/ReadStatusChoice.vue'

const library = useLibrary()
const {
  filtered,
  books,
  search,
  section,
  status,
  format,
  category,
  page,
  pageSize,
  sort,
  sections,
  loaded,
  offlineSince,
  failed,
} = storeToRefs(library)
const session = useSession()
// While the background lookup works through an import, the list follows it.
// The list keeps up with the lookup's books by itself, from the change feed.
const { queue, progress } = useQueue(undefined, session.isOwner)

// Full sheets of labels waiting, which the Labels button says, so the owner knows to print.
const readySheets = ref(0)
async function loadSheets() {
  const { data } = await api.GET('/label-sheets')
  readySheets.value = (data?.sheets ?? []).reduce(
    (n, s) => n + (s.enabled ? Math.floor(s.waiting / s.perSheet) : 0),
    0,
  )
}
useFeed(['label'], loadSheets)
onMounted(() => {
  if (!loaded.value) {
    void library.load()
  }
  if (session.isOwner) {
    void loadSheets()
  }
})

const summary = computed(() => {
  const n = books.value.length
  const reading = books.value.filter((r) => r.readStatus === 'reading').length
  const parts = [count(n, 'book')]
  if (reading) {
    parts.push(`${reading} being read`)
  }
  return parts.join(' · ')
})

const sectionOptions = computed(() => [
  { value: ALL, label: 'Every section' },
  ...sections.value.map((s) => ({ value: s, label: s })),
])
const statusOptions = [{ value: ALL, label: 'Any status' }, ...readStatuses]
const formatOptions = [{ value: ALL, label: 'Any format' }, ...formats.filter((f) => f.value)]

// Every category a book here is in, with how many, and the one chosen though it has none now.
const categoryTabs = computed(() => {
  const counts = new Map<string, number>()
  for (const r of books.value) {
    counts.set(r.category, (counts.get(r.category) ?? 0) + 1)
  }
  return [
    { value: ALL, label: 'All', count: books.value.length },
    ...categories
      .filter((c) => counts.has(c.value) || category.value === c.value)
      .map((c) => ({ value: c.value, label: c.plural, count: counts.get(c.value) ?? 0 })),
  ]
})

// On a phone a row holds the cover, the title with its author under it, and the status; the
// rest come back as the table widens.
const columns = computed<KitColumn<BookRow>[]>(() => [
  { key: 'cover', label: 'Cover', hideLabel: true, width: '4rem' },
  { key: 'title', label: 'Title', sortable: true, rowHeader: true },
  { key: 'authors', label: 'Author', sortable: true, hideBelow: below.md },
  {
    key: 'format',
    label: 'Format',
    sortable: true,
    hideBelow: below.lg,
    text: (r) => (r.format ? formatLabel(r.format) : ''),
  },
  { key: 'ddc', label: 'Dewey', sortable: true, hideBelow: below.md },
  {
    key: 'readStatus',
    label: 'Status',
    sortable: true,
    hideBelow: session.isOwner ? undefined : below.sm,
  },
  ...(sections.value.length
    ? [
        {
          key: 'sections',
          label: 'Section',
          sortable: true,
          hideBelow: below.xl,
        } satisfies KitColumn<BookRow>,
      ]
    : []),
])

// A list with nothing in it says why: nothing matches, or nothing has been added yet.
const empty = computed(() =>
  books.value.length
    ? { title: 'Nothing matches', message: 'Clear the search or a filter.' }
    : session.isOwner
      ? { title: 'No books yet', message: 'Add one, or import from Bookshelf.' }
      : { title: 'No books here yet', message: undefined },
)
</script>

<template>
  <div class="mx-auto max-w-page">
    <LibraryTabs />
    <KitPageHeader title="Library" :description="loaded ? summary : ''">
      <template #actions>
        <RouterLink v-if="session.isOwner" v-slot="{ navigate }" to="/shelves" custom>
          <KitButton @click="navigate"
            ><template #icon><FontAwesomeIcon :icon="faShelves" /></template>Shelves</KitButton
          >
        </RouterLink>
        <RouterLink v-if="session.isOwner" v-slot="{ navigate }" to="/gaps" custom>
          <KitButton @click="navigate"
            ><template #icon><FontAwesomeIcon :icon="faListCheck" /></template>Missing
            details</KitButton
          >
        </RouterLink>
        <RouterLink v-if="session.isOwner" v-slot="{ navigate }" to="/labels" custom>
          <KitButton @click="navigate"
            ><template #icon><FontAwesomeIcon :icon="faTags" /></template>Labels<template
              v-if="readySheets"
            >
              ({{ count(readySheets, 'sheet') }} ready)</template
            ></KitButton
          >
        </RouterLink>
        <RouterLink v-if="session.isOwner" v-slot="{ navigate }" to="/add" custom>
          <KitButton variant="primary" @click="navigate"
            ><template #icon><FontAwesomeIcon :icon="faPlus" /></template>Add a book</KitButton
          >
        </RouterLink>
      </template>
    </KitPageHeader>

    <KitErrorState
      v-if="failed"
      title="Couldn't load the library"
      :message="failed"
      class="mb-4"
      @retry="library.load()"
    />

    <KitAlert v-if="offlineSince" tone="warning" title="No connection" class="mb-4" live>
      This is the list as this device kept it {{ day(offlineSince) }}.
    </KitAlert>

    <KitPagePanel v-if="queue.pending > 0" class="mb-4">
      <QueueProgress v-bind="queue" :progress="progress" />
    </KitPagePanel>

    <!-- One list of books, by kind: each category the library has, with how many. -->
    <div role="group" aria-label="Category" class="mb-4 flex flex-wrap gap-2">
      <KitButton
        v-for="c in categoryTabs"
        :key="c.value"
        variant="plain"
        :pressed="category === c.value"
        @click="category = c.value"
        >{{ c.label }} <span class="tabular">{{ c.count }}</span></KitButton
      >
    </div>

    <div class="mb-4 grid gap-2 md:grid-cols-[1fr_auto_auto_auto]">
      <KitTextField
        v-model="search"
        type="search"
        placeholder="Title, author, subject, series, ISBN, Dewey, barcode"
        aria-label="Search the library"
        ><template #before><FontAwesomeIcon :icon="faMagnifyingGlass" /></template
      ></KitTextField>
      <!-- Sections are the owner's to make; with none, there is nothing to filter by. -->
      <Select
        v-if="sections.length"
        v-model="section"
        :options="sectionOptions"
        option-label="label"
        option-value="value"
        aria-label="Section"
      />
      <Select
        v-model="status"
        :options="statusOptions"
        option-label="label"
        option-value="value"
        aria-label="Reading status"
      />
      <Select
        v-model="format"
        :options="formatOptions"
        option-label="label"
        option-value="value"
        aria-label="Format"
      />
    </div>

    <KitDataTable
      v-model:page="page"
      v-model:page-size="pageSize"
      v-model:sort="sort"
      class="library @container"
      :rows="filtered"
      :columns="columns"
      row-key="id"
      label="Books"
      :page-sizes="[25, 50, 100, 250]"
      pages-above
      clearable-sort
      :loading="!loaded"
      :empty-title="empty.title"
      :empty-message="empty.message"
    >
      <template #cell-cover="{ row }">
        <BookCover :cover="row.cover" :title="row.title" :width="48" />
      </template>
      <template #cell-title="{ row }">
        <RouterLink :to="`/books/${row.id}`" class="row-link">{{ row.title }}</RouterLink>
        <div v-if="row.subtitle" class="text-sm font-normal text-ink-muted">
          {{ row.subtitle }}
        </div>
        <div class="text-sm font-normal text-ink-muted @table-md:hidden">{{ row.authors }}</div>
        <div v-if="row.series" class="text-sm font-normal text-ink-muted">
          {{ seriesLine(row.series, row.seriesNumber) }}
        </div>
      </template>
      <template #cell-ddc="{ row }">
        <span class="font-mono tabular">{{ row.ddc }}</span>
      </template>
      <template #cell-readStatus="{ row }">
        <ReadStatusChoice :book="row" />
      </template>
    </KitDataTable>
  </div>
</template>

<style scoped>
/* On a phone a row holds a cover, the title, and the status: closer cells fit all three. */
@media (width < 40rem) {
  .library :deep(th),
  .library :deep(td) {
    padding-inline: 0.5rem;
  }
}
</style>
