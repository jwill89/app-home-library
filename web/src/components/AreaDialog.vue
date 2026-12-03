<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import {
  KitButton,
  KitDialog,
  KitFormField,
  KitPagePanel,
  KitSelect,
  KitTextField,
} from '@jwill89/shared-components-vue'
import SelectButton from 'primevue/selectbutton'
import { api } from '@/api/client'
import type { Area, AreaInput, Bookcase } from '@/types'
import { areaKeyText, shelfNumbers } from '@/app/format'
import { areaKeys, categories } from '@/constants'
import { useMissing } from '@/composables/useMissing'
import { useNotice } from '@/composables/useNotice'
import { useStaleSave } from '@/composables/useStaleSave'
import LengthField from './LengthField.vue'
import TagInput from './TagInput.vue'

// The one dialog for an area: its name, the rules for which books it takes, the order they
// stand in, and its shelves. Every rule is optional; an area with none takes whatever no area
// before it does.
const props = defineProps<{ area: Area | null; areas: Area[]; bookcases: Bookcase[] }>()
const emit = defineEmits<{ saved: [areas: Area[]] }>()
const open = defineModel<boolean>('visible', { required: true })
const notice = useNotice()
const stale = useStaleSave()
const id = useId()

type Key = NonNullable<AreaInput['order']>[number]
const blank = (): AreaInput => ({
  name: '',
  position: 0,
  categories: [],
  deweyFrom: '',
  deweyTo: '',
  subject: '',
  authors: [],
  series: [],
  minHeightMm: 0,
  maxHeightMm: 0,
  order: ['subject', 'author', 'series', 'title'],
  shelfIds: [],
})
const areaForm = (a: Area): AreaInput => ({
  name: a.name,
  position: 0,
  categories: [...(a.categories ?? [])],
  deweyFrom: a.deweyFrom,
  deweyTo: a.deweyTo,
  subject: a.subject,
  authors: [...(a.authors ?? [])],
  series: [...(a.series ?? [])],
  minHeightMm: a.minHeightMm,
  maxHeightMm: a.maxHeightMm,
  order: [...(a.order ?? [])],
  shelfIds: [...(a.shelfIds ?? [])],
  updatedAt: a.updatedAt,
})
const form = ref<AreaInput>(blank())
const authors = ref<string[]>([])
const seriesNames = ref<string[]>([])
watch(open, async (now) => {
  if (!now) {
    return
  }
  missing.clear()
  form.value = props.area ? areaForm(props.area) : blank()
  const { data } = await api.GET('/choices')
  authors.value = data?.authors ?? []
  seriesNames.value = data?.series ?? []
})

const categoryOptions = categories.map((c) => ({ value: c.value, label: c.plural }))

// The order: a key a row, each used once.
const order = computed(() => form.value.order ?? [])
const keyLabel = (k: Key) => areaKeyText(k, false)
const unused = (k: Key) => areaKeys.filter((o) => o.value === k || !order.value.includes(o.value))
function setKey(i: number, k: Key) {
  const next = [...order.value]
  next[i] = k
  form.value.order = next
}
function addKey() {
  const k = areaKeys.find((o) => !order.value.includes(o.value))
  if (k) {
    form.value.order = [...order.value, k.value]
  }
}
function moveKey(i: number, by: -1 | 1) {
  const next = [...order.value]
  const [k] = next.splice(i, 1)
  if (k) {
    next.splice(i + by, 0, k)
  }
  form.value.order = next
}
function removeKey(i: number) {
  form.value.order = order.value.filter((_, j) => j !== i)
}

// The shelves, chosen bookcase by bookcase: a shelf in another area moves to this one.
const chosen = computed(() => new Set(form.value.shelfIds ?? []))
const shelvesIn = (b: Bookcase) =>
  (b.shelves ?? []).map((s) => ({ value: s.id, label: String(s.position) }))
const chosenIn = (b: Bookcase) =>
  (b.shelves ?? []).filter((s) => chosen.value.has(s.id)).map((s) => s.id)
function choose(b: Bookcase, ids: number[] | null) {
  const here = new Set((b.shelves ?? []).map((s) => s.id))
  form.value.shelfIds = [...(form.value.shelfIds ?? []).filter((s) => !here.has(s)), ...(ids ?? [])]
}
// The shelves of a bookcase in other areas, area by area: shelves 1 to 4 in Fiction.
function elsewhere(b: Bookcase): string {
  const byArea = new Map<string, number[]>()
  for (const s of b.shelves ?? []) {
    if (s.areaId && s.areaId !== props.area?.id) {
      byArea.set(s.area, [...(byArea.get(s.area) ?? []), s.position])
    }
  }
  const parts = [...byArea].map(([area, at]) => `${shelfNumbers(at)} in ${area}`)
  return parts.length ? `Already: ${parts.join('; ')}.` : ''
}

const missing = useMissing(() => ({ name: form.value.name.trim() ? '' : 'Give the area a name.' }))

const busy = ref(false)
async function save() {
  if (!missing.check()) {
    return
  }
  busy.value = true
  const a = props.area
  const { data, error } = a
    ? await api.PUT('/areas/{id}', { params: { path: { id: a.id } }, body: form.value })
    : await api.POST('/areas', { body: form.value })
  busy.value = false
  if (error) {
    const refused =
      a !== null &&
      stale(error, {
        latest: async () => {
          const { data: list, error: failed } = await api.GET('/areas')
          return { data: list?.areas?.find((x) => x.id === a.id), error: failed }
        },
        load: (latest) => {
          form.value = areaForm(latest)
        },
        overwrite: (updatedAt) => {
          form.value.updatedAt = updatedAt
          return save()
        },
      })
    if (!refused) {
      notice.failed(error)
    }
    return
  }
  open.value = false
  emit('saved', data.areas ?? [])
}
</script>

