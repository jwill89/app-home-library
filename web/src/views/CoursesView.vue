<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { KitButton, KitDataTable, KitPageHeader } from '@jwill89/shared-components-vue'
import type { KitColumn } from '@jwill89/shared-components-vue'
import { faPlus } from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { api } from '@/api/client'
import type { Course, CourseDetail } from '@/types'
import { below } from '@/app/columns'
import { count, courseName, levelLabel, termLabel } from '@/app/format'
import { useNotice } from '@/composables/useNotice'
import CourseDialog from '@/components/CourseDialog.vue'

const router = useRouter()
const notice = useNotice()
const courses = ref<Course[]>([])
const loaded = ref(false)

onMounted(async () => {
  const { data, error } = await api.GET('/courses')
  if (error) {
    notice.failed(error)
    return
  }
  courses.value = data.courses ?? []
  loaded.value = true
})

const summary = computed(() => {
  if (!loaded.value || !courses.value.length) {
    return ''
  }
  const n = courses.value.length
  return count(n, 'course')
})

const adding = ref(false)
function added(c: CourseDetail) {
  void router.push(`/courses/${c.id}`)
}

// On a phone a row holds the course, its term and school under it, and its books.
const columns: KitColumn<Course>[] = [
  { key: 'name', label: 'Course', rowHeader: true, text: courseName },
  { key: 'term', label: 'When', hideBelow: below.sm, text: termLabel },
  { key: 'school', label: 'School', hideBelow: below.lg },
  { key: 'level', label: 'Level', hideBelow: below.xl, text: (c) => levelLabel(c.level) },
  { key: 'instructor', label: 'Instructor', hideBelow: below.md },
  { key: 'bookCount', label: 'Books' },
]
</script>

<template>
  <div class="mx-auto max-w-page">
    <KitPageHeader title="Courses" :description="summary">
      <template #actions>
        <KitButton variant="primary" @click="adding = true"
          ><template #icon><FontAwesomeIcon :icon="faPlus" /></template>Add a course</KitButton
        >
      </template>
    </KitPageHeader>

    <KitDataTable
      class="@container"
      :rows="courses"
      :columns="columns"
      row-key="id"
      label="Courses"
      :loading="!loaded"
      empty-title="No courses yet"
      empty-message="Add one, then put the books it used on it."
    >
      <template #cell-name="{ row }">
        <RouterLink :to="`/courses/${row.id}`" class="row-link">{{ courseName(row) }}</RouterLink>
        <div class="text-sm font-normal text-ink-muted @table-sm:hidden">{{ termLabel(row) }}</div>
        <div class="text-sm font-normal text-ink-muted @table-lg:hidden">{{ row.school }}</div>
      </template>
      <template #cell-bookCount="{ row }">
        <span class="tabular">{{ row.bookCount }}</span>
      </template>
    </KitDataTable>

    <CourseDialog v-model:visible="adding" @saved="added" />
  </div>
</template>
