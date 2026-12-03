<script setup lang="ts">
import { computed, onMounted, ref, useId, useTemplateRef, watch } from 'vue'
import { useRouter } from 'vue-router'
import Column from 'primevue/column'
import DataTable from 'primevue/datatable'
import {
  faArrowsRotate,
  faFileArrowUp,
  faFilePdf,
  faMagnifyingGlass,
  faPen,
  faTrash,
} from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { api, fileURL } from '@/api/client'
import { messageOf } from '@/app/problem'
import type { Document, DocumentFile, DocumentSuggestions } from '@/types'
import {
  KitAlert,
  KitButton,
  KitDialog,
  KitEmptyState,
  KitErrorState,
  KitFormField,
  KitLoadingState,
  KitPageHeader,
  KitPagePanel,
  KitTextarea,
  confirm,
} from '@jwill89/shared-components-vue'
import { addDocumentFile, documentCite, documentFileTypes } from '@/app/documents'
import {
  calendarDate,
  containerLabel,
  documentKindLabel,
  fileSize,
  paperDetailLabel,
  textStatusLabel,
} from '@/app/format'
import { useFeed } from '@/composables/useFeed'
import { goBack } from '@/app/navigation'
import { useNotice } from '@/composables/useNotice'
import { useSession } from '@/stores/session'
import CitationBox from '@/components/CitationBox.vue'
import CoverPhoto from '@/components/CoverPhoto.vue'
import FindCopyDialog from '@/components/FindCopyDialog.vue'
import SuggestedChanges from '@/components/SuggestedChanges.vue'
import SubjectList from '@/components/SubjectList.vue'

const props = defineProps<{ id: number }>()
const router = useRouter()
const notice = useNotice()
const uid = useId()
// A visitor reads a paper their link shows and opens its files; the rest is the owner's.
const { isOwner: owner } = useSession()

const doc = ref<Document | null>(null)
// Why the paper couldn't be loaded, while none is shown. A load that fails with the paper on
// the page, a change from the feed say, leaves it there and says so in a toast.
const failed = ref('')
const busy = ref(false)
const path = computed(() => ({ params: { path: { id: props.id } } }))

async function load() {
  failed.value = ''
  const { data, error } = await api.GET('/documents/{id}', path.value)
  if (error) {
    if (doc.value) {
      notice.failed(error)
    } else {
      failed.value = messageOf(error)
    }
    return
  }
  doc.value = data
  document.title = `${data.title} · Home Library`
}

// The text service reads a file in a process of its own; what it read, and any change made
// on another device, reaches the page on the change feed.
useFeed(['document'], (refs, all) => (all || refs.has(props.id)) && load())
onMounted(load)
watch(() => props.id, load)

const details = computed(() => {
  const d = doc.value
  if (!d) {
    return []
  }
  const where = containerLabel(d.kind)
  const numbers = [
    d.volume && `volume ${d.volume}`,
    d.issue && `issue ${d.issue}`,
    d.pages && `pages ${d.pages}`,
  ]
    .filter(Boolean)
    .join(', ')
  return [
    { label: 'Kind', value: documentKindLabel(d.kind) },
    { label: where, value: d.container },
    { label: 'Edited by', value: (d.editors ?? []).join(', ') },
    { label: 'Where in it', value: numbers },
    { label: 'Date', value: calendarDate(d.published) },
    { label: 'Publisher', value: d.publisher },
  ].filter((r) => r.value)
})

const uploads = useTemplateRef<HTMLInputElement>('uploads')

// Where else it can be read; an open copy added from there is read for its text like any file.
const finding = ref(false)
function foundCopy(d: Document) {
  doc.value = d
}

// Its DOI asked about again: the blanks are filled, and what Crossref gives otherwise offered.
const refreshing = ref(false)
const suggestions = ref<DocumentSuggestions[]>([])
const suggesting = ref(false)
async function lookUpAgain() {
  refreshing.value = true
  const { data, error } = await api.POST('/documents/{id}/refresh', path.value)
  refreshing.value = false
  if (error) {
    notice.failed(error)
    return
  }
  doc.value = data.document
  if (data.fields?.length) {
    suggestions.value = [data]
    suggesting.value = true
    return
  }
  const filled = (data.filled ?? []).map((f) =>
    f === 'doi' ? 'DOI' : paperDetailLabel(f, data.document.kind).toLowerCase(),
  )
  notice.done(
    filled.length
      ? `Filled in from the DOI: ${filled.join(', ')}.`
      : 'Looked up again. Nothing more to fill, and nothing differs.',
  )
}

async function upload(file: Blob, name: string) {
  busy.value = true
  const { data, error } = await addDocumentFile(props.id, file, name)
  busy.value = false
  if (error) {
    notice.failed(error)
    return
  }
  doc.value = data
}

async function photographed(blob: Blob) {
  const n = (doc.value?.files ?? []).filter((f) => f.contentType.startsWith('image/')).length + 1
  await upload(blob, `Page ${n}.jpg`)
  notice.done(`Page ${n} added. The text in it is read in the background.`)
}

