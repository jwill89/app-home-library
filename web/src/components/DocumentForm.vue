<script setup lang="ts">
import { computed, ref, useId, useTemplateRef } from 'vue'
import {
  KitAlert,
  KitButton,
  KitFormField,
  KitPagePanel,
  KitTextField,
  KitTextarea,
} from '@jwill89/shared-components-vue'
import Select from 'primevue/select'
import { faFileImport, faMagnifyingGlass } from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { api } from '@/api/client'
import type { Course, DocumentFill, DocumentInput } from '@/types'
import { containerLabel, courseLabel, paperDetailLabel } from '@/app/format'
import { documentKinds } from '@/constants'
import { messageOf } from '@/app/problem'
import { useMissing } from '@/composables/useMissing'
import DoiSearchDialog from './DoiSearchDialog.vue'
import TagInput from './TagInput.vue'

// The one document form. A DOI fills in what Crossref knows, and only what is still blank,
// and adds the subjects OpenAlex gives it; so does a citation exported from a library's
// database, as RIS, with its subject terms. Either brings an abstract where it has one.
// Nothing the owner typed is replaced.
const props = defineProps<{ courses?: Course[] | null }>()
const doc = defineModel<DocumentInput>({ required: true })
const id = useId()
const f = (name: string) => `${id}-${name}`

const hints: Partial<Record<DocumentInput['kind'], string>> = {
  article: 'Or the magazine or site it appeared in',
  chapter: 'The book the chapter is in',
  review: 'The journal the review appeared in',
}
const container = computed(() => ({
  label: containerLabel(doc.value.kind),
  hint: hints[doc.value.kind] ?? 'A journal, a book, or a site, if it has one',
}))
const courseOptions = computed(() => [
  { value: 0, label: 'No course' },
  ...(props.courses ?? []).map((c) => ({
    value: c.id,
    label: courseLabel(c),
  })),
])

const looking = ref(false)
const found = ref('')
const problem = ref('')
const doiMissing = useMissing(() => ({
  doi: doc.value.doi.trim().length < 5 ? 'Type the DOI first: 10.… or its doi.org link.' : '',
}))
async function fillFromDOI() {
  if (!doiMissing.check()) {
    return
  }
  problem.value = ''
  found.value = ''
  looking.value = true
  const { data, error } = await api.POST('/lookup/doi', {
    body: { doi: doc.value.doi, document: doc.value },
  })
  looking.value = false
  if (error) {
    problem.value = messageOf(error)
    return
  }
  took(data, 'the DOI')
}

// A paper without its DOI: Crossref is searched by its title and first author, and the one
// chosen fills the form as a DOI typed does.
const searchingDOI = ref(false)
async function chosenDOI(doi: string) {
  doc.value.doi = doi
  await fillFromDOI()
}

// A record the owner exported from the library's database, signed in there with their card.
const exports = useTemplateRef<HTMLInputElement>('exports')
const reading = ref(false)
async function fillFromExport(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) {
    return
  }
  problem.value = ''
  found.value = ''
  reading.value = true
  const { data, error } = await api.POST('/lookup/citation', {
    body: { ris: await file.text(), document: doc.value },
  })
  reading.value = false
  if (error) {
    problem.value = messageOf(error)
    return
  }
  took(data, 'the export')
}

// The server fills the blanks, as it does for an import, and says which: here they are named,
// the container for what it is now that the kind is known. That is read from the paper sent
// back, since the model takes it only once the page around the form has drawn it.
function took(fill: DocumentFill, from: string) {
  doc.value = fill.document
  const filled = (fill.filled ?? []).map((f) => {
    const label = paperDetailLabel(f, fill.document.kind)
    return f === 'doi' ? label : label.toLowerCase()
  })
  found.value = filled.length
    ? `Filled in from ${from}: ${filled.join(', ')}.`
    : `Everything ${from} gives is filled in already.`
}
</script>

