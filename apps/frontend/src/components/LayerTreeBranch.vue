<script setup lang="ts">
import {
  ChevronDown,
  ChevronRight,
  Focus,
  Layers,
  MapPin,
  Pentagon,
  Route,
} from 'lucide-vue-next'
import { computed, ref, watch } from 'vue'
import { useDashboardStore } from '@/stores/dashboard'
import { collectDescendantLayers, geometryTypeLabel, type CategoryTreeNode } from '@/utils/spatial'

const props = withDefaults(
  defineProps<{
    node: CategoryTreeNode
    depth?: number
    searchQuery?: string
    expandSignal?: { expanded: boolean; tick: number }
  }>(),
  {
    depth: 0,
    searchQuery: '',
    expandSignal: undefined,
  },
)

const store = useDashboardStore()
const expanded = ref(true)

watch(
  () => props.expandSignal?.tick,
  () => {
    if (props.expandSignal) {
      expanded.value = props.expandSignal.expanded
    }
  },
)

const queryLower = computed(() => props.searchQuery.trim().toLowerCase())

const nodeMatchesQuery = computed(() => {
  if (!queryLower.value) return true
  if (props.node.nama.toLowerCase().includes(queryLower.value)) return true
  return collectDescendantLayers(props.node).some((l) =>
    l.nama.toLowerCase().includes(queryLower.value),
  )
})

const filteredLayers = computed(() => {
  if (!queryLower.value || props.node.nama.toLowerCase().includes(queryLower.value)) {
    return props.node.layers
  }
  return props.node.layers.filter((l) => l.nama.toLowerCase().includes(queryLower.value))
})

const descendantLayers = computed(() => collectDescendantLayers(props.node))
const activeCount = computed(
  () => descendantLayers.value.filter((l) => store.visibleLayerSlugs.has(l.slug)).length,
)
const isAllChecked = computed(
  () => descendantLayers.value.length > 0 && activeCount.value === descendantLayers.value.length,
)
const isIndeterminate = computed(
  () => activeCount.value > 0 && activeCount.value < descendantLayers.value.length,
)

function onToggleBranch(event: Event) {
  const checked = (event.target as HTMLInputElement).checked
  void store.toggleCategoryTree(props.node, checked)
}

function onToggleLayer(slug: string, event: Event) {
  const checked = (event.target as HTMLInputElement).checked
  void store.toggleLayer(slug, checked)
}

function featureCount(slug: string): number {
  return store.layerFeatures[slug]?.features?.length ?? 0
}

function geometryIcon(type: string) {
  switch (type) {
    case 'point':
      return MapPin
    case 'line':
      return Route
    case 'polygon':
      return Pentagon
    default:
      return Layers
  }
}
</script>