async function chosen(e: Event) {
  const input = e.target as HTMLInputElement
  const picked = [...(input.files ?? [])]
  input.value = ''
  for (const f of picked) {
    await upload(f, f.name)
  }
  if (picked.length) {
    notice.done(picked.length === 1 ? `${picked[0]?.name} added` : `${picked.length} files added`)
  }
}

async function removeFile(f: DocumentFile) {
  const sure = await confirm({
    title: `Remove ${f.name}?`,
    message: 'The file and the text read from it are deleted. The paper stays.',
    confirmLabel: 'Remove the file',
    cancelLabel: 'Keep it',
    danger: true,
  })
  if (!sure) {
    return
  }
  const { data, error } = await api.DELETE('/documents/{id}/files/{fileId}', {
    params: { path: { id: props.id, fileId: f.id } },
  })
  if (error) {
    notice.failed(error)
    return
  }
  doc.value = data
}

async function removeDocument() {
  const sure = await confirm({
    title: 'Remove this paper?',
    message:
      'The paper, its files, and the text read from them are deleted. This cannot be undone.',
    confirmLabel: 'Remove the paper',
    cancelLabel: 'Keep it',
    danger: true,
  })
  if (!sure) {
    return
  }
  const { error } = await api.DELETE('/documents/{id}', path.value)
  if (error) {
    notice.failed(error)
    return
  }
  notice.done('Paper removed')
  await goBack(router, '/papers', `/papers/${props.id}`)
}

// One dialog shows a file's text, and lets the owner type or correct it.
const texting = ref<{ file: DocumentFile; text: string } | null>(null)
const textOpen = ref(false)
function showText(f: DocumentFile) {
  texting.value = { file: f, text: f.text }
  textOpen.value = true
}
const savingText = ref(false)
async function saveText(text: string) {
  if (!texting.value) {
    return
  }
  savingText.value = true
  const { data, error } = await api.PUT('/documents/{id}/files/{fileId}/text', {
    params: { path: { id: props.id, fileId: texting.value.file.id } },
    body: { text },
  })
  savingText.value = false
  if (error) {
    notice.failed(error)
    return
  }
  doc.value = data
  textOpen.value = false
}

const isImage = (f: DocumentFile) => f.contentType.startsWith('image/')
</script>

