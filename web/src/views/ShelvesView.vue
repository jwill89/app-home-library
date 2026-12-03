<script setup lang="ts">
import { computed, onMounted, ref, useId, watch } from 'vue'
import { storeToRefs } from 'pinia'
import Button from 'primevue/button'
import Column from 'primevue/column'
import DataTable from 'primevue/datatable'
import Dialog from 'primevue/dialog'
import InputNumber from 'primevue/inputnumber'
import InputText from 'primevue/inputtext'
import ToggleSwitch from 'primevue/toggleswitch'
import { faPlus, faTags } from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { api, apiURL } from '@/api/client'
import type {
  Area,
  AreaInput,
  Bookcase,
  Layout,
  ShelfBook,
  ShelfInput,
  ShelfPlace,
  ShelfPlan,
} from '@/types'
import { confirm } from '@jwill89/shared-components-vue'
import {
  areaOrderText,
  areaRulesText,
  callNumberText,
  count,
  day,
  lengthIn,
  placeLine,
  shelfNumbers,
  shelfSize,
} from '@/app/format'
import { useNotice } from '@/composables/useNotice'
import { useStaleSave } from '@/composables/useStaleSave'
import { usePagedTable } from '@/composables/usePagedTable'
import { useUnits } from '@/stores/units'
import AreaDialog from '@/components/AreaDialog.vue'
import BookPicker from '@/components/BookPicker.vue'
import FormField from '@/components/FormField.vue'
import LengthField from '@/components/LengthField.vue'
import PageHeader from '@/components/PageHeader.vue'
import PagePanel from '@/components/PagePanel.vue'
import ShelfFields from '@/components/ShelfFields.vue'
import UnitChoice from '@/components/UnitChoice.vue'

const paged = usePagedTable()
const notice = useNotice()
const stale = useStaleSave()
const id = useId()

const bookcases = ref<Bookcase[]>([])
const areas = ref<Area[]>([])
const layout = ref<Layout | null>(null)
const loaded = ref(false)
// No book is given a place until the owner asks: a suggestion is worked out only when wanted,
// and looked over before it is put to use.
const suggesting = ref(false)

async function load() {
  const [b, a, l] = await Promise.all([
    api.GET('/bookcases'),
    api.GET('/areas'),
    api.GET('/layout', { params: { query: { suggest: suggesting.value } } }),
  ])
  const failed = b.error ?? a.error ?? l.error
  if (failed) {
    notice.failed(failed)
    return
  }
  bookcases.value = b.data?.bookcases ?? []
  areas.value = a.data?.areas ?? []
  layout.value = l.data ?? null
  fill.value = l.data?.fillPercent ?? 80
  loaded.value = true
}
onMounted(load)
watch(suggesting, load)

// Lengths show in the unit the owner measures in, the one choice every form shares.
const { unit } = storeToRefs(useUnits())

const shelfCount = computed(() => bookcases.value.reduce((n, b) => n + (b.shelves?.length ?? 0), 0))
const summary = computed(() => {
  if (!loaded.value || !bookcases.value.length) {
    return ''
  }
  const n = bookcases.value.length
  return `${count(n, 'bookcase')}, ${count(shelfCount.value, 'shelf', 'shelves')}`
})
// Books show on the shelves only for a suggestion asked for, or the layout in use.
const showsBooks = computed(() => !!layout.value && (layout.value.inUse || layout.value.suggested))
const plansOf = (b: Bookcase) => (layout.value?.shelves ?? []).filter((p) => p.bookcaseId === b.id)
const percent = (p: ShelfPlan) => Math.round((p.usedMm / p.widthMm) * 100)
const range = (p: ShelfPlan) => (p.first === p.last ? p.first : `${p.first} to ${p.last}`)

// The layout: how full, suggested, put to use, let go.
const fill = ref(80)
async function saveFill() {
  const { error } = await api.PUT('/layout', { body: { fillPercent: fill.value } })
  if (error) {
    notice.failed(error)
    return
  }
  notice.done(`Shelves are planned ${fill.value}% full`)
  await load()
}