<template>
  <div
    v-if="nodeMatchesQuery"
    :class="
      depth === 0
        ? 'overflow-hidden rounded-xl border border-[#DCE4EE] bg-white shadow-2xs'
        : 'ml-2.5 border-l-2 border-[#E2E8F0] pl-2'
    "
  >
    <!-- Header Kategori / Sub-Kategori -->
    <div
      :class="[
        'flex items-center justify-between gap-1.5 transition',
        depth === 0
          ? 'border-b border-[#EEF2F7] bg-[#F8FAFC] px-2.5 py-2 hover:bg-[#F1F5F9]'
          : 'rounded-lg px-1.5 py-1.5 hover:bg-[#F8FAFC]',
      ]"
    >
      <div class="flex min-w-0 flex-1 items-center gap-2">
        <button
          type="button"
          class="flex h-5 w-5 shrink-0 items-center justify-center rounded text-slate-400 hover:bg-slate-200/70 hover:text-[#0B1F3A]"
          :aria-label="expanded ? 'Ciutkan grup' : 'Bentangkan grup'"
          @click="expanded = !expanded"
        >
          <ChevronDown v-if="expanded" class="h-3.5 w-3.5" />
          <ChevronRight v-else class="h-3.5 w-3.5" />
        </button>

        <input
          type="checkbox"
          :checked="isAllChecked"
          :indeterminate="isIndeterminate"
          :disabled="descendantLayers.length === 0"
          :aria-label="`Tampilkan atau sembunyikan semua indikator pada ${node.nama}`"
          class="h-4 w-4 shrink-0 cursor-pointer rounded border-slate-300 text-[#0E5A8A] accent-[#0E5A8A] focus:ring-[#0E5A8A] disabled:cursor-not-allowed disabled:opacity-40"
          @change="onToggleBranch"
        />

        <button
          type="button"
          class="min-w-0 flex-1 text-left"
          @click="expanded = !expanded"
        >
          <span
            :class="[
              'block leading-snug tracking-wide uppercase',
              depth === 0
                ? 'text-[11px] font-extrabold text-[#0B1F3A]'
                : 'text-[10px] font-bold text-slate-600',
            ]"
          >
            {{ node.nama }}
          </span>
        </button>
      </div>

      <span
        v-if="descendantLayers.length > 0"
        :class="[
          'font-mono-tabular shrink-0 rounded-full border px-1.5 py-0.5 text-[9px] font-bold',
          activeCount > 0
            ? 'border-[#BFE0F5] bg-[#F0F7FC] text-[#0E5A8A]'
            : 'border-[#DCE4EE] bg-white text-slate-500',
        ]"
      >
        {{ activeCount }}/{{ descendantLayers.length }}
      </span>
    </div>

    <!-- Anak Sub-Kategori & Layer Indikator -->
    <div
      v-show="expanded || Boolean(queryLower)"
      :class="depth === 0 ? 'space-y-1.5 p-2' : 'mt-1 space-y-1'"
    >
      <LayerTreeBranch
        v-for="child in node.children"
        :key="child.id"
        :node="child"
        :depth="depth + 1"
        :search-query="searchQuery"
        :expand-signal="expandSignal"
      />

      <label
        v-for="layer in filteredLayers"
        :key="layer.id"
        :class="[
          'group flex cursor-pointer items-center justify-between gap-2 rounded-xl border px-2.5 py-2 transition select-none',
          store.visibleLayerSlugs.has(layer.slug)
            ? 'border-[#BFE0F5] bg-[#F0F7FC]/75 text-[#0B1F3A] shadow-2xs'
            : 'border-transparent hover:border-[#E2E8F0] hover:bg-[#F8FAFC]',
        ]"
      >
        <div class="flex min-w-0 flex-1 items-start gap-2.5">
          <input
            type="checkbox"
            :checked="store.visibleLayerSlugs.has(layer.slug)"
            class="mt-0.5 h-4 w-4 shrink-0 cursor-pointer rounded border-slate-300 text-[#0E5A8A] accent-[#0E5A8A] focus:ring-[#0E5A8A]"
            @change="onToggleLayer(layer.slug, $event)"
          />

          <span
            v-if="layer.geometry_type === 'line'"
            class="mt-1.5 h-1 w-3.5 shrink-0 rounded-full"
            :style="{ backgroundColor: layer.color_hex }"
          />
          <span
            v-else-if="layer.geometry_type === 'point'"
            class="mt-1 h-2.5 w-2.5 shrink-0 rounded-full ring-2 ring-white shadow-xs"
            :style="{ backgroundColor: layer.color_hex }"
          />
          <span
            v-else
            class="mt-1 h-2.5 w-2.5 shrink-0 rounded-xs border border-black/15"
            :style="{ backgroundColor: layer.color_hex }"
          />

          <div class="min-w-0 flex-1">
            <div
              class="line-clamp-2 text-xs font-bold leading-snug text-slate-800"
              :title="layer.description || layer.nama"
            >
              {{ layer.nama }}
            </div>
            <div class="mt-0.5 inline-flex items-center gap-1 text-[10px] font-medium text-slate-500">
              <component :is="geometryIcon(layer.geometry_type)" class="h-2.5 w-2.5 shrink-0 text-slate-400" />
              <span>{{ geometryTypeLabel(layer.geometry_type) }}</span>
            </div>
          </div>
        </div>

        <div class="flex shrink-0 items-center gap-1">
          <button
            type="button"
            title="Hanya tampilkan indikator ini (Fokus 1 Lapisan)"
            class="flex h-6 w-6 items-center justify-center rounded-md text-slate-400 opacity-75 transition hover:bg-white hover:text-[#0E5A8A] hover:shadow-2xs group-hover:opacity-100"
            @click.prevent.stop="store.isolateLayer(layer.slug)"
          >
            <Focus class="h-3.5 w-3.5" />
          </button>

          <span
            :class="[
              'font-mono-tabular flex h-5 min-w-[22px] items-center justify-center rounded-md px-1.5 text-[10px] font-bold',
              store.visibleLayerSlugs.has(layer.slug) && featureCount(layer.slug) > 0
                ? 'bg-[#0E5A8A] text-white'
                : 'border border-[#DCE4EE] bg-white text-slate-500',
            ]"
          >
            {{ featureCount(layer.slug) }}
          </span>
        </div>
      </label>
    </div>
  </div>
</template>
