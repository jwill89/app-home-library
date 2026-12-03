<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import Column from 'primevue/column'
import DataTable from 'primevue/datatable'
import ToggleSwitch from 'primevue/toggleswitch'
import { faPen, faPlus, faTrash } from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { api } from '@/api/client'
import { messageOf } from '@/app/problem'
import type { CourseBook, CourseDetail, DocumentRow } from '@/types'
import {
  confirm,
  KitButton,
  KitErrorState,
  KitLoadingState,
  KitPageHeader,
  KitPagePanel,
} from '@jwill89/shared-components-vue'
import { calendarDate, courseName, documentKindLabel, levelLabel, termLabel } from '@/app/format'
import { goBack } from '@/app/navigation'
import { useNotice } from '@/composables/useNotice'
import BookCover from '@/components/BookCover.vue'
import CourseCopyDialog from '@/components/CourseCopyDialog.vue'
import CourseDialog from '@/components/CourseDialog.vue'

const props = defineProps<{ id: number }>()
const router = useRouter()
const notice = useNotice()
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
      <DataTable :value="course.books ?? []" data-key="copyId">
        <template #empty>
          <p class="text-ink-muted">No books on this course yet.</p>
        </template>
        <Column
          header="Cover"
          header-class="column-unlabeled w-16 max-sm:hidden"
          body-class="max-sm:hidden"
        >
          <template #body="{ data }">
            <BookCover
              :cover="(data as CourseBook).cover"
              :title="(data as CourseBook).title"
              :width="48"
            />
          </template>
        </Column>
        <Column header="Book">
          <template #body="{ data }">
            <RouterLink :to="`/books/${(data as CourseBook).bookId}`" class="row-link">{{
              (data as CourseBook).title
            }}</RouterLink>
            <div class="text-sm text-ink-muted">{{ (data as CourseBook).authors }}</div>
            <div class="font-mono text-sm tabular">{{ (data as CourseBook).barcode }}</div>
          </template>
        </Column>
        <Column header="Required">
          <template #body="{ data }">
            <ToggleSwitch
              :model-value="(data as CourseBook).required"
              :aria-label="`${(data as CourseBook).title} was required for the course`"
              @update:model-value="setRequired(data as CourseBook, $event)"
            />
          </template>
        </Column>
        <Column header="Take off" header-class="column-unlabeled">
          <template #body="{ data }">
            <KitButton
              variant="quiet"
              class="whitespace-nowrap"
              :aria-label="`Take off the course: ${(data as CourseBook).title}`"
              @click="takeOff(data as CourseBook)"
              >Take off</KitButton
            >
          </template>
        </Column>
      </DataTable>
    </KitPagePanel>

    <KitPagePanel title="Papers" class="mt-6">
      <template #actions>
        <RouterLink v-slot="{ navigate }" :to="`/papers/new?course=${course.id}`" custom>
          <KitButton @click="navigate"
            ><template #icon><FontAwesomeIcon :icon="faPlus" /></template>Add a paper</KitButton
          >
        </RouterLink>
      </template>
      <DataTable :value="course.documents ?? []" data-key="id">
        <template #empty>
          <p class="text-ink-muted">
            No papers from this course yet: its syllabus, handouts, notes, or exams.
          </p>
        </template>
        <Column header="Paper">
          <template #body="{ data }">
            <RouterLink :to="`/papers/${(data as DocumentRow).id}`" class="row-link">{{
              (data as DocumentRow).title
            }}</RouterLink>
            <div v-if="(data as DocumentRow).authors?.length" class="text-sm text-ink-muted">
              {{ (data as DocumentRow).authors?.join(', ') }}
            </div>
          </template>
        </Column>
        <Column header="Kind">
          <template #body="{ data }">{{ documentKindLabel((data as DocumentRow).kind) }}</template>
        </Column>
        <Column header="Date" header-class="max-sm:hidden" body-class="max-sm:hidden">
          <template #body="{ data }">{{ calendarDate((data as DocumentRow).published) }}</template>
        </Column>
      </DataTable>
    </KitPagePanel>

    <CourseDialog v-model:visible="editing" :course="course" @saved="shown" />
    <CourseCopyDialog v-model:visible="adding" :course-id="course.id" @saved="shown" />
  </div>
  <div v-else class="mx-auto max-w-record">
    <KitErrorState v-if="failed" title="Couldn't load the course" :message="failed" @retry="load" />
    <KitLoadingState v-else label="Loading the course…" />
  </div>
</template>
