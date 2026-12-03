<script setup lang="ts">
import { useId } from 'vue'
import { KitFormField, KitNumberField } from '@jwill89/shared-components-vue'
import { storeToRefs } from 'pinia'
import { useLength } from '@/composables/useLength'
import { useUnits } from '@/stores/units'

// The one field for a length: typed in inches or centimeters, as the owner measures, and kept
// in whole millimeters, as most sources give lengths. Empty is 0, not known.
defineProps<{ label: string; hint?: string; error?: string; required?: boolean }>()
const mm = defineModel<number>({ required: true })
const { unit } = storeToRefs(useUnits())
const id = useId()
const value = useLength(
  () => mm.value,
  (v) => {
    mm.value = v
  },
)
</script>

<template>
  <KitFormField
    :id="id"
    v-slot="field"
    :label="`${label}, ${unit}`"
    :hint="hint"
    :error="error"
    :required="required"
  >
    <KitNumberField
      v-model="value"
      v-bind="field"
      :min="0"
      :format-options="{ maximumFractionDigits: 4, useGrouping: false }"
    />
  </KitFormField>
</template>
