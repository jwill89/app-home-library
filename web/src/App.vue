<script setup lang="ts">
import { ConfigProvider } from 'reka-ui'
import { KitConfirmHost, KitToastHost } from '@jwill89/shared-components-vue'
import { cspNonce } from '@/app/csp'
</script>

<template>
  <!-- The nonce is for the style elements Reka's lists add, which the page's policy refuses bare. -->
  <ConfigProvider :nonce="cspNonce">
    <RouterView />
    <KitConfirmHost />
    <KitToastHost />
  </ConfigProvider>
</template>
