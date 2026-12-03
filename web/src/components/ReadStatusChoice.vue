<script setup lang="ts">
import { computed } from 'vue'
import { KitSelect } from '@jwill89/shared-components-vue'
import type { BookRow, ReadStatus } from '@/types'
import { readStatuses } from '@/constants'
import { readStatusLabel } from '@/app/format'
import { useLibrary } from '@/stores/library'
import { useNotice } from '@/composables/useNotice'
import { useSession } from '@/stores/session'

// A book's reading status in a row of a table: a choice for the owner, kept as soon as it is
// made, and the word for a visitor.
const props = defineProps<{ book: Pick<BookRow, 'id' | 'title' | 'readStatus'> }>()
const session = useSession()
const library = useLibrary()
const notice = useNotice()

async function choose(v: ReadStatus) {
  const { error } = await library.setStatus(props.book.id, v)
  if (error) {
    notice.failed(error)
  }
}
// The row's status as one of the choices: one the list doesn't know shows none chosen.
const status = computed({
  get: () => readStatuses.find((s) => s.value === props.book.readStatus)?.value,
  set: (v) => {
    if (v) {
      void choose(v)
    }
  },
})
</script>

<template>
  <!-- Wide enough for the longest choice, so the column does not shift as one changes. -->
  <KitSelect
    v-if="session.isOwner"
    v-model="status"
    :options="readStatuses"
    :aria-label="`Reading status of ${book.title}`"
    class="min-w-31"
  />
  <span v-else class="status" :class="`status--${book.readStatus}`">{{
    readStatusLabel(book.readStatus)
  }}</span>
</template>

<style scoped>
/* The word says the status; the color only repeats it. */
.status {
  font-size: 0.875rem;
  white-space: nowrap;
}

.status--unread {
  color: var(--color-ink-muted);
}

.status--reading {
  color: var(--color-accent);
  font-weight: 600;
}

.status--read {
  color: var(--color-status-success);
}
</style>
