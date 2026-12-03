<script setup lang="ts">
import { computed, onMounted, ref, useId } from 'vue'
import { useRouter } from 'vue-router'
import Column from 'primevue/column'
import DataTable from 'primevue/datatable'
import SelectButton from 'primevue/selectbutton'
import {
  faFileCode,
  faFileCsv,
  faKey,
  faRightFromBracket,
} from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { api, apiURL } from '@/api/client'
import type { LogLevel, Passkey, SetupCode } from '@/types'
import { KitButton, KitFormField, KitTextField, confirm } from '@jwill89/shared-components-vue'
import { day, logLevelLabel } from '@/app/format'
import { librarySearch, librarySearchLink } from '@/app/libraryLink'
import { logLevels, schemes } from '@/constants'
import { useLogLevel } from '@/composables/useLogLevel'
import { useNotice } from '@/composables/useNotice'
import { scheme } from '@/app/scheme'
import { useSession } from '@/stores/session'
import PageHeader from '@/components/PageHeader.vue'
import PagePanel from '@/components/PagePanel.vue'
import ShareLinks from '@/components/ShareLinks.vue'

const session = useSession()
const router = useRouter()
const notice = useNotice()
const passkeys = ref<Passkey[]>([])
const code = ref<SetupCode | null>(null)
const here = location.hostname
const id = useId()

// The library's search, for finding a paper there; one it cannot search with says so.
const libraryProblem = computed(() =>
  librarySearch.value.trim() && !librarySearchLink(librarySearch.value, 'test')
    ? 'Paste the EBSCO search page your library opens (research.ebsco.com/c/…), or an https search link with {query} where the words go.'
    : '',
)

async function load() {
  const { data, error } = await api.GET('/passkeys')
  if (error) {
    notice.failed(error)
    return
  }
  passkeys.value = data.passkeys ?? []
}
onMounted(load)

const logLevel = useLogLevel()
onMounted(() =>
  logLevel.load().catch((e: unknown) => {
    notice.failed(e)
  }),
)

async function chooseLogLevel(next: LogLevel) {
  try {
    await logLevel.choose(next)
    notice.done(`The server's log now keeps ${logLevelLabel(next).toLowerCase()}`)
  } catch (e) {
    notice.failed(e)
  }
}

async function addHere() {
  try {
    await session.addPasskey()
    notice.done('Passkey added for this device')
    await load()
  } catch (e) {
    notice.failed(e)
  }
}

async function makeCode() {
  const { data, error } = await api.POST('/setup-codes')
  if (error) {
    notice.failed(error)
    return
  }
  code.value = data
}

async function remove(p: Passkey) {
  const sure = await confirm({
    title: `Remove the passkey “${p.name}”?`,
    message: `That device will no longer sign in on ${p.site}. It can be set up again with a code.`,
    confirmLabel: 'Remove the passkey',
    cancelLabel: 'Keep it',
    danger: true,
  })
  if (!sure) {
    return
  }
  const { error } = await api.DELETE('/passkeys/{id}', { params: { path: { id: p.id } } })
  if (error) {
    notice.failed(error)
    return
  }
  await load()
}

async function signOut() {
  await session.signOut()
  void router.push('/sign-in')
}

const until = (s: string) =>
  new Date(s).toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' })
</script>