async function useLayout() {
  const sure = await confirm({
    title: 'Put this layout to use?',
    message: layout.value?.inUse
      ? 'Every shelf takes its range from this suggestion instead, and new books go to the shelf they belong on. Books on the shelves now may need to move to match it.'
      : 'Every shelf keeps the range this suggestion gives it, and new books go to the shelf they belong on, into the room left. Shelve the books this way first.',
    confirmLabel: 'Put it to use',
    cancelLabel: 'Keep it',
  })
  if (!sure) {
    return
  }
  const { error } = await api.PUT('/layout/in-use')
  if (error) {
    notice.failed(error)
    return
  }
  notice.done('Layout in use. New books will go to the shelf they belong on.')
  suggesting.value = false
  await load()
}

async function stopLayout() {
  const sure = await confirm({
    title: 'Stop using the layout?',
    message:
      'The shelves no longer keep their ranges, and no book has a place on them until another suggestion is put to use.',
    confirmLabel: 'Stop using it',
    cancelLabel: 'Keep it',
    danger: true,
  })
  if (!sure) {
    return
  }
  const { error } = await api.DELETE('/layout/in-use')
  if (error) {
    notice.failed(error)
    return
  }
  await load()
}

// A list of books from the layout, shown in a dialog: a shelf's, or those without a place.
const listing = ref<{ title: string; books: ShelfBook[] } | null>(null)
const listOpen = ref(false)
function list(title: string, books: ShelfBook[] | null | undefined) {
  listing.value = { title, books: books ?? [] }
  listOpen.value = true
}
const deweyText = (b: ShelfBook) => (b.deweyEstimated ? `~${b.dewey}` : b.dewey)

// Areas: which books go on which shelves, and in what order.
const editingArea = ref<Area | null>(null)
const areaOpen = ref(false)
function openArea(a: Area | null) {
  editingArea.value = a
  areaOpen.value = true
}
async function savedAreas(list: Area[]) {
  areas.value = list
  await load()
}
const areaInput = (a: Area, position: number): AreaInput => ({
  name: a.name,
  position,
  categories: a.categories ?? [],
  deweyFrom: a.deweyFrom,
  deweyTo: a.deweyTo,
  subject: a.subject,
  authors: a.authors ?? [],
  series: a.series ?? [],
  minHeightMm: a.minHeightMm,
  maxHeightMm: a.maxHeightMm,
  order: a.order ?? [],
  shelfIds: a.shelfIds ?? [],
  updatedAt: a.updatedAt,
})
async function moveArea(a: Area, by: -1 | 1) {
  const { error } = await api.PUT('/areas/{id}', {
    params: { path: { id: a.id } },
    body: areaInput(a, a.position + by),
  })
  if (error) {
    const refused = stale(error, {
      latest: async () => {
        const { data, error: failed } = await api.GET('/areas')
        return { data: data?.areas?.find((x) => x.id === a.id), error: failed }
      },
      load,
      overwrite: (updatedAt) => moveArea({ ...a, updatedAt }, by),
    })
    if (!refused) {
      notice.failed(error)
    }
    return
  }
  await load()
}
async function removeArea(a: Area) {
  const sure = await confirm({
    title: `Remove ${a.name}?`,
    message: `The area and its rules are removed; its shelves are left in no area. Its books go to the next area that takes them, or none.`,
    confirmLabel: 'Remove the area',
    cancelLabel: 'Keep it',
    danger: true,
  })
  if (!sure) {
    return
  }
  const { error } = await api.DELETE('/areas/{id}', { params: { path: { id: a.id } } })
  if (error) {
    notice.failed(error)
    return
  }
  await load()
}
// An area's shelves, bookcase by bookcase: Living room, left, shelves 1 to 4; Hall, shelf 5.
function areaShelves(a: Area): string {
  const parts = bookcases.value.flatMap((b) => {
    const here = (b.shelves ?? []).filter((s) => s.areaId === a.id).map((s) => s.position)
    return here.length ? [`${b.name}, ${shelfNumbers(here)}`] : []
  })
  return parts.length ? parts.join('; ') : 'No shelves yet'
}

