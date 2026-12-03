<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import {
  KitAlert,
  KitButton,
  KitCombobox,
  KitDialog,
  KitEmptyState,
  KitFormField,
  KitSelect,
} from '@jwill89/shared-components-vue'
import ToggleSwitch from 'primevue/toggleswitch'
import { faPlus } from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { api } from '@/api/client'
import type { Book, Course, CourseDetail } from '@/types'
import { copyLabel, courseLabel } from '@/app/format'
import { useMissing } from '@/composables/useMissing'
import { useNotice } from '@/composables/useNotice'
import BookPicker from './BookPicker.vue'
import CourseDialog from './CourseDialog.vue'

// The one way to put a copy on a course's list: from the course, choosing the book, or from
// the book, choosing the course (or making it).
const props = defineProps<{ courseId?: number; book?: Book | null }>()
const emit = defineEmits<{ saved: [course: CourseDetail] }>()
const open = defineModel<boolean>('visible', { required: true })
const notice = useNotice()
const id = useId()
const f = (name: string) => `${id}-${name}`

const course = ref(0)
const copyId = ref(0)
const required = ref(true)
const courses = ref<Course[]>([])
const busy = ref(false)
const making = ref(false)

watch(open, async (v) => {
  if (!v) {
    return
  }
  missing.clear()
  course.value = props.courseId ?? 0
  copyId.value = props.book?.copies?.[0]?.id ?? 0
  required.value = true
  if (props.courseId) {
    return
  }
  const { data, error } = await api.GET('/courses')
  if (error) {
    notice.failed(error)
    return
  }
  courses.value = data.courses ?? []
  course.value = courses.value[0]?.id ?? 0
})

const courseOptions = computed(() =>
  courses.value.map((c) => ({
    value: c.id,
    label: courseLabel(c),
  })),
)
// A copy that has gone cannot be put on a course.
const copyOptions = computed(() =>
  (props.book?.copies ?? [])
    .filter((c) => !c.goneAs)
    .map((c) => ({ value: c.id, label: copyLabel(c) })),
)

const missing = useMissing(() => ({
  course: course.value ? '' : 'Choose a course, or make a new one.',
  copy: copyId.value ? '' : 'Choose which copy.',
}))

function made(c: CourseDetail) {
  courses.value = [c, ...courses.value]
  course.value = c.id
}

async function save() {
  if (!missing.check()) {
    return
  }
  busy.value = true
  const { data, error } = await api.PUT('/courses/{id}/copies/{copyId}', {
    params: { path: { id: course.value, copyId: copyId.value } },
    body: { required: required.value },
  })
  busy.value = false
  if (error) {
    notice.failed(error)
    return
  }
  open.value = false
  emit('saved', data)
}
</script>

<template>
  <!-- The course form takes this one's place while it is open, rather than stacking on it. -->
  <KitDialog
    :open="open && !making"
    :title="courseId ? 'Add a book to the course' : 'Add to a course'"
    submit-label="Add it"
    :busy="busy"
    @update:open="open = $event"
    @submit="save"
  >
    <div class="flex flex-col gap-4">
      <BookPicker v-if="courseId" v-model="copyId" :missing="!!missing.errors.copy" />
      <template v-else>
        <KitFormField
          v-if="courseOptions.length"
          :id="f('course')"
          v-slot="field"
          label="Course"
          :error="missing.errors.course"
          required
        >
          <KitCombobox v-model="course" v-bind="field" :options="courseOptions" />
        </KitFormField>
        <template v-else>
          <KitEmptyState title="No courses yet" message="Make the first one." />
          <KitAlert v-if="missing.errors.course" tone="error" live>
            {{ missing.errors.course }}
          </KitAlert>
        </template>
        <div>
          <KitButton @click="making = true"
            ><template #icon><FontAwesomeIcon :icon="faPlus" /></template>A new course</KitButton
          >
        </div>
        <KitFormField
          v-if="copyOptions.length > 1"
          :id="f('copy')"
          v-slot="field"
          label="Copy"
          :error="missing.errors.copy"
          required
        >
          <KitSelect v-model="copyId" v-bind="field" :options="copyOptions" />
        </KitFormField>
      </template>
      <KitFormField
        :id="f('required')"
        v-slot="field"
        label="Required for the course"
        hint="Off for a book that was recommended or optional."
      >
        <ToggleSwitch v-model="required" :input-id="field.id" />
      </KitFormField>
    </div>
  </KitDialog>
  <CourseDialog v-model:visible="making" @saved="made" />
</template>
