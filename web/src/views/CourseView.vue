<script setup lang="ts">
import { computed, onMounted, ref, useId, watch } from 'vue'
import { useRouter } from 'vue-router'
import { faPen, faPlus, faTrash } from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { api } from '@/api/client'
import { messageOf } from '@/app/problem'
import type { CourseBook, CourseDetail, DocumentRow } from '@/types'
import {
  KitButton,
  KitDataTable,
  KitErrorState,
  KitLoadingState,
  KitPageHeader,
  KitPagePanel,
  KitSwitch,
  confirm,
} from '@jwill89/shared-components-vue'
import type { KitColumn } from '@jwill89/shared-components-vue'
import { below } from '@/app/columns'
import { calendarDate, courseName, documentKindLabel, levelLabel, termLabel } from '@/app/format'
import { goBack } from '@/app/navigation'
import { useNotice } from '@/composables/useNotice'
import BookCover from '@/components/BookCover.vue'
import CourseCopyDialog from '@/components/CourseCopyDialog.vue'
import CourseDialog from '@/components/CourseDialog.vue'

const props = defineProps<{ id: number }>()
const bookColumns: KitColumn<CourseBook>[] = [
  { key: 'cover', label: 'Cover', hideLabel: true, width: '4rem', hideBelow: below.sm },
  { key: 'title', label: 'Book', rowHeader: true },
  { key: 'required', label: 'Required' },
  { key: 'actions', label: 'Take off', hideLabel: true },
]
const paperColumns: KitColumn<DocumentRow>[] = [
  { key: 'title', label: 'Paper', rowHeader: true },
  { key: 'kind', label: 'Kind', text: (d) => documentKindLabel(d.kind) },
  {
    key: 'published',
    label: 'Date',
    hideBelow: below.sm,
    text: (d) => calendarDate(d.published),
  },
]
const router = useRouter()
const notice = useNotice()
const uid = useId()
const course = ref<CourseDetail | null>(null)
// Why the course couldn't be loaded, while none is shown. A load that fails with the course on
// the page, a change from the feed say, leaves it there and says so in a toast.
const failed = ref('')
const path = computed(() => ({ params: { path: { id: props.id } } }))

async function load() {
  failed.value = ''
  const { data, error } = await api.GET('/courses/{id}', path.value)
  if (error) {
    if (course.value) {
      notice.failed(error)
    } else {
      failed.value = messageOf(error)
    }
    return
  }
  shown(data)
}
function shown(c: CourseDetail) {
  course.value = c
  document.title = `${courseName(c)} · Home Library`
}
onMounted(load)
watch(() => props.id, load)

const name = computed(() => (course.value ? courseName(course.value) : ''))
const details = computed(() => {
  const c = course.value
  if (!c) {
    return []
  }
  return [
    { label: 'When', value: termLabel(c) },
    { label: 'School', value: c.school },
    { label: 'Level', value: levelLabel(c.level) },
    { label: 'Instructor', value: c.instructor },
  ].filter((d) => d.value)
})

const editing = ref(false)
const adding = ref(false)

async function remove() {
  const sure = await confirm({
    title: `Remove ${name.value}?`,
    message: 'The course and its list of books are deleted. The books stay in the library.',
    confirmLabel: 'Remove the course',
    cancelLabel: 'Keep it',
    danger: true,
  })
  if (!sure) {
    return
  }
  const { error } = await api.DELETE('/courses/{id}', path.value)
  if (error) {
    notice.failed(error)
    return
  }
  notice.done('Course removed')
  await goBack(router, '/courses', `/courses/${props.id}`)
}

async function setRequired(b: CourseBook, required: boolean) {
  const { data, error } = await api.PUT('/courses/{id}/copies/{copyId}', {
    params: { path: { id: props.id, copyId: b.copyId } },
    body: { required },
  })
  if (error) {
    notice.failed(error)
    return
  }
  shown(data)
}

