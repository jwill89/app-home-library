<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import {
  KitDialog,
  KitFormField,
  KitNumberField,
  KitSelect,
  KitTextField,
  KitTextarea,
} from '@jwill89/shared-components-vue'
import { api } from '@/api/client'
import type { Choices, Course, CourseDetail, CourseInput } from '@/types'
import { levels, terms } from '@/constants'
import { useMissing } from '@/composables/useMissing'
import { useNotice } from '@/composables/useNotice'
import { useStaleSave } from '@/composables/useStaleSave'

// The one course form, for a new course and for changing one.
const props = defineProps<{ course?: Course | null }>()
const emit = defineEmits<{ saved: [course: CourseDetail] }>()
const open = defineModel<boolean>('visible', { required: true })
const notice = useNotice()
const stale = useStaleSave()
const id = useId()
const f = (name: string) => `${id}-${name}`

const blank = (): CourseInput => ({
  school: '',
  level: 'unknown',
  department: '',
  number: '',
  title: '',
  term: 'unknown',
  year: 0,
  instructor: '',
  notes: '',
})
const courseInput = (c: CourseInput): CourseInput => ({
  school: c.school,
  level: c.level,
  department: c.department,
  number: c.number,
  title: c.title,
  term: c.term,
  year: c.year,
  instructor: c.instructor,
  notes: c.notes,
  updatedAt: c.updatedAt,
})
const input = ref<CourseInput>(blank())
const choices = ref<Choices | null>(null)
const busy = ref(false)

watch(open, async (v) => {
  if (!v) {
    return
  }
  missing.clear()
  input.value = props.course ? courseInput(props.course) : blank()
  const { data } = await api.GET('/choices')
  choices.value = data ?? null
})

// The year is kept as 0 when not known; the field shows nothing.
const year = computed<number | undefined>({
  get: () => input.value.year || undefined,
  set: (v) => {
    input.value.year = v ?? 0
  },
})
const missing = useMissing(() => ({
  title:
    input.value.title.trim() || input.value.number.trim() ? '' : 'Give it a title or a number.',
}))

async function save() {
  if (!missing.check()) {
    return
  }
  busy.value = true
  const { data, error } = props.course
    ? await api.PUT('/courses/{id}', {
        params: { path: { id: props.course.id } },
        body: input.value,
      })
    : await api.POST('/courses', { body: input.value })
  busy.value = false
  if (error) {
    const was = props.course
    const refused =
      was &&
      stale(error, {
        latest: () => api.GET('/courses/{id}', { params: { path: { id: was.id } } }),
        load: (c) => {
          input.value = courseInput(c)
        },
        overwrite: (updatedAt) => {
          input.value.updatedAt = updatedAt
          return save()
        },
      })
    if (!refused) {
      notice.failed(error)
    }
    return
  }
  open.value = false
  emit('saved', data)
}
</script>

<template>
  <KitDialog
    v-model:open="open"
    :title="course ? 'Edit the course' : 'Add a course'"
    :submit-label="course ? 'Save the course' : 'Add the course'"
    :busy="busy"
    width="wide"
    @submit="save"
  >
    <div class="grid gap-4 md:grid-cols-2">
      <div class="grid grid-cols-[1fr_1fr] gap-4">
        <KitFormField :id="f('dept')" v-slot="field" label="Department" hint="MATH, ENGL">
          <KitTextField
            v-model="input.department"
            v-bind="field"
            :list="f('depts')"
            maxlength="40"
            autocapitalize="characters"
          />
          <datalist :id="f('depts')">
            <option v-for="d in choices?.departments ?? []" :key="d" :value="d" />
          </datalist>
        </KitFormField>
        <KitFormField :id="f('number')" v-slot="field" label="Number" hint="241, 101H">
          <KitTextField v-model="input.number" v-bind="field" maxlength="20" />
        </KitFormField>
      </div>
      <KitFormField
        :id="f('title')"
        v-slot="field"
        label="Title"
        hint="A course needs a title or a number."
        :error="missing.errors.title"
        :required="!input.number.trim()"
      >
        <KitTextField v-model="input.title" v-bind="field" maxlength="300" />
      </KitFormField>
      <div class="grid grid-cols-[1fr_1fr] gap-4">
        <KitFormField :id="f('term')" v-slot="field" label="Season">
          <KitSelect v-model="input.term" v-bind="field" :options="terms" />
        </KitFormField>
        <KitFormField :id="f('year')" v-slot="field" label="Year">
          <KitNumberField
            v-model="year"
            v-bind="field"
            :min="1900"
            :max="2100"
            :format-options="{ useGrouping: false }"
          />
        </KitFormField>
      </div>
      <KitFormField :id="f('level')" v-slot="field" label="Level">
        <KitSelect v-model="input.level" v-bind="field" :options="levels" />
      </KitFormField>
      <KitFormField :id="f('school')" v-slot="field" label="School">
        <KitTextField v-model="input.school" v-bind="field" :list="f('schools')" maxlength="200" />
        <datalist :id="f('schools')">
          <option v-for="s in choices?.schools ?? []" :key="s" :value="s" />
        </datalist>
      </KitFormField>
      <KitFormField :id="f('instructor')" v-slot="field" label="Instructor">
        <KitTextField
          v-model="input.instructor"
          v-bind="field"
          :list="f('instructors')"
          maxlength="200"
        />
        <datalist :id="f('instructors')">
          <option v-for="i in choices?.instructors ?? []" :key="i" :value="i" />
        </datalist>
      </KitFormField>
      <KitFormField :id="f('notes')" v-slot="field" label="Notes" class="md:col-span-2">
        <KitTextarea v-model="input.notes" v-bind="field" :rows="2" maxlength="5000" grow />
      </KitFormField>
    </div>
  </KitDialog>
</template>
