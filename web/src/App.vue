<script setup lang="ts">
import ConfirmDialog from 'primevue/confirmdialog'
import Toast from 'primevue/toast'
import { ConfigProvider } from 'reka-ui'
import { KitConfirmHost, KitToastHost } from '@jwill89/shared-components-vue'
import { cspNonce } from '@/app/csp'
</script>

<template>
  <!-- The nonce is for the style elements Reka's lists add, which the page's policy refuses bare. -->
  <ConfigProvider :nonce="cspNonce">
    <RouterView />
    <Toast position="bottom-center" />
    <Toast group="scan" position="top-center" />
    <ConfirmDialog :pt="{ root: { class: 'w-full max-w-md' } }" />
    <KitConfirmHost />
    <KitToastHost />
  </ConfigProvider>
</template>
