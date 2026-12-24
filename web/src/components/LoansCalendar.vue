<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { faCalendarPlus, faCopy } from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { api } from '@/api/client'
import type { CalendarLink } from '@/types'
import {
  confirm,
  KitAlert,
  KitButton,
  KitCopyButton,
  KitPagePanel,
} from '@jwill89/shared-components-vue'
import { day } from '@/app/format'
import { useNotice } from '@/composables/useNotice'

// The loans' due dates as a calendar the owner's phone subscribes to: each copy still out with
// a due date is an event that day, with a reminder that morning. The link is secret, shown
// once, and can be replaced or turned off.
const notice = useNotice()
const link = ref<CalendarLink | null>(null)
const made = ref('')

async function load() {
  const { data, error } = await api.GET('/calendar-link')
  if (error) {
    notice.failed(error)
    return
  }
  link.value = data
}
onMounted(load)

async function make() {
  const { data, error } = await api.POST('/calendar-link')
  if (error) {
    notice.failed(error)
    return
  }
  made.value = `${location.origin}/calendar/${data.token}.ics`
  await load()
}

async function replace() {
  const sure = await confirm({
    title: 'Make a new calendar link?',
    message:
      'The link you have stops working, and a calendar subscribed to it gets no more due dates. Subscribe to the new one instead.',
    confirmLabel: 'Make a new link',
    cancelLabel: 'Keep it',
    danger: true,
  })
  if (!sure) {
    return
  }
  await make()
}

async function turnOff() {
  const sure = await confirm({
    title: 'Turn the calendar link off?',
    message: 'A calendar subscribed to it gets no more due dates. You can make a new link later.',
    confirmLabel: 'Turn it off',
    cancelLabel: 'Keep it',
    danger: true,
  })
  if (!sure) {
    return
  }
  const { error } = await api.DELETE('/calendar-link')
  if (error) {
    notice.failed(error)
    return
  }
  made.value = ''
  await load()
}
</script>

<template>
  <KitPagePanel title="Due dates in your calendar">
    <p class="prose-text mb-4 text-sm text-ink-muted">
      A private link your phone's calendar can subscribe to. Each copy lent with a due date shows
      that day, with a reminder in the morning, and it goes when the copy comes back. Each event
      names the borrower, so anyone who has the link can see who has your books. In Google Calendar,
      add it under Other calendars, From URL; on an iPhone, in Settings, Calendar, Accounts, Add
      Subscribed Calendar.
    </p>
    <KitAlert
      v-if="made"
      tone="success"
      title="Your calendar link, shown this once: copy it into your calendar now."
      class="mb-4"
      live
    >
      <p class="font-mono text-sm break-all">{{ made }}</p>
      <template #actions>
        <KitCopyButton :text="made" variant="primary"
          ><template #icon><FontAwesomeIcon :icon="faCopy" /></template>Copy the link</KitCopyButton
        >
      </template>
    </KitAlert>
    <p v-else-if="link?.made" class="mb-4 text-sm">
      A calendar link is on, made {{ day(link.createdAt) }}; last fetched
      {{ day(link.lastUsedAt).toLowerCase() }}.
    </p>
    <div class="flex flex-wrap gap-2">
      <KitButton v-if="!link?.made" variant="primary" @click="make"
        ><template #icon><FontAwesomeIcon :icon="faCalendarPlus" /></template>Make a calendar
        link</KitButton
      >
      <template v-else>
        <KitButton @click="replace">Make a new link</KitButton>
        <KitButton variant="quiet" @click="turnOff">Turn it off</KitButton>
      </template>
    </div>
  </KitPagePanel>
</template>
