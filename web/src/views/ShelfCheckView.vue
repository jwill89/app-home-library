<script setup lang="ts">
import { computed, onMounted, ref, useId } from 'vue'
import {
  KitAlert,
  KitButton,
  KitErrorState,
  KitFormField,
  KitLoadingState,
  KitPageHeader,
  KitPagePanel,
  KitTextField,
} from '@jwill89/shared-components-vue'
import Column from 'primevue/column'
import DataTable from 'primevue/datatable'
import { api } from '@/api/client'
import type { ShelfBook, ShelfPlan } from '@/types'
import { scanNote, type ScanNote } from '@/app/barcodes'
import { callNumberText, placeLine, today } from '@/app/format'
import { messageOf } from '@/app/problem'
import { useMissing } from '@/composables/useMissing'
import { useNotice } from '@/composables/useNotice'
import BarcodeScanner from '@/components/BarcodeScanner.vue'
import CopyGoneDialog from '@/components/CopyGoneDialog.vue'

// A shelf check: scan the books on one shelf, by their label or their ISBN, and see which the
// layout puts there that were not found, and which were found there but belong elsewhere.
// Every copy found is marked seen today.
const props = defineProps<{ id: number }>()
const notice = useNotice()
const fid = useId()

const shelf = ref<ShelfPlan | null>(null)
const loaded = ref(false)
// Why the layout couldn't be loaded.
const failed = ref('')
async function load() {
  failed.value = ''
  const { data, error } = await api.GET('/layout')
  if (error) {
    failed.value = messageOf(error)
    return
  }
  // A shelf is checked against the layout in use; with none, no book has a place to check.
  shelf.value = data.inUse ? (data.shelves?.find((s) => s.id === props.id) ?? null) : null
  loaded.value = true
}
onMounted(load)

const expected = computed(() => shelf.value?.books ?? [])
const found = ref(new Set<number>())
interface Misplaced {
  barcode: string
  title: string
  where: string
}
const elsewhere = ref<Misplaced[]>([])
const missing = computed(() => expected.value.filter((b) => !found.value.has(b.copyId)))
const title = computed(() =>
  shelf.value ? `Check ${shelf.value.bookcase}, shelf ${shelf.value.position}` : 'Shelf check',
)
const summary = computed(() =>
  loaded.value && shelf.value ? `${found.value.size} of ${expected.value.length} found` : '',
)

const note = ref<ScanNote | null>(null)
function tell(text: string, tone: ScanNote['tone']) {
  note.value = scanNote(text, tone)
  notice.scanned(note.value)
}

async function seen(copyId: number) {
  const { error } = await api.PUT('/copies/{id}/seen', {
    params: { path: { id: copyId } },
    body: { on: today() },
  })
  if (error) {
    notice.failed(error)
  }
}

async function heard(code: string) {
  const { data, error } = await api.GET('/codes/{code}', { params: { path: { code } } })
  if (error) {
    tell(messageOf(error), 'bad')
    return
  }
  if (data.kind === 'retail') {
    tell(data.message, 'bad')
    return
  }
  // A label names its copy; an ISBN, the next copy of its book this shelf still lacks.
  const here =
    data.kind === 'copy'
      ? expected.value.find((b) => b.copyId === data.copyId)
      : expected.value.find((b) => b.bookId === data.bookId && !found.value.has(b.copyId))
  if (here) {
    found.value = new Set(found.value).add(here.copyId)
    await seen(here.copyId)
    tell(`Found: ${here.title}`, 'good')
    return
  }
  if (!data.bookId) {
    tell('Not in your library', 'bad')
    return
  }
  if (data.kind === 'copy') {
    await seen(data.copyId)
    const place = await api.GET('/copies/{id}/place', { params: { path: { id: data.copyId } } })
    const where = place.data ? placeLine(place.data) : 'Somewhere else'
    elsewhere.value = [{ barcode: data.barcode, title: data.title, where }, ...elsewhere.value]
    tell(`Belongs elsewhere: ${data.title}`, 'info')
    return
  }
  tell(`Not on this shelf: ${data.title}`, 'info')
}

const typed = ref('')
const typedMissing = useMissing(() => ({
  typed: typed.value.replace(/[\s-]/g, '') ? '' : 'Type a label or an ISBN first.',
}))
function submitTyped() {
  if (!typedMissing.check()) {
    return
  }
  const code = typed.value.replace(/[\s-]/g, '')
  typed.value = ''
  // Emptied for the next, with nothing missing to say.
  typedMissing.clear()
  if (code) {
    void heard(code)
  }
}

