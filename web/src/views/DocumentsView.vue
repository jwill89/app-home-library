<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import {
  KitButton,
  KitDataTable,
  KitPageHeader,
  KitTextField,
} from '@jwill89/shared-components-vue'
import type { KitColumn, KitSort } from '@jwill89/shared-components-vue'
import {
  faArrowsRotate,
  faMagnifyingGlass,
  faPlus,
} from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { api } from '@/api/client'
import type { DocumentRow, DocumentSuggestions } from '@/types'
import { useFeed } from '@/composables/useFeed'
import { below } from '@/app/columns'
import { count, documentKindLabel } from '@/app/format'
import { useNotice } from '@/composables/useNotice'
import { useSession } from '@/stores/session'
import LibraryTabs from '@/components/LibraryTabs.vue'
import SuggestedChanges from '@/components/SuggestedChanges.vue'

const notice = useNotice()
const session = useSession()

const rows = ref<DocumentRow[]>([])
const loaded = ref(false)
const search = ref('')
const searched = ref('')

// The words inside the files live on the server, so a search asks it, a moment after typing
// stops.
let timer: ReturnType<typeof setTimeout> | undefined
async function load() {
  const q = search.value.trim()
  const { data, error } = await api.GET('/documents', { params: { query: q ? { q } : {} } })
  if (error) {
    notice.failed(error)
    return
  }
  rows.value = data.documents ?? []
  searched.value = q
  loaded.value = true
}
onMounted(load)
// A paper added, changed, or read by the text service shows in the list and its search.
useFeed(['document'], () => load())
watch(search, () => {
  clearTimeout(timer)
  timer = setTimeout(() => void load(), 300)
})

// The list sorts by any column; by title until the owner chooses another. A search's answers
// come best match first, until a column is chosen, from their first page.
const sort = ref<KitSort | null>({ key: 'title', direction: 'ascending' })
const page = ref(1)
watch(searched, (now, before) => {
  page.value = 1
  if (now && !before) {
    sort.value = null
  } else if (!now && sort.value === null) {
    sort.value = { key: 'title', direction: 'ascending' }
  }
})
// The words the Kind and Year columns sort by, beside each row.
const shown = computed(() =>
  rows.value.map((r) => ({
    ...r,
    kindLabel: documentKindLabel(r.kind),
    year: r.published.slice(0, 4),
  })),
)
type Row = (typeof shown.value)[number]

const columns = computed<KitColumn<Row>[]>(() => [
  { key: 'title', label: 'Paper', sortable: true, rowHeader: true },
  { key: 'kindLabel', label: 'Kind', sortable: true, hideBelow: below.md },
  {
    key: 'year',
    label: 'Year',
    sortable: true,
    hideBelow: below.md,
    sortValue: (r) => r.published,
  },
  ...(session.isOwner
    ? [
        {
          key: 'course',
          label: 'Course',
          sortable: true,
          hideBelow: below.lg,
        } satisfies KitColumn<Row>,
      ]
    : []),
  { key: 'files', label: 'Files', sortable: true, hideBelow: below.sm, sortValue: (r) => r.files },
])

// A list with nothing in it says why: nothing has the words searched, or nothing is here yet.
const empty = computed(() =>
  searched.value
    ? { title: 'Nothing has those words', message: 'Try fewer, or other ones.' }
    : session.isOwner
      ? {
          title: 'No papers yet',
          message: 'Add an article, a handout, or a syllabus, with a PDF or photos of its pages.',
        }
      : { title: 'No papers are shared here', message: undefined },
)

// Every paper with a DOI asked about again, one after another: blanks filled, and what
// Crossref gives otherwise offered together at the end.
const looking = ref(false)
const stopping = ref(false)
const progress = ref('')
const suggestions = ref<DocumentSuggestions[]>([])
const suggesting = ref(false)
const lookable = computed(() => rows.value.filter((r) => r.doi))
async function lookUpAll() {
  const list = lookable.value
  looking.value = true
  stopping.value = false
  const found: DocumentSuggestions[] = []
  const failed: string[] = []
  let asked = 0
  for (const d of list) {
    // eslint-disable-next-line @typescript-eslint/no-unnecessary-condition -- the Stop button sets it during the await below
    if (stopping.value) {
      break
    }
    progress.value = `Looking up ${asked + 1} of ${list.length}: ${d.title}`
    const { data, error } = await api.POST('/documents/{id}/refresh', {
      params: { path: { id: d.id } },
    })
    asked++
    if (error) {
      failed.push(d.title)
    } else if (data.fields?.length) {
      found.push(data)
    }
  }
  looking.value = false
  const said = [
    `Looked up ${count(asked, 'paper')}${asked < list.length ? ` of ${list.length}` : ''}.`,
    found.length
      ? `${count(found.length, 'has', 'have')} details Crossref gives otherwise.`
      : 'Blanks are filled where Crossref knew more; nothing else differs.',
    failed.length ? `Crossref did not answer for ${failed.join(', ')}: try again later.` : '',
  ]
  progress.value = said.filter(Boolean).join(' ')
  if (found.length) {
    suggestions.value = found
    suggesting.value = true
  }
}

