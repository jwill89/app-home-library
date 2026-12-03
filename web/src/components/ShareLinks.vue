<script setup lang="ts">
import { computed, nextTick, onMounted, ref, useId, watch } from 'vue'
import SelectButton from 'primevue/selectbutton'
import ToggleSwitch from 'primevue/toggleswitch'
import {
  faCopy,
  faLink,
  faPen,
  faShareNodes,
} from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { api } from '@/api/client'
import type { BookRow, Course, DocumentRow, ShareLink, ShareScope } from '@/types'
import {
  KitAlert,
  KitButton,
  KitCombobox,
  KitDataTable,
  KitDialog,
  KitFormField,
  KitPagePanel,
  KitTextField,
  confirm,
} from '@jwill89/shared-components-vue'
import type { KitColumn } from '@jwill89/shared-components-vue'
import { below } from '@/app/columns'
import { addDays, count, courseLabel, day, endOf, lastDay, listed, today } from '@/app/format'
import { categories } from '@/constants'
import { useLibrary } from '@/stores/library'
import { useMissing } from '@/composables/useMissing'
import { useNotice } from '@/composables/useNotice'
import { useStaleSave } from '@/composables/useStaleSave'
import { copyText } from '@/app/clipboard'
import BookPicker from './BookPicker.vue'
import PaperPicker from './PaperPicker.vue'

const notice = useNotice()
const stale = useStaleSave()
const library = useLibrary()
const id = useId()
const shares = ref<ShareLink[]>([])

async function load() {
  const { data, error } = await api.GET('/shares')
  if (error) {
    notice.failed(error)
    return
  }
  shares.value = data.shares ?? []
}
onMounted(load)

// What a link shows, in a line for the list: its books, then its papers.
function shows(s: ShareScope): string {
  const n = (ids: number[] | null) => (ids ?? []).length
  let books = 'No books'
  if (s.books !== 'none') {
    const some = [
      ...(s.categories ?? []).map((c) => categories.find((k) => k.value === c)?.plural ?? c),
      ...(n(s.bookIds) ? [count(n(s.bookIds), 'book')] : []),
    ].map((p) => p.toLowerCase())
    books = s.books === 'all' ? 'every book' : listed(some)
    books =
      books.charAt(0).toUpperCase() + books.slice(1) + (s.wishlist ? ', with the wishlist' : '')
  }
  const papers =
    s.papers === 'none'
      ? 'no papers'
      : s.papers === 'all'
        ? 'every paper'
        : listed([
            ...(n(s.courseIds) ? [`the papers of ${count(n(s.courseIds), 'course')}`] : []),
            ...(n(s.paperIds) ? [count(n(s.paperIds), 'paper')] : []),
          ])
  return `${books}; ${papers}`
}

// The dialog makes a link, then shows it the one time it can be shown; or it changes a link,
// whose address stays as it was.
const open = ref(false)
const editing = ref<ShareLink | null>(null)
const name = ref('')
const until = ref('')
const scope = ref<ShareScope>(fresh())
const busy = ref(false)
const made = ref<{ name: string; url: string } | null>(null)
const canShare = typeof navigator.share === 'function'
const tomorrow = computed(() => addDays(today(), 1))

function fresh(): ShareScope {
  return {
    books: 'all',
    categories: [],
    bookIds: [],
    wishlist: true,
    papers: 'none',
    courseIds: [],
    paperIds: [],
  }
}

// The books, courses, and papers a link can choose among, named as the owner knows them.
const courses = ref<Course[]>([])
const papers = ref<DocumentRow[]>([])
let choicesLoaded = false
async function loadChoices() {
  if (!library.loaded) {
    void library.load()
  }
  if (choicesLoaded) {
    return
  }
  const [c, d] = await Promise.all([api.GET('/courses'), api.GET('/documents')])
  if (c.error) {
    notice.failed(c.error)
    return
  }
  if (d.error) {
    notice.failed(d.error)
    return
  }
  courses.value = c.data.courses ?? []
  papers.value = d.data.documents ?? []
  choicesLoaded = true
}

