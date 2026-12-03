<script setup lang="ts">
import { KitPageHeader } from '@jwill89/shared-components-vue'

// The one frame for the pages seen before signing in: the library's mark beside the page's
// title, then its own words. There is no bar or navigation to skip past, so no skip link.
defineProps<{ title: string }>()
</script>

<template>
  <main class="mx-auto flex min-h-dvh max-w-narrow flex-col justify-center gap-5 p-6">
    <!-- The column's gap sets the header apart, so it keeps none of its own below. -->
    <KitPageHeader :title="title" class="mb-0">
      <template #icon><img src="/icons/icon.svg" alt="" class="size-12" /></template>
    </KitPageHeader>
    <slot />
  </main>
</template>
