<script setup lang="ts">
import { computed, useId } from 'vue'
import {
  KitButton,
  KitDatePicker,
  KitFormField,
  KitIconButton,
  KitNumberField,
  KitPagePanel,
  KitRating,
  KitSegmentedControl,
  KitSelect,
  KitTextField,
  KitTextarea,
} from '@jwill89/shared-components-vue'
import type { KitSelectOption } from '@jwill89/shared-components-vue'
import { faPlus, faXmark } from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import type { BookInput, Choices } from '@/types'
import { categories, formats, readStatuses, roles } from '@/constants'
import { sourceLabel } from '@/app/format'
import TagInput from './TagInput.vue'
import LengthField from './LengthField.vue'
import UnitChoice from './UnitChoice.vue'

// The one book form, for adding and for editing. It edits the model in place; the page
// decides what to send.
defineProps<{ choices?: Choices | null }>()
const book = defineModel<BookInput>({ required: true })

const id = useId()
const f = (name: string) => `${id}-${name}`

// A select takes no blank value, so a blank one is `none` in its list: a category left to be
// worked out again from the details, which the server keeps empty, and a format not known.
const NONE = 'none'
const categoryOptions: KitSelectOption<Exclude<BookInput['category'], ''> | typeof NONE>[] = [
  { value: NONE, label: 'Worked out from the details' },
  ...categories.map(({ value, label }) => ({ value, label })),
]
const category = computed({
  get: () => book.value.category || NONE,
  set: (v: BookInput['category'] | typeof NONE) => (book.value.category = v === NONE ? '' : v),
})
const formatOptions: KitSelectOption<Exclude<BookInput['format'], ''> | typeof NONE>[] =
  formats.map(({ value, label }) => ({ value: value || NONE, label }))
const format = computed({
  get: () => book.value.format || NONE,
  set: (v: BookInput['format'] | typeof NONE) => (book.value.format = v === NONE ? '' : v),
})

// No count is 0 on the server and an empty box here.
const pages = computed<number | undefined>({
  get: () => book.value.pages || undefined,
  set: (v) => (book.value.pages = v ?? 0),
})
const currentPage = computed<number | undefined>({
  get: () => book.value.currentPage || undefined,
  set: (v) => (book.value.currentPage = v ?? 0),
})

function from(field: string): string {
  const s = book.value.sources[field]
  return s && s !== 'owner' ? `From ${sourceLabel(s)}` : ''
}

function addPerson() {
  book.value.contributors = [...(book.value.contributors ?? []), { name: '', role: 'author' }]
}

function removePerson(i: number) {
  book.value.contributors = (book.value.contributors ?? []).filter((_, j) => j !== i)
}
</script>