function start() {
  editing.value = null
  name.value = ''
  until.value = ''
  scope.value = fresh()
  made.value = null
  missing.clear()
  open.value = true
  void loadChoices()
}

function change(s: ShareLink) {
  editing.value = s
  name.value = s.name
  // The day the link works through, which endOf turns back into its end.
  until.value = s.expiresAt ? today(new Date(new Date(s.expiresAt).getTime() - 1)) : ''
  const sc = s.scope
  scope.value = {
    ...sc,
    categories: [...(sc.categories ?? [])],
    bookIds: [...(sc.bookIds ?? [])],
    courseIds: [...(sc.courseIds ?? [])],
    paperIds: [...(sc.paperIds ?? [])],
  }
  made.value = null
  missing.clear()
  open.value = true
  void loadChoices()
}

const bookModes = [
  { value: 'all', label: 'Every book' },
  { value: 'some', label: 'Some' },
  { value: 'none', label: 'None' },
]
const paperModes = [
  { value: 'all', label: 'Every paper' },
  { value: 'some', label: 'Some' },
  { value: 'none', label: 'None' },
]
const categoryOptions = categories.map((c) => ({ value: c.value, label: c.plural }))

const chosenBooks = computed(() =>
  (scope.value.bookIds ?? []).map(
    (b) => library.rows.find((r) => r.id === b) ?? { id: b, title: 'A book no longer here' },
  ),
)
function addBook(b: BookRow) {
  const ids = scope.value.bookIds ?? []
  if (!ids.includes(b.id)) {
    scope.value.bookIds = [...ids, b.id]
  }
}
function removeBook(b: number) {
  scope.value.bookIds = (scope.value.bookIds ?? []).filter((x) => x !== b)
}
const bookColumns: KitColumn<(typeof chosenBooks.value)[number]>[] = [
  { key: 'title', label: 'Books chosen', rowHeader: true },
  { key: 'actions', label: 'Remove', hideLabel: true, align: 'end' },
]

// The papers a link shows, a course's whole and one by one, in one list.
interface PaperChoice {
  key: string
  kind: 'course' | 'paper'
  id: number
  label: string
}
const chosenPapers = computed<PaperChoice[]>(() => [
  ...(scope.value.courseIds ?? []).map((c) => {
    const course = courses.value.find((k) => k.id === c)
    return {
      key: `course-${c}`,
      kind: 'course' as const,
      id: c,
      label: `Every paper of ${course ? courseLabel(course) : 'a course no longer here'}`,
    }
  }),
  ...(scope.value.paperIds ?? []).map((p) => ({
    key: `paper-${p}`,
    kind: 'paper' as const,
    id: p,
    label: papers.value.find((d) => d.id === p)?.title ?? 'A paper no longer here',
  })),
])
const paperColumns: KitColumn<PaperChoice>[] = [
  { key: 'label', label: 'Papers chosen', rowHeader: true },
  { key: 'actions', label: 'Remove', hideLabel: true, align: 'end' },
]
const courseToAdd = ref<number | null>(null)
const courseOptions = computed(() =>
  courses.value
    .filter((c) => !(scope.value.courseIds ?? []).includes(c.id))
    .map((c) => ({ value: c.id, label: courseLabel(c) })),
)
watch(courseToAdd, (c) => {
  if (c === null) {
    return
  }
  scope.value.courseIds = [...(scope.value.courseIds ?? []), c]
  courseToAdd.value = null
})
function addPaper(d: DocumentRow) {
  const ids = scope.value.paperIds ?? []
  if (!ids.includes(d.id)) {
    scope.value.paperIds = [...ids, d.id]
  }
}
function removePaper(c: PaperChoice) {
  if (c.kind === 'course') {
    scope.value.courseIds = (scope.value.courseIds ?? []).filter((x) => x !== c.id)
  } else {
    scope.value.paperIds = (scope.value.paperIds ?? []).filter((x) => x !== c.id)
  }
}

