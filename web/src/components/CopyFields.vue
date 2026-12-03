<script setup lang="ts">
import { computed, useId } from 'vue'
import {
  KitFormField,
  KitNumberField,
  KitSelect,
  KitTextField,
  KitTextarea,
} from '@jwill89/shared-components-vue'
import SelectButton from 'primevue/selectbutton'
import ToggleSwitch from 'primevue/toggleswitch'
import type { CopyInput } from '@/types'
import { acquiredAs, conditions, dustJackets } from '@/constants'

// The one copy form: where this physical book came from and what shape it is in. Brief, it is
// what a batch of copies shares: their section and whether they were bought new or used.
defineProps<{ sections?: string[] | null; brief?: boolean }>()
const copy = defineModel<CopyInput>({ required: true })

const id = useId()
const f = (name: string) => `${id}-${name}`

// The price is kept in cents, with -1 for not known; the field shows dollars or nothing.
const dollars = computed<number | undefined>({
  get: () => (copy.value.priceCents < 0 ? undefined : copy.value.priceCents / 100),
  set: (v) => {
    copy.value.priceCents = v === undefined ? -1 : Math.round(v * 100)
  },
})
</script>

<template>
  <div class="grid gap-4 md:grid-cols-2">
    <KitFormField
      :id="f('section')"
      v-slot="field"
      label="Section"
      :hint="
        brief
          ? 'Optional. The books added now go in this section.'
          : 'Where it is shelved: Fiction, Nonfiction, …'
      "
    >
      <KitTextField v-model="copy.section" v-bind="field" :list="f('sections')" />
      <datalist :id="f('sections')">
        <option v-for="s in sections ?? []" :key="s" :value="s" />
      </datalist>
    </KitFormField>
    <KitFormField :id="f('as')" v-slot="field" label="Bought" group>
      <SelectButton
        :id="field.id"
        v-model="copy.acquiredAs"
        :aria-labelledby="field.labelledBy"
        :options="acquiredAs"
        option-label="label"
        option-value="value"
        :allow-empty="false"
      />
    </KitFormField>
    <template v-if="!brief">
      <KitFormField :id="f('on')" v-slot="field" label="Acquired on">
        <KitTextField v-model="copy.acquiredOn" v-bind="field" type="date" />
      </KitFormField>
      <KitFormField
        :id="f('from')"
        v-slot="field"
        label="From"
        hint="A shop, a person, a course bookstore"
      >
        <KitTextField v-model="copy.acquiredFrom" v-bind="field" />
      </KitFormField>
      <KitFormField :id="f('price')" v-slot="field" label="Price paid">
        <KitNumberField
          v-model="dollars"
          v-bind="field"
          :min="0"
          :step="0.01"
          :format-options="{ style: 'currency', currency: 'USD' }"
        />
      </KitFormField>
      <KitFormField :id="f('condition')" v-slot="field" label="Condition">
        <KitSelect v-model="copy.condition" v-bind="field" :options="conditions" />
      </KitFormField>
      <KitFormField :id="f('jacket')" v-slot="field" label="Dust jacket">
        <KitSelect v-model="copy.dustJacket" v-bind="field" :options="dustJackets" />
      </KitFormField>
      <KitFormField :id="f('signed')" v-slot="field" label="Signed">
        <ToggleSwitch v-model="copy.signed" :input-id="field.id" />
      </KitFormField>
      <KitFormField
        :id="f('location')"
        v-slot="field"
        label="Location"
        hint="Room, bookcase, or shelf"
      >
        <KitTextField v-model="copy.location" v-bind="field" />
      </KitFormField>
      <KitFormField :id="f('notes')" v-slot="field" label="Notes" class="md:col-span-2">
        <KitTextarea v-model="copy.notes" v-bind="field" :rows="2" grow />
      </KitFormField>
    </template>
  </div>
</template>