<template>
  <KitDialog
    v-model:open="open"
    :title="area ? `Edit ${area.name}` : 'Add an area'"
    :submit-label="area ? 'Save the area' : 'Add the area'"
    :busy="busy"
    width="wide"
    @submit="save"
  >
    <div class="flex flex-col gap-4">
      <KitFormField
        :id="`${id}-name`"
        v-slot="field"
        label="Name"
        hint="Nonfiction, Manga, Tall books"
        :error="missing.errors.name"
        required
      >
        <KitTextField v-model="form.name" v-bind="field" maxlength="100" />
      </KitFormField>

      <KitPagePanel :level="3" fieldset title="Which books it takes">
        <p class="prose-text mb-3 text-sm text-ink-muted">
          A book goes to the first area that takes it. Leave a rule empty to take every book; an
          area with no rules takes whatever no area before it does.
        </p>
        <div class="flex flex-col gap-4">
          <KitFormField :id="`${id}-categories`" v-slot="field" label="Categories" group>
            <SelectButton
              :id="field.id"
              v-model="form.categories"
              :options="categoryOptions"
              option-label="label"
              option-value="value"
              multiple
              :aria-labelledby="field.labelledBy"
              class="flex-wrap"
            />
          </KitFormField>
          <div class="grid gap-4 sm:grid-cols-2">
            <KitFormField
              :id="`${id}-from`"
              v-slot="field"
              label="Dewey from"
              hint="Like 500. A book without one is estimated from its LC class."
            >
              <KitTextField v-model="form.deweyFrom" v-bind="field" inputmode="decimal" />
            </KitFormField>
            <KitFormField
              :id="`${id}-to`"
              v-slot="field"
              label="Dewey to"
              hint="Like 599: takes 599.9 too."
            >
              <KitTextField v-model="form.deweyTo" v-bind="field" inputmode="decimal" />
            </KitFormField>
          </div>
          <KitFormField
            :id="`${id}-subject`"
            v-slot="field"
            label="Subject heading has"
            hint="Words in one of a book's subject headings, like World War"
          >
            <KitTextField v-model="form.subject" v-bind="field" maxlength="100" />
          </KitFormField>
          <KitFormField :id="`${id}-authors`" v-slot="field" label="By these authors">
            <TagInput
              v-model="form.authors"
              v-bind="field"
              :suggestions="authors"
              placeholder="Type a name, then Enter"
            />
          </KitFormField>
          <KitFormField :id="`${id}-series`" v-slot="field" label="In these series">
            <TagInput
              v-model="form.series"
              v-bind="field"
              :suggestions="seriesNames"
              placeholder="Type a series, then Enter"
            />
          </KitFormField>
          <div class="grid gap-4 sm:grid-cols-2">
            <LengthField v-model="form.minHeightMm" label="At least this tall" />
            <LengthField v-model="form.maxHeightMm" label="No taller than" />
          </div>
        </div>
      </KitPagePanel>

      <KitPagePanel :level="3" fieldset title="Their order on the shelves">
        <ol class="flex flex-col gap-3">
          <li v-for="(k, i) in order" :key="k" class="flex flex-wrap items-end gap-x-2">
            <KitFormField
              :id="`${id}-key-${i}`"
              v-slot="field"
              :label="i ? 'Then by' : 'Order by'"
              class="w-full sm:w-auto sm:grow"
            >
              <KitSelect
                :model-value="k"
                v-bind="field"
                :options="unused(k)"
                @update:model-value="(v) => v && setKey(i, v)"
              />
            </KitFormField>
            <KitButton
              variant="quiet"
              :aria-label="`Move ${keyLabel(k)} up`"
              :disabled="i === 0"
              @click="moveKey(i, -1)"
              >Up</KitButton
            >
            <KitButton
              variant="quiet"
              :aria-label="`Move ${keyLabel(k)} down`"
              :disabled="i === order.length - 1"
              @click="moveKey(i, 1)"
              >Down</KitButton
            >
            <KitButton
              variant="quiet"
              :aria-label="`Remove ${keyLabel(k)} from the order`"
              :disabled="order.length === 1"
              @click="removeKey(i)"
              >Remove</KitButton
            >
          </li>
        </ol>
        <KitButton class="mt-3" :disabled="order.length >= areaKeys.length" @click="addKey"
          >Then by another</KitButton
        >
      </KitPagePanel>

      <KitPagePanel :level="3" fieldset title="Its shelves">
        <p v-if="!bookcases.length" class="prose-text text-sm text-ink-muted">
          Add a bookcase first; its shelves can then be given to the area.
        </p>
        <div class="flex flex-col gap-4">
          <KitFormField
            v-for="b in bookcases"
            :id="`${id}-case-${b.id}`"
            v-slot="field"
            :key="b.id"
            :label="b.name"
            :hint="elsewhere(b) || 'Shelves numbered from the top.'"
            group
          >
            <SelectButton
              :id="field.id"
              :model-value="chosenIn(b)"
              :options="shelvesIn(b)"
              option-label="label"
              option-value="value"
              multiple
              :aria-labelledby="field.labelledBy"
              class="flex-wrap"
              @update:model-value="choose(b, $event)"
            />
          </KitFormField>
        </div>
      </KitPagePanel>
    </div>
  </KitDialog>
</template>