// What the link still lacks, as the server would say it.
const lacks = computed(() => {
  const s = scope.value
  if (s.books === 'some' && !(s.categories ?? []).length && !(s.bookIds ?? []).length) {
    return 'Choose a kind of book or a book to share, or share every book or none.'
  }
  if (s.papers === 'some' && !(s.courseIds ?? []).length && !(s.paperIds ?? []).length) {
    return 'Choose a course or a paper to share, or share every paper or none.'
  }
  if (s.books === 'none' && s.papers === 'none') {
    return 'A link has to share something: some books, or some papers.'
  }
  return ''
})

const missing = useMissing(() => ({
  name: name.value.trim() ? '' : 'Say who the link is for.',
  scope: lacks.value,
}))

async function save() {
  if (!missing.check()) {
    return
  }
  busy.value = true
  const body = {
    name: name.value,
    expiresAt: until.value ? endOf(until.value) : '',
    scope: scope.value,
  }
  const was = editing.value
  if (was) {
    const { error } = await api.PUT('/shares/{id}', {
      params: { path: { id: was.id } },
      body: { ...body, updatedAt: was.updatedAt },
    })
    busy.value = false
    if (error) {
      const refused = stale(error, {
        latest: async () => {
          const { data, error: failed } = await api.GET('/shares')
          return { data: data?.shares?.find((x) => x.id === was.id), error: failed }
        },
        load: change,
        overwrite: (updatedAt) => {
          editing.value = { ...was, updatedAt }
          return save()
        },
      })
      if (!refused) {
        notice.failed(error)
      }
      return
    }
    notice.done(`Saved the link for ${body.name.trim()}`)
    open.value = false
    return load()
  }
  const { data, error } = await api.POST('/shares', { body })
  busy.value = false
  if (error) {
    notice.failed(error)
    return
  }
  // On the name this page is on: the link works on both, and this is the one in use.
  made.value = { name: data.share.name, url: `${location.origin}/s/${data.token}` }
  // The form that had focus is gone; the link takes it, selected, ready to copy.
  await nextTick()
  const field = document.getElementById(`${id}-url`)
  if (field instanceof HTMLInputElement) {
    field.select()
  }
  await load()
}

async function copy() {
  if (!made.value) {
    return
  }
  if (await copyText(made.value.url)) {
    notice.done('Link copied')
  } else {
    notice.failed(new Error('The link could not be copied. Select it and copy it by hand.'))
  }
}

async function share() {
  if (!made.value) {
    return
  }
  try {
    await navigator.share({ title: 'My library', url: made.value.url })
  } catch (e) {
    // Closing the share sheet is a choice, not a failure.
    if (!(e instanceof Error && e.name === 'AbortError')) {
      notice.failed(e)
    }
  }
}

async function revoke(s: ShareLink) {
  const sure = await confirm({
    title: `Revoke the link for “${s.name}”?`,
    message:
      'It stops working at once, for everyone it was given to, and cannot be turned back on. Make a new one to share again.',
    confirmLabel: 'Revoke the link',
    cancelLabel: 'Keep it',
    danger: true,
  })
  if (!sure) {
    return
  }
  const { error } = await api.DELETE('/shares/{id}', { params: { path: { id: s.id } } })
  if (error) {
    notice.failed(error)
    return
  }
  await load()
}

const ended = (s: ShareLink) => s.expiresAt !== '' && new Date(s.expiresAt) <= new Date()
function goodUntil(s: ShareLink): string {
  if (!s.expiresAt) {
    return 'Until revoked'
  }
  return ended(s) ? `Ended ${lastDay(s.expiresAt)}` : `Through ${lastDay(s.expiresAt)}`
}

