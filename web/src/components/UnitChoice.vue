<script setup lang="ts">
import { useId } from 'vue'
import { KitFormField, KitSegmentedControl } from '@jwill89/shared-components-vue'
import { storeToRefs } from 'pinia'
import { unitOptions } from '@/constants'
import { useUnits } from '@/stores/units'

// The one choice of unit, imperial or metric, offered beside wherever lengths are typed.
const { unit } = storeToRefs(useUnits())
const id = useId()
</script>

<template>
  <KitFormField :id="`${id}-unit`" v-slot="field" label="Measure in" group>
    <KitSegmentedControl v-model="unit" v-bind="field" :options="unitOptions" />
  </KitFormField>
</template>
