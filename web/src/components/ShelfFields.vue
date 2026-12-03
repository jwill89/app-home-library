<script setup lang="ts">
import { KitPagePanel } from '@jwill89/shared-components-vue'
import { computed } from 'vue'
import { storeToRefs } from 'pinia'
import type { ShelfInput } from '@/types'
import { shelfLacks } from '@/app/shelves'
import { useUnits } from '@/stores/units'
import LengthField from './LengthField.vue'
import UnitChoice from './UnitChoice.vue'

// The one shelf form: its inside measurements and its corner braces, typed in inches or
// centimeters and kept in millimeters. Sent unmeasured, it says beside each length what it lacks.
const props = defineProps<{ missing?: boolean }>()
const shelf = defineModel<ShelfInput>({ required: true })
const { unit } = storeToRefs(useUnits())
const lacks = computed(() =>
  props.missing ? shelfLacks(shelf.value, unit.value) : { width: '', height: '', depth: '' },
)
</script>

<template>
  <div class="flex flex-col gap-4">
    <UnitChoice />
    <div class="grid gap-4 sm:grid-cols-3">
      <LengthField
        v-model="shelf.widthMm"
        label="Width"
        hint="Inside the sides"
        :error="lacks.width"
        required
      />
      <LengthField
        v-model="shelf.heightMm"
        label="Height"
        hint="Clear space above the shelf"
        :error="lacks.height"
        required
      />
      <LengthField
        v-model="shelf.depthMm"
        label="Depth"
        hint="Front to back"
        :error="lacks.depth"
        required
      />
    </div>
    <KitPagePanel :level="3" fieldset title="Corner braces">
      <p class="prose-text mb-3 text-sm text-ink-muted">
        Blocks under the shelf above, at both ends, that only shorter books fit beneath. Leave them
        empty for a shelf without.
      </p>
      <div class="grid gap-4 sm:grid-cols-2">
        <LengthField
          v-model="shelf.braceHeightMm"
          label="Brace height"
          hint="How far it hangs down"
        />
        <LengthField
          v-model="shelf.braceWidthMm"
          label="Brace width"
          hint="How far in from the side"
        />
      </div>
    </KitPagePanel>
  </div>
</template>
