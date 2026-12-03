<script setup lang="ts">
import { ConfigProvider } from 'reka-ui'
import type { IconDefinition } from '@fortawesome/fontawesome-svg-core'
import {
  faCircleCheck,
  faCircleExclamation,
  faCircleInfo,
  faTriangleExclamation,
} from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { KitConfirmHost, KitToastHost, type KitToastTone } from '@jwill89/shared-components-vue'
import { cspNonce } from '@/app/csp'

// The app's icon for each kind of toast, the scanner's notes' where it has one. The kit hides
// it from screen readers: the toast's words say what it is.
const toastIcons: Record<KitToastTone, IconDefinition> = {
  success: faCircleCheck,
  info: faCircleInfo,
  warning: faTriangleExclamation,
  error: faCircleExclamation,
}
</script>

<template>
  <!-- The nonce is for the style elements Reka's lists add, which the page's policy refuses bare. -->
  <ConfigProvider :nonce="cspNonce">
    <RouterView />
    <KitConfirmHost />
    <KitToastHost>
      <template #icon="{ tone }"><FontAwesomeIcon :icon="toastIcons[tone]" /></template>
    </KitToastHost>
  </ConfigProvider>
</template>
