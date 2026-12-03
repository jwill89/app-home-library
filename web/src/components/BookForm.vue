<script setup lang="ts">
import { computed, useId } from 'vue'
import {
  KitButton,
  KitFormField,
  KitIconButton,
  KitNumberField,
  KitTextField,
  KitTextarea,
} from '@jwill89/shared-components-vue'
import Rating from 'primevue/rating'
import Select from 'primevue/select'
import SelectButton from 'primevue/selectbutton'
import { faPlus, faXmark } from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import type { BookInput, Choices } from '@/types'
import { categories, formats, readStatuses, roles } from '@/constants'
import { sourceLabel } from '@/app/format'
import PagePanel from './PagePanel.vue'
import TagInput from './TagInput.vue'
import LengthField from './LengthField.vue'
import UnitChoice from './UnitChoice.vue'

// The one book form, for adding and for editing. It edits the model in place; the page
// decides what to send.
defineProps<{ choices?: Choices | null }>()
const book = defineModel<BookInput>({ required: true })

const id = useId()
const f = (name: string) => `${id}-${name}`

// Cleared, a category is worked out again from the details: the server keeps it empty.
const category = computed({
  get: () => book.value.category,
  set: (v: BookInput['category'] | null) => (book.value.category = v ?? ''),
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
    <PagePanel fieldset title="The book">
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
          <Select
            v-model="person.role"
            :options="roles"
            option-label="label"
            option-value="value"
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
          'Left blank, it is worked out: a textbook while a copy is on a course, else from the details.'
        "
        class="mt-4"
        group
      >
        <Select
          v-model="category"
          :input-id="field.id"
          :aria-labelledby="field.labelledBy"
          :options="[...categories]"
          option-label="label"
          option-value="value"
          placeholder="Worked out from the details"
          show-clear
        />
      </KitFormField>
    </PagePanel>

    <PagePanel fieldset title="This edition">
      <div class="grid gap-4 md:grid-cols-3">
        <KitFormField :id="f('isbn')" v-slot="field" label="ISBN">
          <KitTextField v-model="book.isbn" v-bind="field" inputmode="numeric" class="font-mono" />
        </KitFormField>
        <KitFormField :id="f('format')" v-slot="field" label="Format" :hint="from('format')" group>
          <Select
            v-model="book.format"
            :input-id="field.id"
            :aria-labelledby="field.labelledBy"
            :options="formats"
            option-label="label"
            option-value="value"
          />
        </KitFormField>
        <KitFormField :id="f('pages')" v-slot="field" label="Pages" :hint="from('pages')">
          <KitNumberField
            v-model="book.pages"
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
    </PagePanel>

    <PagePanel fieldset title="Reading">
      <div class="grid gap-4 md:grid-cols-2">
        <KitFormField :id="f('status')" v-slot="field" label="Status" group>
          <SelectButton
            :id="field.id"
            v-model="book.readStatus"
            :aria-labelledby="field.labelledBy"
            :options="readStatuses"
            option-label="label"
            option-value="value"
            :allow-empty="false"
          />
        </KitFormField>
        <KitFormField
          v-if="book.readStatus === 'reading'"
          :id="f('page')"
          v-slot="field"
          label="Page reached"
        >
          <KitNumberField
            v-model="book.currentPage"
            v-bind="field"
            :min="0"
            :format-options="{ useGrouping: false }"
          />
        </KitFormField>
        <KitFormField :id="f('started')" v-slot="field" label="Started">
          <KitTextField v-model="book.startedOn" v-bind="field" type="date" />
        </KitFormField>
        <KitFormField :id="f('finished')" v-slot="field" label="Finished">
          <KitTextField v-model="book.finishedOn" v-bind="field" type="date" />
        </KitFormField>
        <KitFormField :id="f('rating')" v-slot="field" label="Rating" group>
          <Rating
            :id="field.id"
            v-model="book.rating"
            role="radiogroup"
            :aria-labelledby="field.labelledBy"
          />
        </KitFormField>
      </div>
      <KitFormField :id="f('notes')" v-slot="field" label="Notes" class="mt-4">
        <KitTextarea v-model="book.notes" v-bind="field" :rows="3" grow />
      </KitFormField>
    </PagePanel>
  </div>
</template>
