<script setup lang="ts">
import { computed, onMounted, ref, useId, watch } from 'vue'
import Select from 'primevue/select'
import { faBookArrowRight } from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { api } from '@/api/client'
import type { Borrower, BorrowerInput, Loan } from '@/types'
import {
  KitButton,
  KitDataTable,
  KitDialog,
  KitFormField,
  KitPageHeader,
  KitPagePanel,
  KitTextField,
  KitTextarea,
  confirm,
} from '@jwill89/shared-components-vue'
import type { KitColumn } from '@jwill89/shared-components-vue'
import { below } from '@/app/columns'
import { useFeed } from '@/composables/useFeed'
import { calendarDate } from '@/app/format'
import { loanLine, overdueBy } from '@/app/loans'
import { useReturnLoan } from '@/composables/useReturnLoan'
import { useMissing } from '@/composables/useMissing'
import { useNotice } from '@/composables/useNotice'
import { useStaleSave } from '@/composables/useStaleSave'
import BookCover from '@/components/BookCover.vue'
import LateNote from '@/components/LateNote.vue'
import LoanDialog from '@/components/LoanDialog.vue'
import LoansCalendar from '@/components/LoansCalendar.vue'

const notice = useNotice()
const stale = useStaleSave()
const id = useId()

const loans = ref<Loan[]>([])
const borrowers = ref<Borrower[]>([])
const loaded = ref(false)

async function load() {
  const [l, b] = await Promise.all([api.GET('/loans'), api.GET('/borrowers')])
  if (l.error) {
    notice.failed(l.error)
    return
  }
  if (b.error) {
    notice.failed(b.error)
    return
  }
  loans.value = l.data.loans ?? []
  borrowers.value = b.data.borrowers ?? []
  loaded.value = true
}
onMounted(load)
// A copy lent or brought back, here or on another device.
useFeed(['loan'], () => load())

// The longest overdue first, then by the day each is due, the soonest first and one with no
// due day last; then the earliest lent.
const out = computed(() =>
  loans.value
    .filter((l) => !l.returnedOn)
    .map((l) => ({ ...l, late: overdueBy(l) }))
    .sort(
      (a, b) =>
        b.late - a.late ||
        (a.dueOn || '9999').localeCompare(b.dueOn || '9999') ||
        a.lentOn.localeCompare(b.lentOn),
    ),
)
const overdue = computed(() => out.value.filter((l) => l.late > 0).length)
const summary = computed(() => {
  if (!loaded.value) {
    return ''
  }
  if (!out.value.length) {
    return 'Every copy is on the shelf'
  }
  const parts = [`${out.value.length} out`]
  if (overdue.value) {
    parts.push(`${overdue.value} overdue`)
  }
  return parts.join(' · ')
})

type OutLoan = (typeof out.value)[number]
const outColumns: KitColumn<OutLoan>[] = [
  { key: 'title', label: 'Book', rowHeader: true },
  { key: 'borrower', label: 'Lent to', hideBelow: below.md },
  { key: 'lentOn', label: 'Lent on', hideBelow: below.lg, text: (l) => calendarDate(l.lentOn) },
  { key: 'dueOn', label: 'Due back', hideBelow: below.md },
  { key: 'actions', label: 'Actions', hideLabel: true, align: 'end' },
]

const borrowerColumns: KitColumn<Borrower>[] = [
  { key: 'name', label: 'Name', rowHeader: true },
  { key: 'out', label: 'Has now' },
  { key: 'loans', label: 'Loans', hideBelow: below.sm },
  { key: 'actions', label: 'Actions', hideLabel: true, align: 'end' },
]

const ALL = 0
const who = ref(ALL)
const history = computed(() =>
  loans.value.filter((l) => l.returnedOn && (who.value === ALL || l.borrowerId === who.value)),
)
// Another borrower's loans are another list, read from its first page.
const historyPage = ref(1)
watch(who, () => (historyPage.value = 1))
const historyColumns: KitColumn<Loan>[] = [
  { key: 'title', label: 'Book', rowHeader: true },
  { key: 'borrower', label: 'Lent to', hideBelow: below.md },
  { key: 'lentOn', label: 'Lent on', hideBelow: below.lg, text: (l) => calendarDate(l.lentOn) },
  {
    key: 'returnedOn',
    label: 'Returned',
    hideBelow: below.md,
    text: (l) => calendarDate(l.returnedOn),
  },
  { key: 'actions', label: 'Actions', hideLabel: true, align: 'end' },
]
const whoOptions = computed(() => [
  { value: ALL, label: 'Everyone' },
  ...borrowers.value.map((b) => ({ value: b.id, label: b.name })),
])