<template>
  <div class="flex flex-col gap-6">
    <KitPagePanel fieldset title="The book">
      <div class="grid gap-4 md:grid-cols-2">
        <KitFormField
          :id="f('title')"
          v-slot="field"
          label="Title"
          :hint="from('title')"
          required
          class="md:col-span-2"
        >
          <KitTextField v-model="book.title" v-bind="field" required />
        </KitFormField>
        <KitFormField :id="f('subtitle')" v-slot="field" label="Subtitle" class="md:col-span-2">
          <KitTextField v-model="book.subtitle" v-bind="field" />
        </KitFormField>
      </div>
      <fieldset class="mt-4 flex min-w-0 flex-col gap-2 border-0 p-0">
        <legend class="mb-1 text-sm font-medium">People</legend>
        <div v-for="(person, i) in book.contributors ?? []" :key="i" class="flex gap-2">
          <KitTextField
            v-model="person.name"
            class="min-w-0 flex-1"
            :aria-label="`Person ${i + 1}`"
            placeholder="Name"
          />
          <KitSelect
            v-model="person.role"
            :options="roles"
            class="w-36"
            :aria-label="`Role of person ${i + 1}`"
          />
          <KitIconButton variant="plain" :label="`Remove person ${i + 1}`" @click="removePerson(i)"
            ><FontAwesomeIcon :icon="faXmark"
          /></KitIconButton>
        </div>
        <div>
          <KitButton variant="quiet" size="small" @click="addPerson"
            ><template #icon><FontAwesomeIcon :icon="faPlus" /></template>Add a person</KitButton
          >
        </div>
        <small v-if="from('contributors')" class="text-ink-muted">{{ from('contributors') }}</small>
      </fieldset>
      <div class="mt-4 grid grid-cols-[1fr_6rem] gap-4">
        <KitFormField :id="f('series')" v-slot="field" label="Series" :hint="from('series')">
          <KitTextField v-model="book.series" v-bind="field" :list="f('series-list')" />
          <datalist :id="f('series-list')">
            <option v-for="s in choices?.series ?? []" :key="s" :value="s" />
          </datalist>
        </KitFormField>
        <KitFormField :id="f('number')" v-slot="field" label="Number">
          <!-- Any keyboard: an omnibus's number is a range, 1-3, which a number pad can't type. -->
          <KitTextField v-model="book.seriesNumber" v-bind="field" />
        </KitFormField>
      </div>
      <KitFormField
        :id="f('category')"
        v-slot="field"
        label="Category"
        :hint="
          from('category') ||
          'Worked out from the details, it is a textbook while a copy is on a course, else as the rest of the details say.'
        "
        class="mt-4"
      >
        <KitSelect v-model="category" v-bind="field" :options="categoryOptions" />
      </KitFormField>
    </KitPagePanel>

    <KitPagePanel fieldset title="This edition">
      <div class="grid gap-4 md:grid-cols-3">
        <KitFormField :id="f('isbn')" v-slot="field" label="ISBN">
          <KitTextField v-model="book.isbn" v-bind="field" inputmode="numeric" class="font-mono" />
        </KitFormField>
        <KitFormField :id="f('format')" v-slot="field" label="Format" :hint="from('format')">
          <KitSelect v-model="format" v-bind="field" :options="formatOptions" />
        </KitFormField>
        <KitFormField :id="f('pages')" v-slot="field" label="Pages" :hint="from('pages')">
          <KitNumberField
            v-model="pages"
            v-bind="field"
            :min="0"
            :format-options="{ useGrouping: false }"
          />
        </KitFormField>
        <KitFormField
          :id="f('publisher')"
          v-slot="field"
          label="Publisher"
          :hint="from('publisher')"
        >
          <KitTextField v-model="book.publisher" v-bind="field" />
        </KitFormField>
        <KitFormField :id="f('place')" v-slot="field" label="Place">
          <KitTextField v-model="book.publishPlace" v-bind="field" />
        </KitFormField>
        <KitFormField
          :id="f('published')"
          v-slot="field"
          label="Published"
          :hint="from('published') || 'YYYY, YYYY-MM, or YYYY-MM-DD'"
        >
          <KitTextField v-model="book.published" v-bind="field" inputmode="numeric" />
        </KitFormField>
        <KitFormField :id="f('edition')" v-slot="field" label="Edition">
          <KitTextField v-model="book.editionStatement" v-bind="field" placeholder="1st pbk. ed." />
        </KitFormField>
        <KitFormField
          :id="f('language')"
          v-slot="field"
          label="Language"
          hint="Two letters: en, ja, fr"
        >
          <KitTextField v-model="book.language" v-bind="field" maxlength="10" />
        </KitFormField>
      </div>
      <div class="mt-4 grid gap-4 md:grid-cols-3">
        <KitFormField :id="f('ddc')" v-slot="field" label="Dewey" :hint="from('ddc')">
          <KitTextField v-model="book.ddc" v-bind="field" inputmode="decimal" class="font-mono" />
        </KitFormField>
        <KitFormField
          :id="f('lcc')"
          v-slot="field"
          label="Library of Congress class"
          :hint="from('lcc')"
        >
          <KitTextField v-model="book.lcc" v-bind="field" class="font-mono" />
        </KitFormField>
        <KitFormField :id="f('lccn')" v-slot="field" label="LCCN">
          <KitTextField v-model="book.lccn" v-bind="field" class="font-mono" />
        </KitFormField>
      </div>
      <div class="mt-4 flex flex-col gap-4">
        <UnitChoice />
        <div class="grid gap-4 sm:grid-cols-3">
          <LengthField v-model="book.heightMm" label="Height" :hint="from('heightMm')" />
          <LengthField v-model="book.widthMm" label="Width" :hint="from('widthMm')" />
          <LengthField v-model="book.thicknessMm" label="Thickness" :hint="from('thicknessMm')" />
        </div>
      </div>
      <div class="mt-4 grid gap-4 md:grid-cols-2">
        <KitFormField
          :id="f('genres')"
          v-slot="field"
          label="Genres"
          hint="Your own list. Press Enter after each."
        >
          <TagInput v-model="book.genres" v-bind="field" :suggestions="choices?.genres ?? []" />
        </KitFormField>
        <KitFormField :id="f('subjects')" v-slot="field" label="Subjects" :hint="from('subjects')">
          <TagInput v-model="book.subjects" v-bind="field" />
        </KitFormField>
      </div>
      <KitFormField
        :id="f('description')"
        v-slot="field"
        label="Description"
        :hint="from('description')"
        class="mt-4"
      >
        <KitTextarea v-model="book.description" v-bind="field" :rows="5" grow />
      </KitFormField>
    </KitPagePanel>

    <KitPagePanel fieldset title="Reading">
      <div class="grid gap-4 md:grid-cols-2">
        <KitFormField :id="f('status')" v-slot="field" label="Status" group>
          <KitSegmentedControl v-model="book.readStatus" v-bind="field" :options="readStatuses" />
        </KitFormField>
        <KitFormField
          v-if="book.readStatus === 'reading'"
          :id="f('page')"
          v-slot="field"
          label="Page reached"
        >
          <KitNumberField
            v-model="currentPage"
            v-bind="field"
            :min="0"
            :format-options="{ useGrouping: false }"
          />
        </KitFormField>
        <KitFormField :id="f('started')" v-slot="field" label="Started" group>
          <KitDatePicker v-model="book.startedOn" v-bind="field" />
        </KitFormField>
        <KitFormField :id="f('finished')" v-slot="field" label="Finished" group>
          <KitDatePicker v-model="book.finishedOn" v-bind="field" />
        </KitFormField>
        <KitFormField :id="f('rating')" v-slot="field" label="Rating" group>
          <KitRating v-model="book.rating" v-bind="field" />
        </KitFormField>
      </div>
      <KitFormField :id="f('notes')" v-slot="field" label="Notes" class="mt-4">
        <KitTextarea v-model="book.notes" v-bind="field" :rows="3" grow />
      </KitFormField>
    </KitPagePanel>
  </div>
</template>