<template>
  <div class="mx-auto max-w-record">
    <PageHeader title="Settings">
      <KitButton @click="signOut"
        ><template #icon><FontAwesomeIcon :icon="faRightFromBracket" /></template>Sign
        out</KitButton
      >
    </PageHeader>

    <PagePanel title="Appearance">
      <KitFormField
        :id="`${id}-scheme`"
        v-slot="field"
        label="Colors"
        hint="Kept on this device. Matching it follows its light or dark setting as that changes."
        group
      >
        <SelectButton
          :id="`${id}-scheme`"
          v-model="scheme"
          :options="[...schemes]"
          option-label="label"
          option-value="value"
          :allow-empty="false"
          :aria-labelledby="field.labelledBy"
        />
      </KitFormField>
    </PagePanel>

    <PagePanel title="Your library" class="mt-6">
      <KitFormField
        :id="`${id}-library`"
        v-slot="field"
        label="Library search"
        hint="Kept on this device. The page your library's databases open on, as EBSCO's does: research.ebsco.com/c/…/search. A paper's Find a copy searches it, and you sign in there with your card."
      >
        <KitTextField
          v-model="librarySearch"
          v-bind="field"
          type="url"
          inputmode="url"
          autocomplete="off"
          :aria-invalid="!!libraryProblem"
          :aria-describedby="libraryProblem ? `${id}-library-problem` : undefined"
        />
        <p
          v-if="libraryProblem"
          :id="`${id}-library-problem`"
          class="prose-text mt-1 text-sm text-status-danger"
          role="alert"
        >
          {{ libraryProblem }}
        </p>
      </KitFormField>
    </PagePanel>

    <PagePanel title="Passkeys" class="mt-6">
      <p class="prose-text mb-4 text-sm text-ink-muted">
        A passkey works on the address it was made on, and the library answers on two, so it takes
        one passkey for each. A password manager that syncs passkeys (1Password, Google Password
        Manager, iCloud Keychain) puts each on all your devices; without one, every device makes its
        own. This page is on <span class="font-mono">{{ here }}</span>.
      </p>
      <DataTable :value="passkeys" data-key="id" class="mb-4">
        <template #empty><p class="text-ink-muted">No passkeys.</p></template>
        <Column header="Device">
          <template #body="{ data }">
            {{ (data as Passkey).name }}
            <!-- On a phone the address folds under the device, as the author does in the library. -->
            <div class="font-mono text-sm break-all text-ink-muted md:hidden">
              {{ (data as Passkey).site }}
            </div>
          </template>
        </Column>
        <Column
          field="site"
          header="Address"
          header-class="max-md:hidden"
          body-class="max-md:hidden font-mono"
        />
        <Column header="Last used">
          <template #body="{ data }">{{ day((data as Passkey).lastUsedAt) }}</template>
        </Column>
        <Column header="Remove" header-class="column-unlabeled">
          <template #body="{ data }">
            <KitButton
              variant="quiet"
              :aria-label="`Remove the passkey ${(data as Passkey).name} on ${(data as Passkey).site}`"
              @click="remove(data as Passkey)"
              >Remove</KitButton
            >
          </template>
        </Column>
      </DataTable>
      <div class="flex flex-wrap gap-2">
        <KitButton variant="primary" @click="addHere"
          ><template #icon><FontAwesomeIcon :icon="faKey" /></template>Add a passkey on this
          device</KitButton
        >
        <KitButton @click="makeCode">Set up another device or address</KitButton>
      </div>
      <div v-if="code" class="mt-4" role="status">
        <p class="prose-text text-sm">
          On the other device, open the library's address and go to
          <span class="font-mono">/setup</span>. Type this code there before
          {{ until(code.expiresAt) }}:
        </p>
        <p class="mt-2 font-mono text-3xl tracking-widest">{{ code.code }}</p>
      </div>
    </PagePanel>

    <ShareLinks class="mt-6" />

    <PagePanel title="Export" class="mt-6">
      <p class="prose-text mb-4 text-sm text-ink-muted">
        Everything you have entered, to keep elsewhere or take to another app. The CSV has a row for
        each copy, for a spreadsheet. The JSON file holds the whole library: books, copies, loans,
        courses, papers' details, and shelves. Covers and papers' files are not in either; the
        backups keep them.
      </p>
      <div class="flex flex-wrap gap-2">
        <KitButton variant="primary" :href="apiURL('/export/books.csv')" download
          ><template #icon><FontAwesomeIcon :icon="faFileCsv" /></template>Download the
          CSV</KitButton
        >
        <KitButton :href="apiURL('/export/library.json')" download
          ><template #icon><FontAwesomeIcon :icon="faFileCode" /></template>Download the
          JSON</KitButton
        >
      </div>
    </PagePanel>

    <PagePanel title="Server log detail" class="mt-6">
      <KitFormField
        :id="`${id}-log`"
        v-slot="field"
        label="What the server writes to its log"
        hint="More detail helps find out what went wrong; it changes at once, for every device."
        group
      >
        <SelectButton
          :id="`${id}-log`"
          :model-value="logLevel.level.value"
          :options="logLevels"
          option-label="label"
          option-value="value"
          :allow-empty="false"
          :aria-labelledby="field.labelledBy"
          class="flex-wrap"
          @update:model-value="chooseLogLevel"
        />
      </KitFormField>
      <p v-if="logLevel.started.value" class="prose-text mt-2 text-sm text-ink-muted">
        A restart goes back to {{ logLevelLabel(logLevel.started.value).toLowerCase() }}, the detail
        the server started with.
      </p>
    </PagePanel>
  </div>
</template>
