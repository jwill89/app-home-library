<script setup lang="ts">
import { ref } from 'vue'
import { KitFileField } from '@jwill89/shared-components-vue'
import type { KitFileKind } from '@jwill89/shared-components-vue'
import { faCamera, faImage } from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import CropDialog from './CropDialog.vue'

// The one way a photo comes from the owner, of a cover or of a document's page: taken now
// (the phone's own camera) or an image file, straightened and cropped, then handed to the
// page as a JPEG.
const props = withDefaults(defineProps<{ subject?: 'cover' | 'page'; size?: number }>(), {
  subject: 'cover',
  size: 1600,
})
const emit = defineEmits<{ picked: [blob: Blob] }>()

// The camera's photo is whatever image it makes, so its field says nothing of kinds under it.
const photo: KitFileKind[] = [{ type: 'image/*', name: 'photo' }]
const images: KitFileKind[] = [
  { type: 'image/jpeg', name: 'JPEG' },
  { type: 'image/png', name: 'PNG' },
  { type: 'image/webp', name: 'WebP' },
]
const file = ref<File | null>(null)
const cropping = ref(false)

function chosen(files: File[]) {
  const f = files[0]
  if (!f) {
    return
  }
  file.value = f
  cropping.value = true
}
</script>

<template>
  <div class="flex flex-wrap items-start gap-2">
    <KitFileField
      :accept="photo"
      capture="environment"
      :choose-label="`Take a photo of the ${props.subject}`"
      :words="{ limits: () => '' }"
      @add="chosen"
    >
      <template #choose-icon><FontAwesomeIcon :icon="faCamera" /></template>
    </KitFileField>
    <KitFileField
      :accept="images"
      :choose-label="`Choose an image of the ${props.subject}`"
      @add="chosen"
    >
      <template #choose-icon><FontAwesomeIcon :icon="faImage" /></template>
    </KitFileField>
    <CropDialog
      v-model:visible="cropping"
      :file="file"
      :subject="subject"
      :size="size"
      @done="emit('picked', $event)"
    />
  </div>
</template>
