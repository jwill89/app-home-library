<script setup lang="ts">
import { KitButton, KitDataTable } from '@jwill89/shared-components-vue'
import type { KitColumn } from '@jwill89/shared-components-vue'
import type { Scan } from '@/types'
import { scanStatusLabel } from '@/app/format'
import BookCover from './BookCover.vue'

// The scans as they come back from the background, newest first: each with what the sources
// made of it and what can be done about it. A found book waits for the owner's Add.
defineProps<{ scans: Scan[] }>()
const emit = defineEmits<{
  add: [scan: Scan]
  want: [scan: Scan]
  remove: [scan: Scan]
  done: [scan: Scan]
  undo: [scan: Scan]
  copy: [scan: Scan]
  byHand: [scan: Scan]
}>()

const name = (s: Scan) => s.title || s.isbn13
const columns: KitColumn<Scan>[] = [
  { key: 'title', label: 'Book', rowHeader: true },
  { key: 'actions', label: 'Actions', hideLabel: true, align: 'end' },
]
</script>

<template>
  <KitDataTable :rows="scans" :columns="columns" row-key="id" label="Scanned">
    <template #cell-title="{ row }">
      <div class="flex items-start gap-3">
        <BookCover
          :cover="row.cover || null"
          :url="row.coverUrl || undefined"
          :title="name(row)"
          :width="48"
        />
        <div class="min-w-0">
          <RouterLink v-if="row.bookId" :to="`/books/${row.bookId}`" class="row-link">
            {{ name(row) }}
          </RouterLink>
          <span v-else-if="row.title" class="font-semibold">{{ row.title }}</span>
          <span v-else class="font-mono">{{ row.isbn13 }}</span>
          <div v-if="row.authors" class="text-sm font-normal text-ink-muted">
            {{ row.authors }}
          </div>
          <div
            class="text-sm font-normal"
            :class="`scans__status--${row.status.replace('_', '-')}`"
          >
            {{
              row.wantedOn && row.status !== 'pending'
                ? 'On your wishlist'
                : scanStatusLabel(row.status)
            }}
          </div>
        </div>
      </div>
    </template>
    <template #cell-actions="{ row }">
      <div class="flex flex-col items-end gap-1 md:flex-row md:justify-end">
        <KitButton
          v-if="row.status === 'found'"
          :aria-label="`Add ${name(row)}`"
          @click="emit('add', row)"
          >Add</KitButton
        >
        <KitButton
          v-if="row.status === 'found'"
          variant="quiet"
          :aria-label="`Want it: put ${name(row)} on the wishlist`"
          @click="emit('want', row)"
          >Want it</KitButton
        >
        <KitButton
          v-if="row.status === 'owned'"
          variant="quiet"
          :aria-label="
            row.wantedOn ? `Got it: put ${name(row)} in the library` : `Add a copy of ${name(row)}`
          "
          @click="emit('copy', row)"
          >{{ row.wantedOn ? 'Got it' : 'Add a copy' }}</KitButton
        >
        <KitButton
          v-if="row.status === 'not_found' || row.status === 'failed'"
          variant="quiet"
          :aria-label="`Add by hand: ${row.isbn13}`"
          @click="emit('byHand', row)"
          >Add by hand</KitButton
        >
        <KitButton
          v-if="row.status === 'added'"
          variant="quiet"
          :aria-label="`Undo: remove ${name(row)} from the library`"
          @click="emit('undo', row)"
          >Undo</KitButton
        >
        <KitButton
          v-if="row.status === 'found' || row.status === 'pending'"
          variant="quiet"
          :aria-label="`Remove ${name(row)} from the list`"
          @click="emit('remove', row)"
          >Remove</KitButton
        >
        <KitButton
          v-else-if="row.status !== 'adding'"
          variant="quiet"
          :aria-label="`Done with ${name(row)}`"
          @click="emit('done', row)"
          >Done</KitButton
        >
      </div>
    </template>
  </KitDataTable>
</template>

<style scoped>
@layer components {
  /* The words say what happened; the color only repeats it. */
  .scans__status--pending,
  .scans__status--adding,
  .scans__status--owned {
    color: var(--color-ink-muted);
  }

  .scans__status--found,
  .scans__status--added {
    color: var(--color-status-success);
  }

  .scans__status--not-found,
  .scans__status--failed {
    color: var(--color-status-danger);
  }
}
</style>