const summary = computed(() => {
  if (!loaded.value) {
    return ''
  }
  const n = rows.value.length
  if (searched.value) {
    return `${count(n, 'paper has', 'papers have')} “${searched.value}”`
  }
  return count(n, 'paper')
})

/** A snippet's text, with the matches the server marked between \x02 and \x03. */
function marked(snippet: string): { text: string; match: boolean }[] {
  return snippet
    .split(/(\u0002[^\u0003]*\u0003)/)
    .filter(Boolean)
    .map((part) =>
      part.startsWith('\u0002')
        ? { text: part.slice(1, -1), match: true }
        : { text: part, match: false },
    )
}

const byline = (r: DocumentRow) =>
  [(r.authors ?? []).join(', '), r.container, r.published.slice(0, 4)].filter(Boolean).join(' · ')
</script>

<template>
  <div class="mx-auto max-w-page">
    <LibraryTabs />
    <KitPageHeader title="Papers" :description="summary">
      <template v-if="session.isOwner" #actions>
        <RouterLink v-slot="{ navigate }" to="/papers/new" custom>
          <KitButton variant="primary" @click="navigate"
            ><template #icon><FontAwesomeIcon :icon="faPlus" /></template>Add a paper</KitButton
          >
        </RouterLink>
        <KitButton v-if="!looking && lookable.length" @click="lookUpAll"
          ><template #icon><FontAwesomeIcon :icon="faArrowsRotate" /></template>Look them up
          again</KitButton
        >
        <KitButton v-if="looking" :disabled="stopping" @click="stopping = true"
          >Stop looking up</KitButton
        >
      </template>
    </KitPageHeader>

    <p v-if="progress" role="status" class="prose-text mb-4">{{ progress }}</p>

    <KitTextField
      v-model="search"
      type="search"
      :placeholder="
        session.isOwner
          ? 'Title, author, journal, notes, or words in the files'
          : 'Title, author, journal, subject, or abstract'
      "
      class="mb-4"
      aria-label="Search the papers"
      ><template #before><FontAwesomeIcon :icon="faMagnifyingGlass" /></template
    ></KitTextField>

    <KitDataTable
      v-model:sort="sort"
      v-model:page="page"
      class="@container"
      :rows="shown"
      :columns="columns"
      row-key="id"
      label="Papers"
      :page-size="50"
      pages-above
      clearable-sort
      :loading="!loaded"
      :empty-title="empty.title"
      :empty-message="empty.message"
    >
      <template #cell-title="{ row }">
        <RouterLink :to="`/papers/${row.id}`" class="row-link">{{ row.title }}</RouterLink>
        <div v-if="byline(row)" class="text-sm font-normal text-ink-muted">{{ byline(row) }}</div>
        <div class="text-sm font-normal text-ink-muted @table-md:hidden">{{ row.kindLabel }}</div>
        <p v-if="row.snippet" class="snippet mt-1 text-sm font-normal">
          <template v-for="(part, i) in marked(row.snippet)" :key="i"
            ><mark v-if="part.match">{{ part.text }}</mark
            ><template v-else>{{ part.text }}</template></template
          >
        </p>
      </template>
      <template #cell-year="{ row }">
        <span class="tabular">{{ row.year }}</span>
      </template>
      <template #cell-files="{ row }">
        <span class="tabular">{{ row.files }}</span>
        <div v-if="row.reading" class="text-sm text-ink-muted">{{ row.reading }} being read</div>
      </template>
    </KitDataTable>

    <SuggestedChanges
      v-if="session.isOwner"
      v-model:visible="suggesting"
      :papers="suggestions"
      @saved-papers="load()"
    />
  </div>
</template>

<style scoped>
.snippet {
  max-width: 70ch;
  line-height: 1.5;
}

/* A match is marked by weight and an underline, in the panel's own colors. */
.snippet mark {
  background: none;
  color: inherit;
  font-weight: 700;
  text-decoration: underline;
  text-underline-offset: 0.15em;
}
</style>