const header = computed(() => {
  if (made.value) {
    return `The link for ${made.value.name}`
  }
  return editing.value ? `Change the link for ${editing.value.name}` : 'Make a share link'
})
const columns: KitColumn<ShareLink>[] = [
  { key: 'name', label: 'For', rowHeader: true },
  { key: 'createdAt', label: 'Made', hideBelow: below.md, text: (s) => day(s.createdAt) },
  { key: 'expiresAt', label: 'Works', hideBelow: below.sm, text: goodUntil },
  // Settings is a record's width, where a table in a box is 57rem at most, never `lg`'s 61rem: it
  // shows from `md`, on any window it showed on before and a little narrower.
  { key: 'lastUsedAt', label: 'Last opened', hideBelow: below.md, text: (s) => day(s.lastUsedAt) },
  { key: 'actions', label: 'Actions', hideLabel: true, align: 'end' },
]
</script>

<template>
  <KitPagePanel title="Share links">
    <p class="prose-text mb-4 text-sm text-ink-muted">
      A share link lets someone browse the library without a passkey: every book or only some, the
      wishlist or not, and the papers you choose. They see the covers, each book's details, and what
      you have read, and never what you paid, where or when a copy came from, its condition, or your
      notes; they cannot change anything. Anyone holding the link can use it, so give each person or
      group their own, and revoke it when it is done.
    </p>
    <KitDataTable
      class="mb-4 @container"
      :rows="shares"
      :columns="columns"
      row-key="id"
      label="Share links"
      empty-title="No share links"
    >
      <template #cell-name="{ row }">
        {{ row.name }}
        <div class="text-sm font-normal text-ink-muted">{{ shows(row.scope) }}</div>
        <!-- Where the table is narrow the name's column takes when the link works, and the room. -->
        <div class="text-sm font-normal text-ink-muted @table-sm:hidden">{{ goodUntil(row) }}</div>
      </template>
      <template #cell-actions="{ row }">
        <div class="flex flex-wrap justify-end gap-1">
          <KitButton
            variant="quiet"
            :aria-label="`Change the link for ${row.name}`"
            @click="change(row)"
            ><template #icon><FontAwesomeIcon :icon="faPen" /></template>Change</KitButton
          >
          <KitButton
            variant="quiet"
            :aria-label="`Revoke the link for ${row.name}`"
            @click="revoke(row)"
            >Revoke</KitButton
          >
        </div>
      </template>
    </KitDataTable>
    <KitButton variant="primary" @click="start"
      ><template #icon><FontAwesomeIcon :icon="faLink" /></template>Make a share link</KitButton
    >

    <!-- A form until the link is made; then the link, shown once. -->
    <KitDialog
      v-model:open="open"
      :title="header"
      :submit-label="made ? undefined : editing ? 'Save the changes' : 'Make the link'"
      :busy="busy"
      width="wide"
      @submit="save"
    >
      <div v-if="!made" class="flex flex-col gap-4">
        <KitFormField
          :id="`${id}-name`"
          v-slot="field"
          label="Who it is for"
          hint="Only you see this, in the list here: “Mom”, “Book club”."
          :error="missing.errors.name"
          required
        >
          <KitTextField v-model="name" v-bind="field" maxlength="80" />
        </KitFormField>
        <KitFormField
          :id="`${id}-until`"
          v-slot="field"
          label="Works through"
          hint="Optional. Leave it empty for a link that works until you revoke it."
        >
          <KitTextField v-model="until" v-bind="field" type="date" :min="tomorrow" />
        </KitFormField>

        <KitPagePanel :level="3" fieldset title="Books">
          <div class="flex flex-col gap-4">
            <KitFormField :id="`${id}-books`" v-slot="field" label="Which books" group>
              <SelectButton
                :id="field.id"
                v-model="scope.books"
                :options="bookModes"
                option-label="label"
                option-value="value"
                :allow-empty="false"
                :aria-labelledby="field.labelledBy"
                class="flex-wrap"
              />
            </KitFormField>
            <template v-if="scope.books === 'some'">
              <KitFormField
                :id="`${id}-categories`"
                v-slot="field"
                label="Every book of these kinds"
                hint="As the library list names each book's kind."
                group
              >
                <SelectButton
                  :id="field.id"
                  v-model="scope.categories"
                  :options="categoryOptions"
                  option-label="label"
                  option-value="value"
                  multiple
                  :aria-labelledby="field.labelledBy"
                  class="flex-wrap"
                />
              </KitFormField>
              <BookPicker
                whole
                label="And these books"
                hint="Each shown whatever its kind. Type a title, an author, a series, or an ISBN."
                @chosen="addBook"
              />
              <KitDataTable
                v-if="chosenBooks.length"
                :rows="chosenBooks"
                :columns="bookColumns"
                row-key="id"
                label="Books chosen"
              >
                <template #cell-actions="{ row }">
                  <KitButton
                    variant="quiet"
                    :aria-label="`Remove ${row.title}`"
                    @click="removeBook(row.id)"
                    >Remove</KitButton
                  >
                </template>
              </KitDataTable>
            </template>
            <KitFormField
              v-if="scope.books !== 'none'"
              :id="`${id}-wishlist`"
              v-slot="field"
              label="The wishlist"
              hint="The books you want, among those shared: what to give you."
            >
              <ToggleSwitch v-model="scope.wishlist" :input-id="field.id" />
            </KitFormField>
          </div>
        </KitPagePanel>

        <KitPagePanel :level="3" fieldset title="Papers">
          <div class="flex flex-col gap-4">
            <KitFormField
              :id="`${id}-papers`"
              v-slot="field"
              label="Which papers"
              hint="A visitor never sees a paper's course, or your notes."
              group
            >
              <SelectButton
                :id="field.id"
                v-model="scope.papers"
                :options="paperModes"
                option-label="label"
                option-value="value"
                :allow-empty="false"
                :aria-labelledby="field.labelledBy"
                class="flex-wrap"
              />
            </KitFormField>
            <template v-if="scope.papers === 'some'">
              <KitFormField
                v-if="courseOptions.length"
                :id="`${id}-course`"
                v-slot="field"
                label="Every paper of a course"
                hint="Its papers now and those you give it later."
              >
                <KitCombobox
                  v-model="courseToAdd"
                  v-bind="field"
                  :options="courseOptions"
                  placeholder="Add a course"
                />
              </KitFormField>
              <PaperPicker :papers="papers" label="And these papers" @chosen="addPaper" />
              <KitDataTable
                v-if="chosenPapers.length"
                :rows="chosenPapers"
                :columns="paperColumns"
                row-key="key"
                label="Papers chosen"
              >
                <template #cell-actions="{ row }">
                  <KitButton
                    variant="quiet"
                    :aria-label="`Remove ${row.label}`"
                    @click="removePaper(row)"
                    >Remove</KitButton
                  >
                </template>
              </KitDataTable>
            </template>
          </div>
        </KitPagePanel>
        <KitAlert v-if="missing.errors.scope" tone="error" live>
          {{ missing.errors.scope }}
        </KitAlert>
        <KitAlert v-else-if="lacks" live>{{ lacks }}</KitAlert>
      </div>
      <div v-else class="flex flex-col gap-3">
        <KitAlert tone="success" title="The link is made" live>
          This is the only time the link is shown. Send it now; if it is lost, revoke it and make
          another.
        </KitAlert>
        <KitFormField :id="`${id}-url`" v-slot="field" label="Link">
          <KitTextField
            v-bind="field"
            :model-value="made.url"
            readonly
            class="font-mono text-sm"
            @focus="($event.target as HTMLInputElement).select()"
          />
        </KitFormField>
        <div class="flex flex-wrap gap-2">
          <KitButton variant="primary" @click="copy"
            ><template #icon><FontAwesomeIcon :icon="faCopy" /></template>Copy the link</KitButton
          >
          <KitButton v-if="canShare" @click="share"
            ><template #icon><FontAwesomeIcon :icon="faShareNodes" /></template>Send it…</KitButton
          >
        </div>
      </div>
      <template v-if="made" #footer>
        <KitButton variant="primary" @click="open = false">Done</KitButton>
      </template>
    </KitDialog>
  </KitPagePanel>
</template>
