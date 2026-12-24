<script setup lang="ts">
import { computed, onMounted, ref, useId } from 'vue'
import { useRouter } from 'vue-router'
import {
  faFileCode,
  faFileCsv,
  faKey,
  faRightFromBracket,
} from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { api, apiURL } from '@/api/client'
import type { LogLevel, Passkey, SetupCode } from '@/types'
import {
  KitAlert,
  KitButton,
  KitDataTable,
  KitFormField,
  KitPageHeader,
  KitPagePanel,
  KitSegmentedControl,
  KitTextField,
  confirm,
} from '@jwill89/shared-components-vue'
import type { KitColumn } from '@jwill89/shared-components-vue'
import { day, logLevelLabel } from '@/app/format'
import { below } from '@/app/columns'
import { librarySearch, librarySearchLink } from '@/app/libraryLink'
import { ProblemError } from '@/app/problem'
import { logLevels, schemes } from '@/constants'
import { useLogLevel } from '@/composables/useLogLevel'
import { useNotice } from '@/composables/useNotice'
import { useRecentSignIn } from '@/composables/useRecentSignIn'
import { scheme } from '@/app/scheme'
import { useSession } from '@/stores/session'
import ShareLinks from '@/components/ShareLinks.vue'

const session = useSession()
const router = useRouter()
const notice = useNotice()
const recently = useRecentSignIn()
const passkeys = ref<Passkey[]>([])
const passkeyColumns: KitColumn<Passkey>[] = [
  { key: 'name', label: 'Device', rowHeader: true },
  { key: 'site', label: 'Address', hideBelow: below.md },
  { key: 'lastUsedAt', label: 'Last used', text: (p) => day(p.lastUsedAt) },
  { key: 'actions', label: 'Remove', hideLabel: true },
]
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

// The server's level, shown once it has loaded, and changed at once when another is chosen.
const level = computed({
  get: () => logLevel.level.value,
  set: (next) => {
    if (next) {
      void chooseLogLevel(next)
    }
  },
})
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
    const added = await recently(async () => {
      await session.addPasskey()
      return true
    })
    if (added) {
      notice.done('Passkey added for this device')
      await load()
    }
  } catch (e) {
    notice.failed(e)
  }
}

async function makeCode() {
  try {
    const made = await recently(async () => {
      const { data, error } = await api.POST('/setup-codes')
      if (error) {
        throw new ProblemError(error)
      }
      return data
    })
    // Not confirmed, the code already shown stays.
    code.value = made ?? code.value
  } catch (e) {
    notice.failed(e)
  }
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
    <KitPageHeader title="Settings">
      <template #actions>
        <KitButton @click="signOut"
          ><template #icon><FontAwesomeIcon :icon="faRightFromBracket" /></template>Sign
          out</KitButton
        >
      </template>
    </KitPageHeader>

    <KitPagePanel title="Appearance">
      <KitFormField
        :id="`${id}-scheme`"
        v-slot="field"
        label="Colors"
        hint="Kept on this device. Matching it follows its light or dark setting as that changes."
        group
      >
        <KitSegmentedControl v-model="scheme" v-bind="field" :options="[...schemes]" />
      </KitFormField>
    </KitPagePanel>

    <KitPagePanel title="Your library" class="mt-6">
      <KitFormField
        :id="`${id}-library`"
        v-slot="field"
        label="Library search"
        :error="libraryProblem"
        hint="Kept on this device. The page your library's databases open on, as EBSCO's does: research.ebsco.com/c/…/search. A paper's Find a copy searches it, and you sign in there with your card."
      >
        <KitTextField
          v-model="librarySearch"
          v-bind="field"
          type="url"
          inputmode="url"
          autocomplete="off"
        />
      </KitFormField>
    </KitPagePanel>

    <KitPagePanel title="Passkeys" class="mt-6">
      <p class="prose-text mb-4 text-sm text-ink-muted">
        A passkey works on the address it was made on, and the library answers on two, so it takes
        one passkey for each. A password manager that syncs passkeys (1Password, Google Password
        Manager, iCloud Keychain) puts each on all your devices; without one, every device makes its
        own. This page is on <span class="font-mono">{{ here }}</span>.
      </p>
      <KitDataTable
        class="mb-4 @container"
        :rows="passkeys"
        :columns="passkeyColumns"
        row-key="id"
        label="Passkeys"
        empty-title="No passkeys"
      >
        <template #cell-name="{ row: p }">
          {{ p.name }}
          <!-- On a phone the address folds under the device, as the author does in the library. -->
          <div class="font-mono text-sm font-normal break-all text-ink-muted @table-md:hidden">
            {{ p.site }}
          </div>
        </template>
        <template #cell-site="{ row: p }">
          <span class="font-mono">{{ p.site }}</span>
        </template>
        <template #cell-actions="{ row: p }">
          <KitButton
            variant="quiet"
            :aria-label="`Remove the passkey ${p.name} on ${p.site}`"
            @click="remove(p)"
            >Remove</KitButton
          >
        </template>
      </KitDataTable>
      <div class="flex flex-wrap gap-2">
        <KitButton variant="primary" @click="addHere"
          ><template #icon><FontAwesomeIcon :icon="faKey" /></template>Add a passkey on this
          device</KitButton
        >
        <KitButton @click="makeCode">Set up another device or address</KitButton>
      </div>
      <KitAlert v-if="code" title="A code to set up the other device" class="mt-4" live>
        <p>
          On the other device, open the library's address and go to
          <span class="font-mono">/setup</span>. Type this code there before
          {{ until(code.expiresAt) }}:
        </p>
        <p class="mt-2 font-mono text-3xl tracking-widest">{{ code.code }}</p>
      </KitAlert>
    </KitPagePanel>

    <ShareLinks class="mt-6" />

    <KitPagePanel title="Export" class="mt-6">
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
    </KitPagePanel>

    <KitPagePanel title="Server log detail" class="mt-6">
      <KitFormField
        :id="`${id}-log`"
        v-slot="field"
        label="What the server writes to its log"
        hint="More detail helps find out what went wrong; it changes at once, for every device."
        group
      >
        <KitSegmentedControl v-if="level" v-model="level" v-bind="field" :options="logLevels" />
      </KitFormField>
      <p v-if="logLevel.started.value" class="prose-text mt-2 text-sm text-ink-muted">
        A restart goes back to {{ logLevelLabel(logLevel.started.value).toLowerCase() }}, the detail
        the server started with.
      </p>
    </KitPagePanel>
  </div>
</template>
