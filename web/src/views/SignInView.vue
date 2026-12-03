<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { KitAlert, KitButton } from '@jwill89/shared-components-vue'
import { faKey } from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { messageOf } from '@/app/problem'
import { useSession } from '@/stores/session'
import PublicPage from '@/components/PublicPage.vue'

const session = useSession()
const route = useRoute()
const router = useRouter()
const busy = ref(false)
const problem = ref('')

async function signIn() {
  problem.value = ''
  busy.value = true
  try {
    await session.signIn()
    const next =
      typeof route.query.next === 'string' && route.query.next.startsWith('/')
        ? route.query.next
        : '/'
    void router.replace(next)
  } catch (e) {
    // Closing the passkey prompt is a choice, not a failure.
    if (!(e instanceof Error && e.name === 'NotAllowedError')) {
      problem.value = messageOf(e)
    }
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <PublicPage title="Home Library">
    <KitButton variant="primary" size="large" :loading="busy" @click="signIn"
      ><template #icon><FontAwesomeIcon :icon="faKey" /></template>Sign in with a passkey</KitButton
    >
    <KitAlert v-if="problem" tone="error" live>{{ problem }}</KitAlert>
    <p class="text-sm text-ink-muted">
      No passkey for this address yet?
      <RouterLink to="/setup" class="text-accent underline">Set it up with a code</RouterLink>.
    </p>
  </PublicPage>
</template>