async function takeOff(b: CourseBook) {
  const sure = await confirm({
    title: `Take ${b.title} off the course?`,
    message: `${b.barcode} is no longer listed for ${name.value}. The book stays in the library.`,
    confirmLabel: 'Take it off',
    cancelLabel: 'Keep it',
    danger: true,
  })
  if (!sure) {
    return
  }
  const { error } = await api.DELETE('/courses/{id}/copies/{copyId}', {
    params: { path: { id: props.id, copyId: b.copyId } },
  })
  if (error) {
    notice.failed(error)
    return
  }
  await load()
}
</script>

<template>
  <div v-if="course" class="mx-auto max-w-record">
    <KitPageHeader :title="name" :crumbs="[{ label: 'Courses', to: '/courses' }]">
      <template #actions>
        <KitButton @click="editing = true"
          ><template #icon><FontAwesomeIcon :icon="faPen" /></template>Edit</KitButton
        >
        <KitButton variant="quiet" @click="remove"
          ><template #icon><FontAwesomeIcon :icon="faTrash" /></template>Remove the
          course</KitButton
        >
      </template>
    </KitPageHeader>

    <dl v-if="details.length" class="detail-list">
      <template v-for="d in details" :key="d.label">
        <dt>{{ d.label }}</dt>
        <dd>{{ d.value }}</dd>
      </template>
    </dl>
    <p v-if="course.notes" class="prose-text mt-4">{{ course.notes }}</p>

    <KitPagePanel title="Books" class="mt-6">
      <template #actions>
        <KitButton @click="adding = true"
          ><template #icon><FontAwesomeIcon :icon="faPlus" /></template>Add a book</KitButton
        >
      </template>
      <KitDataTable
        :rows="course.books ?? []"
        :columns="bookColumns"
        row-key="copyId"
        label="Books"
        empty-title="No books on this course yet"
      >
        <template #cell-cover="{ row: b }">
          <BookCover :cover="b.cover" :title="b.title" :width="48" />
        </template>
        <template #cell-title="{ row: b }">
          <RouterLink :to="`/books/${b.bookId}`" class="row-link">{{ b.title }}</RouterLink>
          <div class="text-sm font-normal text-ink-muted">{{ b.authors }}</div>
          <div class="font-mono text-sm font-normal tabular">{{ b.barcode }}</div>
        </template>
        <template #cell-required="{ row: b }">
          <!-- The switch is named by a label of its own, which only a screen reader hears. -->
          <label :for="`${uid}-required-${b.bookId}`" class="sr-only"
            >{{ b.title }} was required for the course</label
          >
          <KitSwitch
            :id="`${uid}-required-${b.bookId}`"
            :model-value="b.required"
            @update:model-value="setRequired(b, $event)"
          />
        </template>
        <template #cell-actions="{ row: b }">
          <KitButton
            variant="quiet"
            class="whitespace-nowrap"
            :aria-label="`Take off the course: ${b.title}`"
            @click="takeOff(b)"
            >Take off</KitButton
          >
        </template>
      </KitDataTable>
    </KitPagePanel>

    <KitPagePanel title="Papers" class="mt-6">
      <template #actions>
        <RouterLink v-slot="{ navigate }" :to="`/papers/new?course=${course.id}`" custom>
          <KitButton @click="navigate"
            ><template #icon><FontAwesomeIcon :icon="faPlus" /></template>Add a paper</KitButton
          >
        </RouterLink>
      </template>
      <KitDataTable
        :rows="course.documents ?? []"
        :columns="paperColumns"
        row-key="id"
        label="Papers"
        empty-title="No papers from this course yet"
        empty-message="Add its syllabus, handouts, notes, or exams."
      >
        <template #cell-title="{ row: d }">
          <RouterLink :to="`/papers/${d.id}`" class="row-link">{{ d.title }}</RouterLink>
          <div v-if="d.authors?.length" class="text-sm font-normal text-ink-muted">
            {{ d.authors.join(', ') }}
          </div>
        </template>
      </KitDataTable>
    </KitPagePanel>

    <CourseDialog v-model:visible="editing" :course="course" @saved="shown" />
    <CourseCopyDialog v-model:visible="adding" :course-id="course.id" @saved="shown" />
  </div>
  <div v-else class="mx-auto max-w-record">
    <KitErrorState v-if="failed" title="Couldn't load the course" :message="failed" @retry="load" />
    <KitLoadingState v-else label="Loading the course…" />
  </div>
</template>
