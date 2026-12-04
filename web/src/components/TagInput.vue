<script setup lang="ts">
import { computed } from 'vue'
import { KitTagInput } from '@jwill89/shared-components-vue'
import { faPlus, faXmark } from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'

// A list of names typed one at a time, on the kit's tag input: Enter or a comma adds one, each
// shows as a chip with its Remove button, and the names already in use are offered once
// something is typed, since they come in A to Z order rather than by likelihood. A name already
// there in other capitals isn't added again, and a list sent as none (null) starts empty. It
// takes a field's binding as the kit's controls do.
const props = defineProps<{
  suggestions?: string[]
  placeholder?: string
  id?: string
  describedBy?: string
  invalid?: boolean
}>()
const model = defineModel<string[] | null>({ required: true })

const names = computed({
  get: () => model.value ?? [],
  set: (next: string[]) => {
    model.value = next
  },
})

/** What was typed, trimmed, or the name already there that it matches whatever its capitals. */
function kept(typed: string): string {
  const name = typed.trim()
  return names.value.find((had) => had.toLowerCase() === name.toLowerCase()) ?? name
}
</script>

<template>
  <KitTagInput
    :id="props.id"
    v-model="names"
    :described-by="props.describedBy"
    :invalid="props.invalid"
    :placeholder="props.placeholder"
    :suggestions="props.suggestions ?? []"
    :suggest-after="1"
    :normalize="kept"
  >
    <template #remove-icon><FontAwesomeIcon :icon="faXmark" /></template>
    <template #add-icon><FontAwesomeIcon :icon="faPlus" /></template>
  </KitTagInput>
</template>
