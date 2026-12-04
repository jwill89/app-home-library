<script setup lang="ts">
import { KitProgress } from '@jwill89/shared-components-vue'
import { count } from '@/app/format'

// The background lookup's progress: a line, the kit's bar, and the counts under it when asked.
// The whole is a status, so a screen reader hears the line and counts change as books are done.
defineProps<{
  pending: number
  waiting: number
  done: number
  failed: number
  progress: number
  counts?: boolean
}>()
</script>

<template>
  <div role="status">
    <p class="prose-text mb-2 text-sm">
      <slot>
        Looking up {{ count(pending, 'book') }} in the background for Dewey numbers, sizes, and
        covers.
      </slot>
    </p>
    <KitProgress label="Background lookup progress" :value="progress" label-hidden>
      <template v-if="counts">
        {{ done }} done, {{ pending }} to go<template v-if="waiting"
          >, {{ waiting }} to try again later</template
        ><template v-if="failed">, {{ failed }} could not be reached</template>.
      </template>
    </KitProgress>
  </div>
</template>
