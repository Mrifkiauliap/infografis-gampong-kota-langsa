<script setup lang="ts">
import { onBeforeUnmount, onMounted, watch } from 'vue'
import { X } from 'lucide-vue-next'

const props = withDefaults(
  defineProps<{
    open: boolean
    title: string
    subtitle?: string
    maxHeightClass?: string
  }>(),
  {
    subtitle: '',
    maxHeightClass: 'max-h-[86vh]',
  },
)

const emit = defineEmits<{
  (e: 'close'): void
}>()

function handleKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && props.open) {
    emit('close')
  }
}

function syncBodyScroll(isOpen: boolean) {
  if (typeof document === 'undefined') return
  document.body.style.overflow = isOpen ? 'hidden' : ''
}

watch(
  () => props.open,
  (isOpen) => {
    syncBodyScroll(isOpen)
  },
  { immediate: true },
)

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown)
  syncBodyScroll(false)
})
</script>

<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition duration-200 ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition duration-150 ease-in"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="open"
        class="fixed inset-0 z-[1300] flex items-end justify-center bg-[#0B1F3A]/45 backdrop-blur-[2px] lg:hidden"
        role="dialog"
        aria-modal="true"
        :aria-label="title"
        @click.self="emit('close')"
      >
        <div
          :class="[
            'flex w-full flex-col overflow-hidden rounded-t-3xl border-t border-[#DCE4EE] bg-white shadow-[0_-16px_40px_rgba(11,31,58,0.22)]',
            maxHeightClass,
          ]"
        >
          <!-- Pegangan seret & header drawer -->
          <div class="shrink-0 border-b border-[#E5ECF4] bg-white px-5 pt-2.5 pb-3.5">
            <div class="mx-auto mb-3 h-1.5 w-11 rounded-full bg-[#CBD5E1]" />
            <div class="flex items-start justify-between gap-3">
              <div class="min-w-0">
                <h2 class="truncate text-base font-extrabold tracking-tight text-[#0F172A]">
                  {{ title }}
                </h2>
                <p v-if="subtitle" class="mt-0.5 truncate text-xs font-medium text-[#64748B]">
                  {{ subtitle }}
                </p>
              </div>
              <button
                type="button"
                class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-[#DCE4EE] bg-[#F8FAFC] text-[#64748B] transition hover:bg-[#EFF6FF] hover:text-[#0F172A]"
                aria-label="Tutup panel"
                @click="emit('close')"
              >
                <X class="h-4 w-4" />
              </button>
            </div>
          </div>

          <!-- Konten gulir vertikal -->
          <div class="min-h-0 flex-1 overflow-y-auto overscroll-contain safe-area-bottom">
            <slot />
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