<template>
  <div v-if="doc" class="mx-auto max-w-record">
    <KitPageHeader :title="doc.title" :crumbs="[{ label: 'Papers', to: '/papers' }]">
      <template #description>
        <p v-if="doc.authors?.length" class="mt-2 text-ink">{{ doc.authors.join(', ') }}</p>
        <p v-if="owner && doc.course" class="mt-1">
          From
          <RouterLink :to="`/courses/${doc.courseId}`" class="text-accent underline">{{
            doc.course
          }}</RouterLink>
        </p>
      </template>
      <template v-if="owner" #actions>
        <RouterLink v-slot="{ navigate }" :to="`/papers/${doc.id}/edit`" custom>
          <KitButton @click="navigate"
            ><template #icon><FontAwesomeIcon :icon="faPen" /></template>Edit</KitButton
          >
        </RouterLink>
        <KitButton @click="finding = true"
          ><template #icon><FontAwesomeIcon :icon="faMagnifyingGlass" /></template>Find a
          copy</KitButton
        >
        <KitButton v-if="doc.doi" :loading="refreshing" @click="lookUpAgain"
          ><template #icon><FontAwesomeIcon :icon="faArrowsRotate" /></template>Look up
          again</KitButton
        >
        <KitButton variant="quiet" @click="removeDocument"
          ><template #icon><FontAwesomeIcon :icon="faTrash" /></template>Remove the paper</KitButton
        >
      </template>
    </KitPageHeader>

    <dl v-if="details.length" class="detail-list">
      <template v-for="d in details" :key="d.label">
        <dt>{{ d.label }}</dt>
        <dd>{{ d.value }}</dd>
      </template>
      <template v-if="doc.doi">
        <dt>DOI</dt>
        <dd>
          <a
            :href="`https://doi.org/${doc.doi}`"
            class="font-mono text-accent"
            rel="noopener"
            target="_blank"
            >{{ doc.doi }}</a
          >
        </dd>
      </template>
      <template v-else-if="doc.url">
        <dt>Link</dt>
        <dd>
          <a :href="doc.url" class="text-accent" rel="noopener" target="_blank">{{ doc.url }}</a>
        </dd>
      </template>
    </dl>
    <p v-if="owner && doc.notes" class="prose-text mt-4">{{ doc.notes }}</p>
    <section v-if="doc.abstract" class="mt-6">
      <h2 class="mb-2 text-lg">Abstract</h2>
      <p class="prose-text">{{ doc.abstract }}</p>
    </section>
    <SubjectList :subjects="doc.subjects ?? []" class="mt-6" />

    <KitPagePanel title="Files" class="mt-8">
      <template v-if="owner" #actions>
        <CoverPhoto subject="page" :size="2400" @picked="photographed" />
        <KitButton :loading="busy" @click="uploads?.click()"
          ><template #icon><FontAwesomeIcon :icon="faFileArrowUp" /></template>Add a PDF or
          image</KitButton
        >
        <input
          ref="uploads"
          type="file"
          :accept="documentFileTypes"
          multiple
          class="hidden"
          aria-label="Choose a PDF or an image to add"
          @change="chosen"
        />
      </template>
      <KitEmptyState
        v-if="owner && !doc.files?.length"
        title="No files yet"
        message="Photograph each page, or add the PDF. The words in them are read in the background, so a search finds them."
      />
      <DataTable v-if="doc.files?.length" :value="doc.files" data-key="id">
        <Column
          header="Preview"
          header-class="column-unlabeled w-24 max-sm:hidden"
          body-class="max-sm:hidden"
        >
          <template #body="{ data }">
            <a
              :href="fileURL(doc.id, (data as DocumentFile).id)"
              target="_blank"
              rel="noopener"
              class="block"
            >
              <img
                v-if="isImage(data as DocumentFile)"
                :src="fileURL(doc.id, (data as DocumentFile).id)"
                :alt="`${(data as DocumentFile).name}, opens in a new tab`"
                loading="lazy"
                class="thumb"
              />
              <span v-else class="thumb"
                ><FontAwesomeIcon :icon="faFilePdf" class="text-2xl" /><span class="sr-only"
                  >{{ (data as DocumentFile).name }}, opens in a new tab</span
                ></span
              >
            </a>
          </template>
        </Column>
        <Column header="File">
          <template #body="{ data }">
            <a
              :href="fileURL(doc.id, (data as DocumentFile).id)"
              target="_blank"
              rel="noopener"
              class="row-link break-all"
              >{{ (data as DocumentFile).name }}</a
            >
            <div class="text-sm text-ink-muted">{{ fileSize((data as DocumentFile).size) }}</div>
            <div v-if="owner" class="text-sm">
              {{ textStatusLabel((data as DocumentFile).textStatus) }}
            </div>
          </template>
        </Column>
        <Column v-if="owner" header="Actions" header-class="column-unlabeled">
          <template #body="{ data }">
            <div class="flex flex-col items-end gap-1 sm:flex-row sm:justify-end">
              <KitButton
                variant="quiet"
                class="whitespace-nowrap"
                :aria-label="`${(data as DocumentFile).text ? 'The text' : 'Type the text'} of ${(data as DocumentFile).name}`"
                @click="showText(data as DocumentFile)"
                >{{ (data as DocumentFile).text ? 'The text' : 'Type the text' }}</KitButton
              >
              <KitButton
                variant="quiet"
                :aria-label="`Remove ${(data as DocumentFile).name}`"
                @click="removeFile(data as DocumentFile)"
                >Remove</KitButton
              >
            </div>
          </template>
        </Column>
      </DataTable>
    </KitPagePanel>

    <KitPagePanel title="Cite it" class="mt-6">
      <CitationBox :work="documentCite(doc)" />
    </KitPagePanel>

    <KitDialog
      v-if="owner"
      v-model:open="textOpen"
      :title="texting ? `The text of ${texting.file.name}` : ''"
      submit-label="Save the text"
      :busy="savingText"
      width="wide"
      @submit="saveText(texting?.text ?? '')"
    >
      <template v-if="texting">
        <KitAlert v-if="texting.file.textStatus === 'failed'" tone="warning">
          The text service could not read this file ({{ texting.file.textError }}). Type its text
          here, or clear it to have the service try again.
        </KitAlert>
        <KitAlert v-else-if="texting.file.textStatus === 'pending'">
          The text service has not read this file yet. You can type its text yourself.
        </KitAlert>
        <KitFormField
          :id="`${uid}-text`"
          v-slot="field"
          label="Text"
          hint="What you type here is searched, and the text service leaves it as you wrote it."
        >
          <KitTextarea v-model="texting.text" v-bind="field" :rows="12" class="font-mono text-sm" />
        </KitFormField>
      </template>
      <template #footer-start>
        <KitButton
          v-if="texting?.file.textStatus === 'owner'"
          variant="quiet"
          :disabled="savingText"
          @click="saveText('')"
          >Read it again</KitButton
        >
      </template>
    </KitDialog>
    <FindCopyDialog v-if="owner" v-model:visible="finding" :doc="doc" @added="foundCopy" />
    <SuggestedChanges
      v-if="owner"
      v-model:visible="suggesting"
      :papers="suggestions"
      @saved-papers="([d]) => d && (doc = d)"
    />
  </div>
  <div v-else class="mx-auto max-w-record">
    <KitErrorState v-if="failed" title="Couldn't load the paper" :message="failed" @retry="load" />
    <KitLoadingState v-else label="Loading the paper…" />
  </div>
</template>

<style scoped>
.thumb {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 4.5rem;
  height: 6rem;
  object-fit: cover;
  border: 1px solid var(--color-hairline);
  border-radius: var(--radius-control);
  background: var(--color-surface-page);
  color: var(--color-ink-muted);
}
</style>
