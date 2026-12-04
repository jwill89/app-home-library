<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import {
  KitButton,
  KitDatePicker,
  KitDialog,
  KitFormField,
  KitTextField,
  KitTextarea,
} from '@jwill89/shared-components-vue'
import { api } from '@/api/client'
import type { Loan, LoanInput } from '@/types'
import { addDays, today } from '@/app/format'
import { loanInput } from '@/app/loans'
import { useMissing } from '@/composables/useMissing'
import { useNotice } from '@/composables/useNotice'
import { useStaleSave } from '@/composables/useStaleSave'
import BookPicker from './BookPicker.vue'

// The one loan form: lending a copy, from its book's page or by choosing one here, and
// changing a loan already made.
const props = defineProps<{
  /** The loan to change; none to lend. */
  loan?: Loan | null
  /** The copy to lend; none to choose one. */
  copy?: { id: number; barcode: string } | null
}>()
const emit = defineEmits<{ saved: [loan: Loan] }>()
const open = defineModel<boolean>('visible', { required: true })
const notice = useNotice()
const stale = useStaleSave()
const id = useId()
const f = (name: string) => `${id}-${name}`

const blank = (): LoanInput => ({
  borrower: '',
  lentOn: today(),
  dueOn: '',
  returnedOn: '',
  notes: '',
})
const input = ref<LoanInput>(blank())
const copyId = ref(0)
const borrowers = ref<string[]>([])
const busy = ref(false)

watch(open, async (v) => {
  if (!v) {
    return
  }
  missing.clear()
  input.value = props.loan ? loanInput(props.loan) : blank()
  copyId.value = props.loan?.copyId ?? props.copy?.id ?? 0
  const { data } = await api.GET('/choices')
  borrowers.value = data?.borrowers ?? []
})

const header = computed(() => {
  if (props.loan) {
    return `The loan of ${props.loan.barcode}`
  }
  return props.copy ? `Lend ${props.copy.barcode}` : 'Lend a book'
})
const missing = useMissing(() => ({
  copy: copyId.value > 0 ? '' : 'Choose the copy to lend.',
  borrower: input.value.borrower.trim() ? '' : 'Say who has it.',
  lentOn: input.value.lentOn ? '' : 'Give the day it was lent.',
}))
// Typing a date is slow on a phone; the usual loans are a tap.
const dueIn = [
  { days: 14, label: 'In 2 weeks' },
  { days: 28, label: 'In 4 weeks' },
]

async function save() {
  if (!missing.check()) {
    return
  }
  busy.value = true
  const { data, error } = props.loan
    ? await api.PUT('/loans/{id}', { params: { path: { id: props.loan.id } }, body: input.value })
    : await api.POST('/copies/{id}/loans', {
        params: { path: { id: copyId.value } },
        body: input.value,
      })
  busy.value = false
  if (error) {
    const was = props.loan
    const refused =
      was &&
      stale(error, {
        latest: async () => {
          const { data: list, error: failed } = await api.GET('/loans')
          return { data: list?.loans?.find((l) => l.id === was.id), error: failed }
        },
        load: (l) => {
          input.value = loanInput(l)
        },
        overwrite: (updatedAt) => {
          input.value.updatedAt = updatedAt
          return save()
        },
      })
    if (!refused) {
      notice.failed(error)
    }
    return
  }
  open.value = false
  emit('saved', data)
}
</script>

<template>
  <KitDialog
    v-model:open="open"
    :title="header"
    :submit-label="loan ? 'Save the loan' : 'Lend it'"
    :busy="busy"
    @submit="save"
  >
    <div class="flex flex-col gap-4">
      <BookPicker
        v-if="!loan && !copy"
        v-model="copyId"
        on-shelf
        :missing="!!missing.errors.copy"
      />
      <KitFormField
        :id="f('borrower')"
        v-slot="field"
        label="Lent to"
        hint="Someone new is added to your borrowers."
        :error="missing.errors.borrower"
        required
      >
        <KitTextField
          v-model="input.borrower"
          v-bind="field"
          :list="f('borrowers')"
          maxlength="100"
          autocomplete="off"
        />
        <datalist :id="f('borrowers')">
          <option v-for="b in borrowers" :key="b" :value="b" />
        </datalist>
      </KitFormField>
      <div class="grid gap-4 sm:grid-cols-2">
        <KitFormField
          :id="f('lent')"
          v-slot="field"
          label="Lent on"
          :error="missing.errors.lentOn"
          required
          group
        >
          <KitDatePicker v-model="input.lentOn" v-bind="field" />
        </KitFormField>
        <KitFormField
          :id="f('due')"
          v-slot="field"
          label="Due back"
          hint="Optional. Past this day the loan shows as overdue."
          group
        >
          <KitDatePicker v-model="input.dueOn" v-bind="field" :min="input.lentOn" />
        </KitFormField>
      </div>
      <div class="-mt-2 flex flex-wrap gap-2">
        <KitButton
          v-for="d in dueIn"
          :key="d.days"
          variant="quiet"
          @click="input.dueOn = addDays(input.lentOn || today(), d.days)"
          >Due {{ d.label.toLowerCase() }}</KitButton
        >
      </div>
      <KitFormField
        v-if="loan"
        :id="f('returned')"
        v-slot="field"
        label="Returned on"
        hint="Empty while the copy is still out."
        group
      >
        <KitDatePicker v-model="input.returnedOn" v-bind="field" :min="input.lentOn" />
      </KitFormField>
      <KitFormField :id="f('notes')" v-slot="field" label="Notes">
        <KitTextarea v-model="input.notes" v-bind="field" :rows="2" maxlength="2000" grow />
      </KitFormField>
    </div>
  </KitDialog>
</template>
