<script setup lang="ts">
import { useId } from 'vue'
import { KitFormField } from '@jwill89/shared-components-vue'
import { storeToRefs } from 'pinia'
import SelectButton from 'primevue/selectbutton'
import { unitOptions } from '@/constants'
import { useUnits } from '@/stores/units'

// The one choice of unit, imperial or metric, offered beside wherever lengths are typed.
const { unit } = storeToRefs(useUnits())
const id = useId()
</script>

<template>
  <KitFormField :id="`${id}-unit`" v-slot="field" label="Measure in" group>
    <SelectButton
      :id="field.id"
      v-model="unit"
      :aria-labelledby="field.labelledBy"
      :options="unitOptions"
      option-label="label"
      option-value="value"
      :allow-empty="false"
    />
  </KitFormField>
</template>
