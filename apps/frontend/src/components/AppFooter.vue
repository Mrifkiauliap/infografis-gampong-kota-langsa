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
    class="z-30 hidden h-8 shrink-0 items-center justify-between border-t border-[#1E3A5F] bg-[#08172B] px-3 text-[11px] text-slate-400 select-none lg:flex lg:px-5"
  >
    <div class="flex min-w-0 items-center gap-2.5 truncate">
      <span class="font-bold text-slate-200">
        © PKM 2026 · FST Universitas Samudra
      </span>
      <span class="text-[#1E3A5F]">|</span>
      <span class="hidden truncate md:inline">
        Sumber Data: BIG RBI 50K, KLHK, BMKG, Pemko Langsa, Survei Lapangan 2026
      </span>
      <span class="hidden text-[#1E3A5F] md:inline">|</span>
      <span class="font-semibold text-[#F3D78D]">
        Periode: {{ formatPeriode(store.selectedYear, store.selectedMonth) }}
      </span>
    </div>

    <div class="flex shrink-0 items-center gap-3">
      <div class="font-mono-tabular hidden items-center gap-1.5 text-[10px] sm:flex">
        <span class="text-slate-400">Koordinat:</span>
        <span class="text-sky-300">
          {{ (cursorCoords?.lat ?? 4.4689).toFixed(5) }}° LU,
          {{ (cursorCoords?.lng ?? 97.9679).toFixed(5) }}° BT
        </span>
      </div>
      <span class="hidden text-[#1E3A5F] sm:inline">|</span>
      <div class="font-mono-tabular text-[10px]">
        Zoom: <span class="font-bold text-slate-200">{{ zoomLevel }}</span>
      </div>
      <span class="text-[#1E3A5F]">|</span>
      <div class="flex items-center gap-1.5 text-[10px] font-semibold text-emerald-400">
        <span class="h-1.5 w-1.5 rounded-full bg-emerald-400 animate-pulse" />
        <span>Sistem Terhubung</span>
      </div>
    </div>
  </footer>
</template>
