<script setup lang="ts">
import { KitBadge } from '@jwill89/shared-components-vue'
import { faCircleExclamation } from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { lateLabel } from '@/app/loans'

// A loan past its due date, as the kit's badge in the error tone: the words say it, the tone and
// the mark repeat it.
defineProps<{ days: number }>()
</script>

<template>
  <KitBadge tone="error">
    <template #icon><FontAwesomeIcon :icon="faCircleExclamation" /></template>
    {{ lateLabel(days) }}
  </KitBadge>
</template>