// Bookcases and shelves.
const blankShelf = (): ShelfInput => ({
  widthMm: 0,
  heightMm: 0,
  depthMm: 0,
  braceHeightMm: 0,
  braceWidthMm: 0,
})
// A shelf's measurements alone, as a new or changed shelf is sent: one read back also carries
// its id, place, area, and bookcase, which the server refuses in a shelf it is given.
const measurementsOf = (s: ShelfInput): ShelfInput => ({
  widthMm: s.widthMm,
  heightMm: s.heightMm,
  depthMm: s.depthMm,
  braceHeightMm: s.braceHeightMm,
  braceWidthMm: s.braceWidthMm,
})
// A new bookcase: the measurements its shelves share and, where they are not all one height (a
// taller shelf at the bottom, say), each shelf's own height from the top down.
const newCase = ref({
  name: '',
  shelves: 5,
  shelf: blankShelf(),
  apart: false,
  heights: [] as number[],
})
const newCaseOpen = ref(false)
function openNewCase() {
  const last = bookcases.value.at(-1)?.shelves?.[0]
  newCase.value = {
    name: '',
    shelves: 5,
    shelf: last ? measurementsOf(last) : blankShelf(),
    apart: false,
    heights: [],
  }
  newCaseOpen.value = true
}
// Each shelf's height starts at the shared one and follows it until changed on its own.
watch([() => newCase.value.shelves, () => newCase.value.apart], () => {
  const { shelves, shelf, heights } = newCase.value
  newCase.value.heights = Array.from({ length: shelves }, (_, i) => heights[i] ?? shelf.heightMm)
})
watch(
  () => newCase.value.shelf.heightMm,
  (now, was) => {
    newCase.value.heights = newCase.value.heights.map((h) => (h === was ? now : h))
  },
)
const newShelves = computed(() => {
  const { shelves, shelf, apart, heights } = newCase.value
  return Array.from({ length: shelves }, (_, i) => ({
    ...shelf,
    heightMm: apart ? (heights[i] ?? shelf.heightMm) : shelf.heightMm,
  }))
})
const measured = (s: ShelfInput) => s.widthMm >= 100 && s.heightMm >= 50 && s.depthMm >= 50
async function createCase() {
  const { error } = await api.POST('/bookcases', {
    body: { name: newCase.value.name, shelves: newShelves.value },
  })
  if (error) {
    notice.failed(error)
    return
  }
  newCaseOpen.value = false
  await load()
}

const caseForm = (b: Bookcase) => ({
  id: b.id,
  name: b.name,
  position: b.position,
  updatedAt: b.updatedAt,
})
const editingCase = ref<ReturnType<typeof caseForm> | null>(null)
const caseOpen = ref(false)
function editCase(b: Bookcase) {
  editingCase.value = caseForm(b)
  caseOpen.value = true
}
// The bookcases and their shelves as the server has them now, for a save refused because one
// changed since its form opened.
async function latestBookcases() {
  const { data, error } = await api.GET('/bookcases')
  return { cases: data?.bookcases ?? [], error }
}
async function saveCase() {
  if (!editingCase.value) {
    return
  }
  const { id: bid, name, position, updatedAt } = editingCase.value
  const { error } = await api.PUT('/bookcases/{id}', {
    params: { path: { id: bid } },
    body: { name, position, updatedAt },
  })
  if (error) {
    const refused = stale(error, {
      latest: async () => {
        const { cases, error: failed } = await latestBookcases()
        return { data: cases.find((b) => b.id === bid), error: failed }
      },
      load: (b) => {
        editingCase.value = caseForm(b)
      },
      overwrite: (stamp) => {
        if (editingCase.value) {
          editingCase.value.updatedAt = stamp
          return saveCase()
        }
      },
    })
    if (!refused) {
      notice.failed(error)
    }
    return
  }
  caseOpen.value = false
  await load()
}

async function removeCase(b: Bookcase) {
  const n = b.shelves?.length ?? 0
  const sure = await confirm({
    title: `Remove ${b.name}?`,
    message: `${b.name} and its ${n === 1 ? 'shelf' : `${n} shelves`} are removed, and leave their areas.`,
    confirmLabel: 'Remove the bookcase',
    cancelLabel: 'Keep it',
    danger: true,
  })
  if (!sure) {
    return
  }
  const { error } = await api.DELETE('/bookcases/{id}', { params: { path: { id: b.id } } })
  if (error) {
    notice.failed(error)
    return
  }
  await load()
}

