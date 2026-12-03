<script setup lang="ts">
import { ref, watch } from 'vue'
import {
  KitButton,
  KitDialog,
  KitErrorState,
  KitLoadingState,
} from '@jwill89/shared-components-vue'
import Column from 'primevue/column'
import DataTable from 'primevue/datatable'
import { api } from '@/api/client'
import type { DocProposal } from '@/types'
import { calendarDate, listed } from '@/app/format'
import { messageOf } from '@/app/problem'

// The search for a paper's DOI: the works Crossref matches to its title and first author, for
// the owner to choose the one it is. The form takes the DOI chosen and fills its blanks from it.
const props = defineProps<{ title: string; author: string }>()
const emit = defineEmits<{ chosen: [doi: string] }>()
const open = defineModel<boolean>('visible', { required: true })

const found = ref<DocProposal[]>([])
const searching = ref(false)
const problem = ref('')
watch(open, (now) => {
  if (now) {
    void search()
  }
})

async function search() {
  found.value = []
  problem.value = ''
  searching.value = true
  const { data, error } = await api.GET('/lookup/dois', {
    params: { query: { title: props.title, author: props.author } },
  })
  searching.value = false
  if (error) {
    problem.value = messageOf(error)
    return
  }
  found.value = data.candidates ?? []
}

const paper = (d: unknown) => d as DocProposal
// A long list of authors is cut short: the first three tell one paper from another.
const people = (names: string[] | null) =>
  (names ?? []).length > 3
    ? `${(names ?? []).slice(0, 3).join(', ')}, and others`
    : listed(names ?? [])

function choose(p: DocProposal) {
  open.value = false
  emit('chosen', p.doi)
}
</script>

<template>
  <KitDialog v-model:open="open" title="Find the DOI" width="wide">
    <p class="prose-text">
      The papers Crossref has closest to “{{ title }}”<template v-if="author">
        by {{ author }}</template
      >. Choose the one it is: its DOI fills in what the form still lacks.
    </p>
    <KitLoadingState v-if="searching" label="Asking Crossref…" />
    <KitErrorState
      v-else-if="problem"
      title="Couldn't ask Crossref"
      :message="problem"
      @retry="search"
    />
    <DataTable v-else :value="found" data-key="doi">
      <template #empty>
        <p class="prose-text text-ink-muted">
          Crossref has nothing close to that title. Check it, or fill the details in yourself.
        </p>
      </template>
      <Column header="Paper">
        <template #body="{ data }">
          <div class="font-semibold">{{ paper(data).title }}</div>
          <div class="text-sm">{{ people(paper(data).authors) }}</div>
          <div class="text-sm text-ink-muted">
            {{
              [paper(data).container, calendarDate(paper(data).published)]
                .filter(Boolean)
                .join(' · ')
            }}
          </div>
          <!-- A DOI is one long word: it breaks anywhere, so the choice beside it stays in view. -->
          <div class="font-mono text-sm break-all">{{ paper(data).doi }}</div>
        </template>
      </Column>
      <Column header="Actions" header-class="column-unlabeled">
        <template #body="{ data }">
          <div class="flex justify-end">
            <KitButton
              variant="primary"
              :aria-label="`This one: ${paper(data).title}, ${paper(data).doi}`"
              @click="choose(paper(data))"
              >This one</KitButton
            >
          </div>
        </template>
      </Column>
    </DataTable>
    <template #footer>
      <KitButton @click="open = false">None of these</KitButton>
    </template>
  </KitDialog>
</template>
