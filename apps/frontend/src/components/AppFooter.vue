<script setup lang="ts">
import { useDashboardStore } from '@/stores/dashboard'
import { formatPeriode } from '@/utils/format'

defineProps<{
  cursorCoords: { lat: number; lng: number } | null
  zoomLevel: number
}>()

const store = useDashboardStore()
</script>

<template>
  <footer
    class="z-30 flex h-7 shrink-0 items-center justify-between border-t border-slate-800 bg-slate-900 px-3 text-[11px] text-slate-400 select-none lg:px-4"
  >
    <div class="flex min-w-0 items-center gap-2 truncate">
      <span class="font-semibold text-slate-200">
        © PKM 2026 · FST Universitas Samudra
      </span>
      <span class="text-slate-600">|</span>
      <span class="hidden truncate md:inline">
        Sumber Data: BIG RBI 50K, KLHK, BMKG, Pemko Langsa, Survei Lapangan 2026
      </span>
      <span class="hidden text-slate-600 md:inline">|</span>
      <span class="text-sky-300 font-medium">
        Periode: {{ formatPeriode(store.selectedYear, store.selectedMonth) }}
      </span>
    </div>

    <div class="flex shrink-0 items-center gap-3">
      <div class="hidden items-center gap-1 font-mono text-[10px] sm:flex">
        <span>Koordinat:</span>
        <span class="text-sky-300">
          {{ (cursorCoords?.lat ?? 4.4689).toFixed(5) }}° LU,
          {{ (cursorCoords?.lng ?? 97.9679).toFixed(5) }}° BT
        </span>
      </div>
      <span class="hidden text-slate-600 sm:inline">|</span>
      <div class="text-[10px]">
        Zoom: <span class="font-bold text-slate-200">{{ zoomLevel }}</span>
      </div>
      <span class="text-slate-600">|</span>
      <div class="flex items-center gap-1.5 text-[10px] font-semibold text-emerald-400">
        <span class="h-1.5 w-1.5 rounded-full bg-emerald-400 animate-pulse" />
        <span>Sistem Terhubung</span>
      </div>
    </div>
  </footer>
</template>