// One dialog adds a shelf to a bookcase or changes one.
const shelfEdit = ref<{
  shelfId: number
  bookcaseId: number
  title: string
  shelf: ShelfInput
} | null>(null)
const shelfOpen = ref(false)
function addShelf(b: Bookcase) {
  const last = b.shelves?.at(-1)
  shelfEdit.value = {
    shelfId: 0,
    bookcaseId: b.id,
    title: `Add a shelf to ${b.name}`,
    shelf: last ? measurementsOf(last) : blankShelf(),
  }
  shelfOpen.value = true
}
function editShelf(p: ShelfPlan) {
  shelfEdit.value = {
    shelfId: p.id,
    bookcaseId: p.bookcaseId,
    title: `${p.bookcase}, shelf ${p.position}`,
    shelf: { ...measurementsOf(p), updatedAt: p.updatedAt },
  }
  shelfOpen.value = true
}
async function saveShelf() {
  if (!shelfEdit.value) {
    return
  }
  const { shelfId, bookcaseId, shelf } = shelfEdit.value
  const { error } = shelfId
    ? await api.PUT('/shelves/{id}', { params: { path: { id: shelfId } }, body: shelf })
    : await api.POST('/bookcases/{id}/shelves', {
        params: { path: { id: bookcaseId } },
        body: shelf,
      })
  if (error) {
    const refused =
      shelfId > 0 &&
      stale(error, {
        latest: async () => {
          const { cases, error: failed } = await latestBookcases()
          const shelves = cases.flatMap((b) => b.shelves ?? [])
          return { data: shelves.find((x) => x.id === shelfId), error: failed }
        },
        load: (latest) => {
          if (shelfEdit.value) {
            shelfEdit.value.shelf = { ...measurementsOf(latest), updatedAt: latest.updatedAt }
          }
        },
        overwrite: (updatedAt) => {
          if (shelfEdit.value) {
            shelfEdit.value.shelf.updatedAt = updatedAt
            return saveShelf()
          }
        },
      })
    if (!refused) {
      notice.failed(error)
    }
    return
  }
  shelfOpen.value = false
  await load()
}

async function removeShelf(p: ShelfPlan) {
  const sure = await confirm({
    title: `Remove shelf ${p.position} of ${p.bookcase}?`,
    message: 'The shelf is removed and the ones below it move up a number.',
    confirmLabel: 'Remove the shelf',
    cancelLabel: 'Keep it',
    danger: true,
  })
  if (!sure) {
    return
  }
  const { error } = await api.DELETE('/shelves/{id}', { params: { path: { id: p.id } } })
  if (error) {
    notice.failed(error)
    return
  }
  await load()
}

// Where does this go: a copy chosen, or scanned by its label, and its place in the layout in use.
const findCopy = ref(0)
const place = ref<ShelfPlace | null>(null)
watch(findCopy, async (copyId) => {
  place.value = null
  if (!copyId) {
    return
  }
  const { data, error } = await api.GET('/copies/{id}/place', { params: { path: { id: copyId } } })
  if (error) {
    notice.failed(error)
    return
  }
  place.value = data
})
const whereItGoes = computed(() => (place.value ? placeLine(place.value, true) : ''))
</script>

