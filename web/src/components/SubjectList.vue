<script setup lang="ts">
import { KitBadge } from '@jwill89/shared-components-vue'

// The one way a record's subjects are shown, a book's or a document's: a badge each, under their
// heading, and nothing at all when there are none.
defineProps<{ subjects: string[] }>()
</script>

<template>
  <section v-if="subjects.length">
    <h2 class="mb-2 text-lg">Subjects</h2>
    <ul class="flex flex-wrap gap-2">
      <li v-for="s in subjects" :key="s" class="max-w-full">
        <KitBadge>{{ s }}</KitBadge>
      </li>
    </ul>
  </section>
</template>
