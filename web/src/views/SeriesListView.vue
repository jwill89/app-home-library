<script setup lang="ts">
import { KitDataTable, KitPageHeader } from '@jwill89/shared-components-vue'
import type { KitColumn } from '@jwill89/shared-components-vue'
import { computed, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import type { Series } from '@/types'
import { below } from '@/app/columns'
import { numberRanges } from '@/app/format'
import { useNotice } from '@/composables/useNotice'
import LibraryTabs from '@/components/LibraryTabs.vue'

// Every series the library has a volume of: what is had, what is wanted, the numbers missing
// between, and the next. Each opens its own page, where its books are looked after.
const notice = useNotice()

const series = ref<Series[]>([])
const loaded = ref(false)
onMounted(async () => {
  const { data, error } = await api.GET('/series')
  if (error) {
    notice.failed(error)
    return
  }
  series.value = data.series ?? []
  loaded.value = true
})

const summary = computed(() => {
  if (!loaded.value) {
    return ''
  }
  const n = series.value.length
  const gaps = series.value.filter((s) => s.gaps?.length).length
  return [`${n} series`, gaps ? `${gaps} with gaps` : ''].filter(Boolean).join(' · ')
})
const columns: KitColumn<Series>[] = [
  { key: 'name', label: 'Series', rowHeader: true },
  {
    key: 'had',
    label: 'Have',
    hideBelow: below.md,
    text: (s) => numberRanges(s.had) || `${String(s.books)} unnumbered`,
  },
  { key: 'gaps', label: 'Missing' },
  { key: 'next', label: 'Next', hideBelow: below.sm },
]
</script>

<template>
  <div class="mx-auto max-w-page">
    <LibraryTabs />
    <KitPageHeader title="Series" :description="summary" />

    <KitDataTable
      class="@container"
      :rows="series"
      :columns="columns"
      row-key="id"
      label="Series"
      :page-size="50"
      pages-above
      :loading="!loaded"
      empty-title="No series yet"
    >
      <template #cell-name="{ row }">
        <RouterLink :to="`/series/${row.id}`" class="row-link">{{ row.name }}</RouterLink>
        <div v-if="row.had?.length" class="text-sm font-normal text-ink-muted @table-md:hidden">
          Have {{ numberRanges(row.had) }}
        </div>
      </template>
      <template #cell-gaps="{ row }">
        <span v-if="row.gaps?.length" class="font-semibold">{{ numberRanges(row.gaps) }}</span>
        <span v-else class="text-ink-muted">None</span>
        <div v-if="row.wanted?.length" class="text-sm text-ink-muted">
          Wanted: {{ numberRanges(row.wanted) }}
        </div>
      </template>
    </KitDataTable>
  </div>
</template>