// A book not found may be lost: the owner says so, through the one form for a copy gone.
const lostCopy = ref<ShelfBook | null>(null)
const lostOpen = computed({
  get: () => lostCopy.value !== null,
  set: (v) => {
    if (!v) {
      lostCopy.value = null
    }
  },
})
const row = (d: unknown) => d as ShelfBook
const misplaced = (d: unknown) => d as Misplaced
</script>

<template>
  <div class="mx-auto max-w-record">
    <KitPageHeader
      :title="title"
      :description="summary"
      :crumbs="[
        { label: 'Library', to: '/' },
        { label: 'Shelves', to: '/shelves' },
      ]"
    />

    <KitErrorState
      v-if="failed"
      title="Couldn't load the shelves' layout"
      :message="failed"
      @retry="load"
    />
    <KitLoadingState v-else-if="!loaded" label="Loading the shelves' layout…" />
    <KitAlert v-else-if="!shelf" tone="warning" title="This shelf has no place in a layout in use">
      On the Shelves page, suggest a layout and put it to use, then choose a shelf to check there.
    </KitAlert>

    <template v-if="shelf">
      <KitPagePanel title="Scan" class="mb-4">
        <p class="prose-text mb-3 text-sm text-ink-muted">
          Scan each book's label inside the cover, or its ISBN. Every book found is marked seen
          today; one that belongs on another shelf says where.
        </p>
        <BarcodeScanner :note="note" @code="heard" />
        <form class="mt-4 flex max-w-lg flex-col gap-2" @submit.prevent="submitTyped">
          <KitFormField
            :id="`${fid}-typed`"
            v-slot="field"
            label="Or type a label or an ISBN"
            :error="typedMissing.errors.typed"
          >
            <div class="flex gap-2">
              <KitTextField
                v-model="typed"
                v-bind="field"
                autocomplete="off"
                class="min-w-0 flex-1 font-mono"
              />
              <KitButton variant="primary" type="submit">Check it</KitButton>
            </div>
          </KitFormField>
        </form>
        <p class="sr-only" role="status" aria-live="polite">{{ note?.text }}</p>
      </KitPagePanel>

      <KitPagePanel v-if="elsewhere.length" title="Found here, belongs elsewhere" class="mb-4">
        <DataTable :value="elsewhere" data-key="barcode">
          <Column header="Book">
            <template #body="{ data }">
              <div class="font-semibold">{{ misplaced(data).title }}</div>
              <div class="font-mono text-sm">{{ misplaced(data).barcode }}</div>
            </template>
          </Column>
          <Column header="Where it belongs">
            <template #body="{ data }">{{ misplaced(data).where }}</template>
          </Column>
        </DataTable>
      </KitPagePanel>

      <KitPagePanel :title="`On this shelf: ${missing.length} not found yet`">
        <DataTable :value="expected" data-key="copyId">
          <template #empty>
            <p class="text-ink-muted">The layout puts no books on this shelf.</p>
          </template>
          <Column header="Book">
            <template #body="{ data }">
              <div class="font-semibold">{{ row(data).title }}</div>
              <div class="font-mono text-sm">
                {{ row(data).barcode }} {{ callNumberText(row(data).callNumber) }}
              </div>
              <div v-if="row(data).onLoan" class="text-sm text-ink-muted">Out on loan</div>
            </template>
          </Column>
          <Column header="Found">
            <template #body="{ data }">
              <span v-if="found.has(row(data).copyId)" class="font-semibold text-status-success"
                >Found</span
              >
              <span v-else class="text-ink-muted">Not yet</span>
            </template>
          </Column>
          <Column header="Actions" header-class="column-unlabeled">
            <template #body="{ data }">
              <div class="flex justify-end">
                <KitButton
                  v-if="!found.has(row(data).copyId) && !row(data).onLoan"
                  variant="quiet"
                  :aria-label="`It's gone: ${row(data).barcode} was not found`"
                  @click="lostCopy = row(data)"
                  >It's gone</KitButton
                >
              </div>
            </template>
          </Column>
        </DataTable>
      </KitPagePanel>
    </template>

    <CopyGoneDialog
      v-model:visible="lostOpen"
      :copy="lostCopy ? { id: lostCopy.copyId, barcode: lostCopy.barcode } : null"
      as="lost"
      @saved="load"
    />
  </div>
</template>
