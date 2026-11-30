<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { fetchProtectedBlobUrl } from '@/services/api'

const props = defineProps<{
  endpoint: string
  alt?: string
  className?: string
}>()

const objectUrl = ref('')
const loading = ref(true)
const failed = ref(false)

function cleanupUrl() {
  if (objectUrl.value) {
    URL.revokeObjectURL(objectUrl.value)
    objectUrl.value = ''
  }
}

async function loadImage() {
  cleanupUrl()
  loading.value = true
  failed.value = false
  if (!props.endpoint) {
    loading.value = false
    failed.value = true
    return
  }
  try {
    objectUrl.value = await fetchProtectedBlobUrl(props.endpoint)
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

watch(() => props.endpoint, loadImage, { immediate: true })
onBeforeUnmount(cleanupUrl)
</script>

<template>
  <div :class="['relative overflow-hidden bg-slate-200', className]">
    <div v-if="loading" class="h-full w-full animate-pulse bg-slate-200" />
    <img
      v-else-if="objectUrl && !failed"
      :src="objectUrl"
      :alt="alt || 'Dokumentasi gampong'"
      class="h-full w-full object-cover"
    />
    <div
      v-else
      class="flex h-full w-full items-center justify-center bg-slate-100 text-[11px] font-medium text-slate-400"
    >
      Foto belum tersedia
    </div>
  </div>
</template>