// One loan dialog lends a book or changes a loan.
const loanOpen = ref(false)
const editing = ref<Loan | null>(null)
function lend() {
  editing.value = null
  loanOpen.value = true
}
function editLoan(l: Loan) {
  editing.value = l
  loanOpen.value = true
}
async function saved() {
  await load()
}

const returned = useReturnLoan(load)

async function removeLoan(l: Loan) {
  const sure = await confirm({
    title: `Remove this loan from the history?`,
    message: `The record of ${l.barcode} lent to ${l.borrower} on ${calendarDate(l.lentOn)} is deleted. The copy and the borrower stay.`,
    confirmLabel: 'Remove the loan',
    cancelLabel: 'Keep it',
    danger: true,
  })
  if (!sure) {
    return
  }
  const { error } = await api.DELETE('/loans/{id}', { params: { path: { id: l.id } } })
  if (error) {
    notice.failed(error)
    return
  }
  await load()
}

const borrowerOpen = ref(false)
const borrower = ref<{ id: number; input: BorrowerInput } | null>(null)
const borrowerInput = (b: Borrower): BorrowerInput => ({
  name: b.name,
  contact: b.contact,
  notes: b.notes,
  updatedAt: b.updatedAt,
})
function editBorrower(b: Borrower) {
  borrower.value = { id: b.id, input: borrowerInput(b) }
  borrowerMissing.clear()
  borrowerOpen.value = true
}
const borrowerMissing = useMissing(() => ({
  name: borrower.value?.input.name.trim() ? '' : 'Give their name.',
}))
const savingBorrower = ref(false)
async function saveBorrower() {
  if (!borrower.value || !borrowerMissing.check()) {
    return
  }
  const { id: bid, input } = borrower.value
  savingBorrower.value = true
  const { error } = await api.PUT('/borrowers/{id}', { params: { path: { id: bid } }, body: input })
  savingBorrower.value = false
  if (error) {
    const refused = stale(error, {
      latest: async () => {
        const { data, error: failed } = await api.GET('/borrowers')
        return { data: data?.borrowers?.find((b) => b.id === bid), error: failed }
      },
      load: (b) => {
        borrower.value = { id: bid, input: borrowerInput(b) }
      },
      overwrite: (updatedAt) => {
        input.updatedAt = updatedAt
        return saveBorrower()
      },
    })
    if (!refused) {
      notice.failed(error)
    }
    return
  }
  borrowerOpen.value = false
  await load()
}

async function removeBorrower(b: Borrower) {
  if (b.out > 0) {
    notice.failed(
      new Error(
        `${b.name} still has ${b.out === 1 ? 'a copy' : `${b.out} copies`}. Mark it returned first.`,
      ),
    )
    return
  }
  const past = b.loans === 1 ? 'their one past loan' : `their ${b.loans} past loans`
  const sure = await confirm({
    title: `Remove ${b.name}?`,
    message: `${b.name} and ${past} are deleted from the history. Your copies stay.`,
    confirmLabel: `Remove ${b.name}`,
    cancelLabel: 'Keep it',
    danger: true,
  })
  if (!sure) {
    return
  }
  const { error } = await api.DELETE('/borrowers/{id}', { params: { path: { id: b.id } } })
  if (error) {
    notice.failed(error)
    return
  }
  if (who.value === b.id) {
    who.value = ALL
  }
  await load()
}
</script>

