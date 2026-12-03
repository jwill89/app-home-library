<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { KitCombobox, KitFormField } from '@jwill89/shared-components-vue'
import type { DocumentRow } from '@/types'

// The one way to choose a paper from the library: a word of its title, an author, or where it
// appeared, typed. Each one chosen is said and the box empties for the next.
const props = defineProps<{ papers: DocumentRow[]; label: string; hint?: string }>()
const emit = defineEmits<{ chosen: [paper: DocumentRow] }>()

const picked = ref<number | null>(null)
const matches = ref<DocumentRow[]>([])
const typed = ref('')
const options = computed(() =>
  matches.value.map((p) => ({
    value: p.id,
    label: p.title,
    line: [p.authors?.join(', '), p.published.slice(0, 4)].filter(Boolean).join(' · '),
  })),
)
function search(query: string) {
  typed.value = query
  const words = query.toLowerCase().split(/\s+/).filter(Boolean)
  matches.value = props.papers
    .filter((p) => {
      const hay = [p.title, ...(p.authors ?? []), p.container].join(' ').toLowerCase()
      return words.every((w) => hay.includes(w))
    })
    .slice(0, 8)
}

function chose(v: number | number[] | null) {
  const paper = props.papers.find((p) => p.id === v)
  if (!paper) {
    return
  }
  emit('chosen', paper)
  // Emptied once the box has taken the choice: emptied at once, it never sees a change.
  void nextTick(() => (picked.value = null))
}
</script>

<template>
  <KitFormField
    v-slot="field"
    :label="label"
    :hint="hint ?? 'Type a word of its title, an author, or the journal or book it is in.'"
  >
    <KitCombobox
      v-model="picked"
      v-bind="field"
      :options="options"
      search
      :empty-text="typed.trim() ? 'No paper in your library matches.' : 'Type to find a paper.'"
      @search="search"
      @update:model-value="chose"
    >
      <template #option="{ option }">
        <span class="min-w-0">
          <span class="block">{{ option.label }}</span>
          <span class="block text-sm text-ink-muted">{{ option.line }}</span>
        </span>
      </template>
    </KitCombobox>
  </KitFormField>
</template>