<template>
  <div class="flex flex-col gap-6">
    <KitPagePanel fieldset title="What it is">
      <div class="grid gap-4 md:grid-cols-2">
        <KitFormField :id="f('kind')" v-slot="field" label="Kind" group>
          <Select
            v-model="doc.kind"
            :input-id="field.id"
            :aria-labelledby="field.labelledBy"
            :options="documentKinds"
            option-label="label"
            option-value="value"
          />
        </KitFormField>
        <div class="flex min-w-0 flex-col items-start gap-1">
          <KitFormField
            :id="f('doi')"
            v-slot="field"
            label="DOI"
            hint="For an article or a chapter: 10.1038/… or its doi.org link"
            :error="doiMissing.errors.doi"
            class="self-stretch"
          >
            <div class="flex gap-2">
              <KitTextField
                v-model="doc.doi"
                v-bind="field"
                class="min-w-0 flex-1"
                maxlength="200"
              />
              <KitButton :loading="looking" aria-label="Fill in from the DOI" @click="fillFromDOI"
                ><template #icon><FontAwesomeIcon :icon="faMagnifyingGlass" /></template>Fill
                in</KitButton
              >
            </div>
          </KitFormField>
          <KitButton v-if="!doc.doi.trim()" variant="plain" @click="searchingDOI = true"
            ><template #icon><FontAwesomeIcon :icon="faMagnifyingGlass" /></template>Search for its
            DOI</KitButton
          >
        </div>
      </div>
      <div class="mt-3">
        <KitButton variant="plain" :loading="reading" @click="exports?.click()"
          ><template #icon><FontAwesomeIcon :icon="faFileImport" /></template>Fill in from a library
          export</KitButton
        >
        <input
          ref="exports"
          type="file"
          accept=".ris,application/x-research-info-systems,text/plain"
          class="hidden"
          aria-label="Choose a citation exported as RIS"
          @change="fillFromExport"
        />
        <p class="prose-text text-sm text-ink-muted">
          In your library's database, Export the record as RIS, then choose that file.
        </p>
      </div>
      <KitAlert v-if="found" tone="success" class="mt-3" live>{{ found }}</KitAlert>
      <KitAlert v-if="problem" tone="error" class="mt-3" live>{{ problem }}</KitAlert>
      <div class="mt-4 grid gap-4">
        <KitFormField :id="f('title')" v-slot="field" label="Title" required>
          <KitTextField v-model="doc.title" v-bind="field" maxlength="500" required />
        </KitFormField>
        <KitFormField
          :id="f('authors')"
          v-slot="field"
          label="Authors"
          hint="One at a time, as first name then last; Enter after each."
        >
          <TagInput v-model="doc.authors" v-bind="field" />
        </KitFormField>
        <!-- A chapter's book has editors, whom its citation names. -->
        <KitFormField
          v-if="doc.kind === 'chapter' || doc.editors?.length"
          :id="f('editors')"
          v-slot="field"
          label="The book's editors"
          hint="One at a time, as first name then last; Enter after each."
        >
          <TagInput v-model="doc.editors" v-bind="field" />
        </KitFormField>
        <KitFormField
          :id="f('subjects')"
          v-slot="field"
          label="Subjects"
          hint="What it is about. A DOI brings its keywords; add your own, Enter after each."
          class="md:col-span-2"
        >
          <TagInput v-model="doc.subjects" v-bind="field" />
        </KitFormField>
        <KitFormField
          :id="f('abstract')"
          v-slot="field"
          label="Abstract"
          hint="What it argues, as it gives it. A DOI or a library export fills it in."
        >
          <KitTextarea v-model="doc.abstract" v-bind="field" :rows="4" maxlength="20000" grow />
        </KitFormField>
      </div>
    </KitPagePanel>

    <KitPagePanel fieldset title="Where it appeared">
      <div class="grid gap-4 md:grid-cols-2">
        <KitFormField
          :id="f('container')"
          v-slot="field"
          :label="container.label"
          :hint="container.hint"
        >
          <KitTextField v-model="doc.container" v-bind="field" maxlength="300" />
        </KitFormField>
        <KitFormField
          :id="f('published')"
          v-slot="field"
          label="Date"
          hint="YYYY, YYYY-MM, or YYYY-MM-DD"
        >
          <KitTextField v-model="doc.published" v-bind="field" maxlength="10" inputmode="numeric" />
        </KitFormField>
        <div class="grid grid-cols-3 gap-4">
          <KitFormField :id="f('volume')" v-slot="field" label="Volume">
            <KitTextField v-model="doc.volume" v-bind="field" maxlength="20" />
          </KitFormField>
          <KitFormField :id="f('issue')" v-slot="field" label="Issue">
            <KitTextField v-model="doc.issue" v-bind="field" maxlength="20" />
          </KitFormField>
          <KitFormField :id="f('pages')" v-slot="field" label="Pages">
            <KitTextField v-model="doc.pages" v-bind="field" maxlength="30" />
          </KitFormField>
        </div>
        <KitFormField :id="f('publisher')" v-slot="field" label="Publisher">
          <KitTextField v-model="doc.publisher" v-bind="field" maxlength="300" />
        </KitFormField>
        <KitFormField :id="f('url')" v-slot="field" label="Link" class="md:col-span-2">
          <KitTextField v-model="doc.url" v-bind="field" type="url" maxlength="2000" />
        </KitFormField>
      </div>
    </KitPagePanel>

    <KitPagePanel fieldset title="Yours">
      <div class="grid gap-4 md:grid-cols-2">
        <KitFormField
          :id="f('course')"
          v-slot="field"
          label="Course"
          hint="The course it came from, if any"
          group
        >
          <Select
            v-model="doc.courseId"
            :input-id="field.id"
            :aria-labelledby="field.labelledBy"
            :options="courseOptions"
            option-label="label"
            option-value="value"
            filter
          />
        </KitFormField>
        <KitFormField :id="f('notes')" v-slot="field" label="Notes" class="md:col-span-2">
          <KitTextarea v-model="doc.notes" v-bind="field" :rows="3" maxlength="20000" grow />
        </KitFormField>
      </div>
    </KitPagePanel>
    <DoiSearchDialog
      v-model:visible="searchingDOI"
      :title="doc.title"
      :author="doc.authors?.[0] ?? ''"
      @chosen="chosenDOI"
    />
  </div>
</template>