<template>
  <div class="mx-auto max-w-page">
    <KitPageHeader title="Loans" :description="summary">
      <template #actions>
        <KitButton variant="primary" @click="lend"
          ><template #icon><FontAwesomeIcon :icon="faBookArrowRight" /></template>Lend a
          book</KitButton
        >
      </template>
    </KitPageHeader>

    <KitPagePanel title="Out now">
      <KitDataTable
        class="@container"
        :rows="out"
        :columns="outColumns"
        row-key="id"
        label="Out now"
        :loading="!loaded"
        empty-title="Every copy is on the shelf"
      >
        <template #cell-title="{ row }">
          <div class="flex items-start gap-3">
            <BookCover :cover="row.cover" :title="row.title" :width="48" class="max-sm:hidden" />
            <div class="min-w-0">
              <RouterLink :to="`/books/${row.bookId}`" class="row-link">{{ row.title }}</RouterLink>
              <div class="text-sm font-normal text-ink-muted">{{ row.authors }}</div>
              <div class="font-mono text-sm font-normal tabular">{{ row.barcode }}</div>
              <!-- Where the table is narrow the loan folds under its book, as the author does in the
                   library. -->
              <div class="text-sm font-normal @table-md:hidden">{{ loanLine(row) }}</div>
              <LateNote v-if="row.late" :days="row.late" class="font-normal @table-md:hidden" />
            </div>
          </div>
        </template>
        <template #cell-dueOn="{ row }">
          <span v-if="row.dueOn">{{ calendarDate(row.dueOn) }}</span>
          <span v-else class="text-ink-muted">No date</span>
          <div v-if="row.late"><LateNote :days="row.late" /></div>
        </template>
        <template #cell-actions="{ row }">
          <div class="flex flex-col items-end gap-1 md:flex-row md:justify-end">
            <KitButton
              :aria-label="`${row.barcode} is back: mark it returned today`"
              @click="returned(row)"
              >Returned</KitButton
            >
            <KitButton
              variant="quiet"
              :aria-label="`Edit the loan of ${row.barcode}`"
              @click="editLoan(row)"
              >Edit</KitButton
            >
          </div>
        </template>
      </KitDataTable>
    </KitPagePanel>

    <KitPagePanel title="Borrowers" class="mt-6">
      <KitDataTable
        :rows="borrowers"
        :columns="borrowerColumns"
        row-key="id"
        label="Borrowers"
        :loading="!loaded"
        empty-title="No one yet"
        empty-message="A borrower is added the first time you lend them a book."
      >
        <template #cell-name="{ row }">
          {{ row.name }}
          <div v-if="row.contact" class="text-sm font-normal text-ink-muted break-all">
            {{ row.contact }}
          </div>
        </template>
        <template #cell-out="{ row }">
          <span class="tabular">{{ row.out }}</span>
        </template>
        <template #cell-loans="{ row }">
          <span class="tabular">{{ row.loans }}</span>
        </template>
        <template #cell-actions="{ row }">
          <div class="flex flex-col items-end gap-1 md:flex-row md:justify-end">
            <KitButton variant="quiet" :aria-label="`Edit ${row.name}`" @click="editBorrower(row)"
              >Edit</KitButton
            >
            <KitButton
              variant="quiet"
              :aria-label="`Remove ${row.name}`"
              @click="removeBorrower(row)"
              >Remove</KitButton
            >
          </div>
        </template>
      </KitDataTable>
    </KitPagePanel>

    <KitPagePanel title="History" class="mt-6">
      <template v-if="borrowers.length" #actions>
        <Select
          v-model="who"
          :options="whoOptions"
          option-label="label"
          option-value="value"
          aria-label="Whose loans"
        />
      </template>
      <KitDataTable
        v-model:page="historyPage"
        class="@container"
        :rows="history"
        :columns="historyColumns"
        row-key="id"
        label="History"
        :page-size="25"
        pages-above
        :loading="!loaded"
        empty-title="No loans have come back yet"
      >
        <template #cell-title="{ row }">
          <RouterLink :to="`/books/${row.bookId}`" class="row-link">{{ row.title }}</RouterLink>
          <div class="font-mono text-sm font-normal tabular">{{ row.barcode }}</div>
          <div class="text-sm font-normal @table-md:hidden">{{ loanLine(row) }}</div>
          <div class="text-sm font-normal @table-md:hidden">
            Returned {{ calendarDate(row.returnedOn) }}
          </div>
        </template>
        <template #cell-actions="{ row }">
          <div class="flex flex-col items-end gap-1 md:flex-row md:justify-end">
            <KitButton
              variant="quiet"
              :aria-label="`Edit the loan of ${row.barcode} to ${row.borrower}`"
              @click="editLoan(row)"
              >Edit</KitButton
            >
            <KitButton
              variant="quiet"
              :aria-label="`Remove the loan of ${row.barcode} to ${row.borrower}`"
              @click="removeLoan(row)"
              >Remove</KitButton
            >
          </div>
        </template>
      </KitDataTable>
    </KitPagePanel>

    <LoanDialog v-model:visible="loanOpen" :loan="editing" @saved="saved" />

    <KitDialog
      v-model:open="borrowerOpen"
      :title="borrower ? `Edit ${borrower.input.name || 'the borrower'}` : ''"
      submit-label="Save"
      :busy="savingBorrower"
      @submit="saveBorrower"
    >
      <template v-if="borrower">
        <KitFormField
          :id="`${id}-name`"
          v-slot="field"
          label="Name"
          :error="borrowerMissing.errors.name"
          required
        >
          <KitTextField v-model="borrower.input.name" v-bind="field" maxlength="100" />
        </KitFormField>
        <KitFormField
          :id="`${id}-contact`"
          v-slot="field"
          label="How to reach them"
          hint="A phone number or an email address"
        >
          <KitTextField v-model="borrower.input.contact" v-bind="field" maxlength="200" />
        </KitFormField>
        <KitFormField :id="`${id}-notes`" v-slot="field" label="Notes">
          <KitTextarea
            v-model="borrower.input.notes"
            v-bind="field"
            :rows="2"
            maxlength="2000"
            grow
          />
        </KitFormField>
      </template>
    </KitDialog>
    <LoansCalendar class="mt-6" />
  </div>
</template>
