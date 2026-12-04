<script setup lang="ts">
import { ref, useId, watch } from 'vue'
import {
  KitDatePicker,
  KitDialog,
  KitFormField,
  KitSelect,
  KitTextField,
} from '@jwill89/shared-components-vue'
import { api } from '@/api/client'
import type { GoneInput } from '@/types'
import { goneKindLabel, today } from '@/app/format'
import { goneKinds } from '@/constants'
import { useMissing } from '@/composables/useMissing'
import { useNotice } from '@/composables/useNotice'

// The one way a copy leaves the library: how it went, the day, and a note. Its record stays,
// and it can come back.
const props = defineProps<{
  copy: { id: number; barcode: string } | null
  /** How it went, to start with: a shelf check's missing copies are lost. */
  as?: GoneInput['as']
}>()
const emit = defineEmits<{ saved: [] }>()
const open = defineModel<boolean>('visible', { required: true })
const notice = useNotice()
const id = useId()
const f = (name: string) => `${id}-${name}`

const input = ref<GoneInput>({ as: 'lost', on: today(), note: '' })
const busy = ref(false)
watch(open, (v) => {
  if (v) {
    missing.clear()
    input.value = { as: props.as ?? 'lost', on: today(), note: '' }
  }
})
const missing = useMissing(() => ({ on: input.value.on ? '' : 'Give the day it went.' }))

async function save() {
  if (!props.copy || !missing.check()) {
    return
  }
  busy.value = true
  const { error } = await api.PUT('/copies/{id}/gone', {
    params: { path: { id: props.copy.id } },
    body: input.value,
  })
  busy.value = false
  if (error) {
    notice.failed(error)
    return
  }
  notice.done(`${props.copy.barcode}: ${goneKindLabel(input.value.as).toLowerCase()}`)
  open.value = false
  emit('saved')
}
</script>

<template>
  <KitDialog
    v-model:open="open"
    :title="`${copy?.barcode ?? 'The copy'} has left the library`"
    description="Its record stays, with the day and your note, and it leaves the shelves, the labels, and the counts. You can bring it back."
    submit-label="Mark it gone"
    :busy="busy"
    @submit="save"
  >
    <div class="flex flex-col gap-4">
      <KitFormField :id="f('as')" v-slot="field" label="How it went">
        <KitSelect v-model="input.as" v-bind="field" :options="goneKinds" />
      </KitFormField>
      <KitFormField
        :id="f('on')"
        v-slot="field"
        label="When"
        :error="missing.errors.on"
        required
        group
      >
        <KitDatePicker v-model="input.on" v-bind="field" />
      </KitFormField>
      <KitFormField
        :id="f('note')"
        v-slot="field"
        label="Note"
        hint="To whom, for how much, or where"
      >
        <KitTextField v-model="input.note" v-bind="field" maxlength="500" />
      </KitFormField>
    </div>
  </KitDialog>
</template>