<template>
  <div class="mx-auto max-w-page">
    <PageHeader title="Shelves" :subtitle="summary" :trail="[{ label: 'Library', to: '/' }]">
      <Button type="button" @click="openNewCase"
        ><FontAwesomeIcon :icon="faPlus" /> Add a bookcase</Button
      >
      <Button type="button" severity="secondary" @click="openArea(null)"
        ><FontAwesomeIcon :icon="faPlus" /> Add an area</Button
      >
    </PageHeader>

    <p v-if="loaded && !bookcases.length" class="prose-text mb-6">
      Measure each bookcase's shelves (the width inside the sides, the clear height above the shelf,
      and the depth) and add them here. Then make areas: which books go on which shelves, and in
      what order. The planner suggests a layout by them only when you ask.
    </p>

    <PagePanel v-if="layout && bookcases.length" title="The layout">
      <p class="prose-text mb-4">
        <template v-if="layout.suggested">
          A suggestion by your areas, each shelf filled to {{ layout.fillPercent }}%. Look it over;
          once the books stand this way, put it to use, so new books find their place without moving
          the rest.
          <template v-if="layout.inUse"
            >The layout in use, from {{ day(layout.appliedAt) }}, stays until then.</template
          >
        </template>
        <template v-else-if="layout.inUse">
          In use since {{ day(layout.appliedAt) }}. Each shelf keeps the range it was given, so a
          new book goes to the shelf of its area it belongs on, into the room left there.
        </template>
        <template v-else>
          No book has a place on the shelves yet. Give the areas their shelves and rules, then ask
          for a suggestion: nothing changes until you put one to use.
        </template>
      </p>
      <div class="mb-4 flex flex-wrap gap-2">
        <Button
          v-if="!layout.suggested"
          type="button"
          :severity="layout.inUse ? 'secondary' : undefined"
          :label="layout.inUse ? 'Suggest again' : 'Suggest a layout'"
          @click="suggesting = true"
        />
        <template v-else>
          <Button type="button" label="Put it to use" @click="useLayout" />
          <Button
            type="button"
            severity="secondary"
            label="Close the suggestion"
            @click="suggesting = false"
          />
        </template>
        <Button
          v-if="layout.inUse && !layout.suggested"
          as="a"
          severity="secondary"
          :href="apiURL('/layout/labels')"
          target="_blank"
          rel="noopener"
          ><FontAwesomeIcon :icon="faTags" /> Print shelf labels</Button
        >
        <Button
          v-if="layout.inUse && !layout.suggested"
          type="button"
          text
          severity="danger"
          label="Stop using it"
          @click="stopLayout"
        />
      </div>
      <div class="mb-4 flex flex-wrap items-end gap-3">
        <form class="flex flex-wrap items-end gap-3" @submit.prevent="saveFill">
          <FormField
            label="Fill each shelf to, %"
            :for="`${id}-fill`"
            hint="The rest is room for books to come."
          >
            <InputNumber
              v-model="fill"
              :input-id="`${id}-fill`"
              :min="50"
              :max="100"
              show-buttons
              button-layout="horizontal"
              :step="5"
              :allow-empty="false"
              increment-button-aria-label="Five percent fuller"
              decrement-button-aria-label="Five percent emptier"
            />
          </FormField>
          <Button type="submit" severity="secondary" label="Save" />
        </form>
        <!-- Its own row on a phone, so the fill's Save never reads as saving the unit. -->
        <UnitChoice class="w-full sm:ml-auto sm:w-auto" />
      </div>
      <ul v-if="showsBooks" class="flex flex-col gap-2">
        <li v-if="layout.noArea?.length" class="flex flex-wrap items-center gap-x-3">
          <span class="font-semibold"
            >No area takes {{ count(layout.noArea.length, 'book') }}.</span
          >
          <span class="text-sm text-ink-muted"
            >Widen an area's rules, or add one with none to take the rest.</span
          >
          <Button
            type="button"
            text
            label="Show them"
            @click="list('Books in no area', layout.noArea)"
          />
        </li>
        <li v-if="layout.unplaced?.length" class="flex flex-wrap items-center gap-x-3">
          <span class="font-semibold"
            >{{ count(layout.unplaced.length, 'book has', 'books have') }} no room in its
            area.</span
          >
          <span class="text-sm text-ink-muted"
            >Give the area more shelves, or plan them fuller.</span
          >
          <Button
            type="button"
            text
            label="Show them"
            @click="list('Books with no room', layout.unplaced)"
          />
        </li>
        <li v-if="layout.tooTall?.length" class="flex flex-wrap items-center gap-x-3">
          <span class="font-semibold"
            >{{ count(layout.tooTall.length, 'book is', 'books are') }} too tall for the shelf
            {{ layout.tooTall.length === 1 ? 'its' : 'their' }} turn came on.</span
          >
          <span class="text-sm text-ink-muted"
            >Add an area for tall books, on taller shelves, above the others.</span
          >
          <Button
            type="button"
            text
            label="Show them"
            @click="list('Books too tall', layout.tooTall)"
          />
        </li>
        <li v-if="layout.estimated" class="prose-text text-sm text-ink-muted">
          {{ layout.estimated }} books' sizes are worked out from their format and pages. Their
          height and thickness on a book's Edit page make the plan truer.
        </li>
      </ul>
    </PagePanel>

    <PagePanel v-if="loaded" title="Areas" class="mt-6">
      <template #actions>
        <Button type="button" severity="secondary" @click="openArea(null)"
          ><FontAwesomeIcon :icon="faPlus" /> Add an area</Button
        >
      </template>
      <p class="prose-text mb-4 text-sm text-ink-muted">
        A book goes to the first area, from the top, whose rules take it, and stands among its books
        in the area's order.
      </p>
      <DataTable :value="areas" data-key="id">
        <template #empty>
          <p class="prose-text text-ink-muted">
            No areas yet. Add one, like Nonfiction ordered by subject then author, and give it
            shelves.
          </p>
        </template>
        <Column header="Area">
          <template #body="{ data }">
            <div class="font-semibold">{{ (data as Area).name }}</div>
            <div class="prose-text text-sm">{{ areaRulesText(data as Area, unit) }}</div>
            <div class="prose-text text-sm text-ink-muted">
              {{ areaOrderText((data as Area).order) }}
            </div>
            <div class="prose-text text-sm text-ink-muted">{{ areaShelves(data as Area) }}</div>
          </template>
        </Column>
        <Column header="Actions" header-class="column-unlabeled">
          <template #body="{ data, index }">
            <div class="flex flex-col items-end gap-1 md:flex-row md:justify-end">
              <Button
                type="button"
                text
                label="Up"
                :aria-label="`Up: try ${(data as Area).name} earlier`"
                :disabled="index === 0"
                @click="moveArea(data as Area, -1)"
              />
              <Button
                type="button"
                text
                label="Down"
                :aria-label="`Down: try ${(data as Area).name} later`"
                :disabled="index === areas.length - 1"
                @click="moveArea(data as Area, 1)"
              />
              <Button
                type="button"
                text
                label="Edit"
                :aria-label="`Edit ${(data as Area).name}`"
                @click="openArea(data as Area)"
              />
              <Button
                type="button"
                text
                severity="danger"
                label="Remove"
                :aria-label="`Remove ${(data as Area).name}`"
                @click="removeArea(data as Area)"
              />
            </div>
          </template>
        </Column>
      </DataTable>
    </PagePanel>

    <PagePanel v-if="layout?.inUse" title="Where does this go?" class="mt-6">
      <BookPicker v-model="findCopy" />
      <p v-if="whereItGoes" class="mt-4 text-lg font-semibold" role="status">{{ whereItGoes }}</p>
    </PagePanel>

    <PagePanel v-for="b in bookcases" :key="b.id" :title="b.name" class="mt-6">
      <template #actions>
        <Button type="button" severity="secondary" @click="addShelf(b)"
          ><FontAwesomeIcon :icon="faPlus" /> Add a shelf</Button
        >
        <Button
          type="button"
          text
          label="Edit"
          :aria-label="`Edit ${b.name}`"
          @click="editCase(b)"
        />
        <Button
          type="button"
          text
          severity="danger"
          label="Remove"
          :aria-label="`Remove ${b.name}`"
          @click="removeCase(b)"
        />
      </template>
      <DataTable :value="plansOf(b)" data-key="id">
        <template #empty><p class="text-ink-muted">No shelves yet.</p></template>
        <Column header="Shelf">
          <template #body="{ data }">
            <span class="font-semibold">{{ (data as ShelfPlan).position }}</span>
            <div class="text-sm" :class="{ 'text-ink-muted': !(data as ShelfPlan).area }">
              {{ (data as ShelfPlan).area || 'No area' }}
            </div>
            <div v-if="!showsBooks" class="text-sm text-ink-muted md:hidden">
              {{ shelfSize(data as ShelfPlan, unit) }}
            </div>
          </template>
        </Column>
        <Column v-if="showsBooks" :header="layout?.suggested ? 'Would hold' : 'Holds'">
          <template #body="{ data }">
            <span v-if="(data as ShelfPlan).books?.length" class="font-mono">{{
              range(data as ShelfPlan)
            }}</span>
            <span v-else class="text-ink-muted">Empty</span>
            <div class="fill mt-2" aria-hidden="true">
              <div
                class="fill__bar"
                :class="{ 'fill__bar--over': (data as ShelfPlan).overMm > 0 }"
                :style="{ width: `${Math.min(percent(data as ShelfPlan), 100)}%` }"
              />
            </div>
            <div class="mt-1 text-sm">
              {{ count((data as ShelfPlan).books?.length ?? 0, 'book') }},
              {{ percent(data as ShelfPlan) }}% full
              <span v-if="(data as ShelfPlan).overMm > 0" class="font-semibold">
                · over by {{ lengthIn((data as ShelfPlan).overMm, unit) }}
              </span>
              <span
                v-if="layout?.inUse && !layout.suggested && !(data as ShelfPlan).inUse"
                class="text-ink-muted"
              >
                · not in the layout in use: suggest again</span
              >
            </div>
            <div v-if="(data as ShelfPlan).gapMm > 0" class="text-sm">
              Leave {{ lengthIn((data as ShelfPlan).gapMm, unit) }} empty at the left: the first
              book is too tall for the brace.
            </div>
            <div class="text-sm text-ink-muted md:hidden">
              {{ shelfSize(data as ShelfPlan, unit) }}
            </div>
          </template>
        </Column>
        <Column
          header="Size"
          header-class="max-md:hidden"
          body-class="max-md:hidden whitespace-nowrap"
        >
          <template #body="{ data }">{{ shelfSize(data as ShelfPlan, unit) }}</template>
        </Column>
        <Column header="Actions" header-class="column-unlabeled">
          <template #body="{ data }">
            <div class="flex flex-col items-end gap-1 md:flex-row md:justify-end">
              <Button
                v-if="showsBooks"
                type="button"
                text
                label="Books"
                :aria-label="`The books on shelf ${(data as ShelfPlan).position}`"
                :disabled="!(data as ShelfPlan).books?.length"
                @click="
                  list(
                    `${b.name}, shelf ${(data as ShelfPlan).position}`,
                    (data as ShelfPlan).books,
                  )
                "
              />
              <RouterLink
                v-if="layout?.inUse && !layout.suggested && (data as ShelfPlan).books?.length"
                v-slot="{ navigate }"
                :to="`/shelves/${(data as ShelfPlan).id}/check`"
                custom
              >
                <Button
                  type="button"
                  text
                  label="Check"
                  :aria-label="`Check shelf ${(data as ShelfPlan).position}: scan its books`"
                  @click="navigate"
                />
              </RouterLink>
              <Button
                type="button"
                text
                label="Edit"
                :aria-label="`Edit shelf ${(data as ShelfPlan).position}`"
                @click="editShelf(data as ShelfPlan)"
              />
              <Button
                type="button"
                text
                severity="danger"
                label="Remove"
                :aria-label="`Remove shelf ${(data as ShelfPlan).position}`"
                @click="removeShelf(data as ShelfPlan)"
              />
            </div>
          </template>
        </Column>
      </DataTable>
    </PagePanel>

    <Dialog v-model:visible="newCaseOpen" modal header="Add a bookcase" class="w-full max-w-2xl">
      <form :id="`${id}-case`" class="flex flex-col gap-4" @submit.prevent="createCase">
        <div class="grid gap-4 sm:grid-cols-[2fr_1fr]">
          <FormField
            label="Name"
            :for="`${id}-name`"
            hint="Where it is: Living room, left"
            required
          >
            <InputText :id="`${id}-name`" v-model="newCase.name" maxlength="100" required />
          </FormField>
          <FormField label="Shelves" :for="`${id}-count`" hint="Each can be changed after">
            <InputNumber
              v-model="newCase.shelves"
              :input-id="`${id}-count`"
              :min="1"
              :max="20"
              show-buttons
              button-layout="horizontal"
              :allow-empty="false"
              increment-button-aria-label="One shelf more"
              decrement-button-aria-label="One shelf fewer"
            />
          </FormField>
        </div>
        <ShelfFields v-model="newCase.shelf" />
        <FormField
          v-if="newCase.shelves > 1"
          label="Some shelves are another height"
          :for="`${id}-apart`"
          hint="A taller shelf at the bottom, say. The rest of each shelf is as measured above."
        >
          <ToggleSwitch v-model="newCase.apart" :input-id="`${id}-apart`" />
        </FormField>
        <PagePanel
          v-if="newCase.apart && newCase.shelves > 1"
          fieldset
          title="Heights, from the top shelf down"
        >
          <div class="grid gap-4 sm:grid-cols-3">
            <LengthField
              v-for="(height, n) in newCase.heights"
              :key="n"
              :model-value="height"
              :label="`Shelf ${n + 1}`"
              required
              @update:model-value="newCase.heights[n] = $event"
            />
          </div>
        </PagePanel>
      </form>
      <template #footer>
        <Button type="button" severity="secondary" label="Cancel" @click="newCaseOpen = false" />
        <Button
          type="submit"
          :form="`${id}-case`"
          label="Add the bookcase"
          :disabled="!newCase.name.trim() || !newShelves.every(measured)"
        />
      </template>
    </Dialog>

    <Dialog v-model:visible="caseOpen" modal header="Edit the bookcase" class="w-full max-w-lg">
      <form
        v-if="editingCase"
        :id="`${id}-edit-case`"
        class="flex flex-col gap-4"
        @submit.prevent="saveCase"
      >
        <FormField label="Name" :for="`${id}-case-name`" required>
          <InputText :id="`${id}-case-name`" v-model="editingCase.name" maxlength="100" required />
        </FormField>
        <FormField
          label="Place in the walk"
          :for="`${id}-case-position`"
          :hint="`1 is the first bookcase the shelves run along, ${bookcases.length} the last.`"
        >
          <InputNumber
            v-model="editingCase.position"
            :input-id="`${id}-case-position`"
            :min="1"
            :max="bookcases.length"
            show-buttons
            button-layout="horizontal"
            :allow-empty="false"
            increment-button-aria-label="Later in the walk"
            decrement-button-aria-label="Earlier in the walk"
          />
        </FormField>
      </form>
      <template #footer>
        <Button type="button" severity="secondary" label="Cancel" @click="caseOpen = false" />
        <Button
          type="submit"
          :form="`${id}-edit-case`"
          label="Save"
          :disabled="!editingCase?.name.trim()"
        />
      </template>
    </Dialog>

    <Dialog
      v-model:visible="shelfOpen"
      modal
      :header="shelfEdit?.title ?? ''"
      class="w-full max-w-2xl"
    >
      <form v-if="shelfEdit" :id="`${id}-shelf`" @submit.prevent="saveShelf">
        <ShelfFields v-model="shelfEdit.shelf" />
      </form>
      <template #footer>
        <Button type="button" severity="secondary" label="Cancel" @click="shelfOpen = false" />
        <Button
          type="submit"
          :form="`${id}-shelf`"
          :label="shelfEdit?.shelfId ? 'Save the shelf' : 'Add the shelf'"
          :disabled="!shelfEdit || !measured(shelfEdit.shelf)"
        />
      </template>
    </Dialog>

    <AreaDialog
      v-model:visible="areaOpen"
      :area="editingArea"
      :areas="areas"
      :bookcases="bookcases"
      @saved="savedAreas"
    />

    <Dialog
      v-model:visible="listOpen"
      modal
      :header="listing?.title ?? ''"
      class="w-full max-w-2xl"
    >
      <DataTable
        v-if="listing"
        :ref="paged.table"
        :pt="paged.pt"
        :value="listing.books"
        data-key="copyId"
        :paginator="listing.books.length > 20"
        paginator-position="both"
        :rows="20"
        @page="paged.turned"
      >
        <Column header="Book">
          <template #body="{ data }">
            <RouterLink :to="`/books/${(data as ShelfBook).bookId}`" class="row-link">{{
              (data as ShelfBook).title
            }}</RouterLink>
            <div class="font-mono text-sm">
              {{ callNumberText((data as ShelfBook).callNumber) }}
              <span v-if="(data as ShelfBook).deweyEstimated" class="text-ink-muted"
                >· Dewey {{ deweyText(data as ShelfBook) }}, estimated from its LC class</span
              >
            </div>
            <div v-if="(data as ShelfBook).onLoan" class="text-sm text-ink-muted">Out on loan</div>
          </template>
        </Column>
        <Column header="Size" body-class="whitespace-nowrap text-sm">
          <template #body="{ data }">
            {{ lengthIn((data as ShelfBook).thicknessMm, unit) }} thick,
            {{ lengthIn((data as ShelfBook).heightMm, unit) }} tall
            <div v-if="(data as ShelfBook).estimated" class="text-ink-muted">estimated</div>
          </template>
        </Column>
      </DataTable>
    </Dialog>
  </div>
</template>

<style scoped>
/* How full a shelf is, which the words beside it also say. */
.fill {
  height: 0.5rem;
  max-width: 20rem;
  border-radius: 999px;
  background: var(--color-surface-page);
  box-shadow: inset 0 0 0 1px var(--color-hairline);
}

.fill__bar {
  height: 100%;
  border-radius: inherit;
  background: var(--color-accent);
}

.fill__bar--over {
  background: var(--color-status-danger);
}
</style>
