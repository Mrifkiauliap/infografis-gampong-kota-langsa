import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { api } from '@/services/api'
import type {
  BootstrapData,
  EvacuationSnapshot,
  GampongProfile,
  GampongSummary,
  GeoJSONFeature,
  GeoJSONFeatureCollection,
  InfrastructurePlan,
  LayerSummary,
} from '@/types/api'
import { buildCategoryTree, collectDescendantLayers, type CategoryTreeNode } from '@/utils/spatial'

export type BasemapId = 'google_hybrid' | 'google_sat' | 'esri_sat' | 'osm' | 'topo'

export const useDashboardStore = defineStore('dashboard', () => {
  const bootstrap = ref<BootstrapData | null>(null)
  const gampongs = ref<GampongSummary[]>([])
  const boundaries = ref<GeoJSONFeatureCollection | null>(null)
  const activeGampong = ref<GampongProfile | null>(null)
  const activeSlug = ref('')
  const selectedYear = ref(2026)
  const selectedMonth = ref(5)
  const searchQuery = ref('')

  const visibleLayerSlugs = ref<Set<string>>(new Set())
  const layerFeatures = ref<Record<string, GeoJSONFeatureCollection>>({})
  const opacity = ref(0.65)
  const basemap = ref<BasemapId>('google_hybrid')
  const is3D = ref(false)

  const snapshots = ref<EvacuationSnapshot[]>([])
  const infrastructurePlans = ref<InfrastructurePlan[]>([])
  const selectedFeature = ref<{ layerSlug: string; feature: GeoJSONFeature } | null>(null)

  const loadingDashboard = ref(false)
  const loadingProfile = ref(false)
  const errorMessage = ref('')

  const categoryTree = computed<CategoryTreeNode[]>(() => {
    return buildCategoryTree(bootstrap.value?.layer_categories ?? [])
  })

  const allLayers = computed<LayerSummary[]>(() => {
    if (!bootstrap.value) return []
    return bootstrap.value.layer_categories.flatMap((c) => c.layers)
  })

  const filteredGampongs = computed(() => {
    const q = searchQuery.value.trim().toLowerCase()
    if (!q) return gampongs.value
    return gampongs.value.filter(
      (g) =>
        g.nama.toLowerCase().includes(q) ||
        g.kecamatan.nama.toLowerCase().includes(q) ||
        g.kategori.toLowerCase().includes(q),
    )
  })

  async function initDashboard() {
    loadingDashboard.value = true
    errorMessage.value = ''
    try {
      const [bootData, gampongList, boundaryData, snapList, infraList] = await Promise.all([
        api.bootstrap(),
        api.listGampong(),
        api.getBoundaries(),
        api.listEvacuationSnapshots(),
        api.listInfrastructurePlans(),
      ])

      bootstrap.value = bootData
      gampongs.value = gampongList
      boundaries.value = boundaryData
      snapshots.value = snapList
      infrastructurePlans.value = infraList

      if (bootData.default_period?.tahun) {
        selectedYear.value = bootData.default_period.tahun
        selectedMonth.value = bootData.default_period.bulan
      }

      const defaults = new Set<string>()
      for (const cat of bootData.layer_categories) {
        for (const layer of cat.layers) {
          if (layer.default_visible) {
            defaults.add(layer.slug)
          }
        }
      }
      visibleLayerSlugs.value = defaults

      await loadVisibleLayers()

      if (gampongList.length > 0 && gampongList[0]) {
        const target =
          gampongList.find((g) => g.is_evacuation_hub) || gampongList[0]
        if (target) {
          await selectGampong(target.slug)
        }
      }
    } catch (err) {
      errorMessage.value = err instanceof Error ? err.message : 'Gagal memuat data dasbor'
    } finally {
      loadingDashboard.value = false
    }
  }

  async function selectGampong(slug: string, tahun?: number, bulan?: number) {
    if (!slug) return
    activeSlug.value = slug
    loadingProfile.value = true
    try {
      const y = tahun ?? selectedYear.value
      const m = bulan ?? selectedMonth.value
      const profile = await api.getGampongDetail(slug, y, m)
      activeGampong.value = profile
      selectedYear.value = profile.tahun
      selectedMonth.value = profile.bulan
    } finally {
      loadingProfile.value = false
    }
  }

  async function refreshActiveGampong() {
    if (!activeSlug.value) return
    await selectGampong(activeSlug.value, selectedYear.value, selectedMonth.value)
  }

  async function loadVisibleLayers() {
    const slugs = Array.from(visibleLayerSlugs.value)
    await Promise.all(
      slugs.map(async (slug) => {
        if (!layerFeatures.value[slug]) {
          try {
            layerFeatures.value[slug] = await api.getLayerFeatures(slug)
          } catch {
            // Biarkan layer lain tetap dimuat
          }
        }
      }),
    )
  }

  async function reloadLayer(slug: string) {
    layerFeatures.value[slug] = await api.getLayerFeatures(slug)
  }

  async function toggleLayer(slug: string, checked: boolean) {
    const next = new Set(visibleLayerSlugs.value)
    if (checked) {
      next.add(slug)
    } else {
      next.delete(slug)
    }
    visibleLayerSlugs.value = next
    if (checked && !layerFeatures.value[slug]) {
      layerFeatures.value[slug] = await api.getLayerFeatures(slug)
    }
  }

  async function toggleCategoryTree(node: CategoryTreeNode, checked: boolean) {
    const layers = collectDescendantLayers(node)
    const next = new Set(visibleLayerSlugs.value)
    for (const l of layers) {
      if (checked) next.add(l.slug)
      else next.delete(l.slug)
    }
    visibleLayerSlugs.value = next
    if (checked) {
      await loadVisibleLayers()
    }
  }

  async function setAllLayersVisible(visible: boolean) {
    if (visible) {
      visibleLayerSlugs.value = new Set(allLayers.value.map((l) => l.slug))
      await loadVisibleLayers()
    } else {
      visibleLayerSlugs.value = new Set()
    }
  }

  async function isolateLayer(slug: string) {
    visibleLayerSlugs.value = new Set([slug])
    if (!layerFeatures.value[slug]) {
      layerFeatures.value[slug] = await api.getLayerFeatures(slug)
    }
  }

  async function refreshBootstrap() {
    bootstrap.value = await api.bootstrap()
    await loadVisibleLayers()
  }

  async function refreshSnapshots() {
    snapshots.value = await api.listEvacuationSnapshots()
  }

  async function refreshInfrastructurePlans() {
    infrastructurePlans.value = await api.listInfrastructurePlans()
  }

  async function refreshBoundaries() {
    boundaries.value = await api.getBoundaries()
    gampongs.value = await api.listGampong()
  }

  return {
    bootstrap,
    gampongs,
    filteredGampongs,
    boundaries,
    activeGampong,
    activeSlug,
    selectedYear,
    selectedMonth,
    searchQuery,
    visibleLayerSlugs,
    layerFeatures,
    opacity,
    basemap,
    is3D,
    snapshots,
    infrastructurePlans,
    selectedFeature,
    loadingDashboard,
    loadingProfile,
    errorMessage,
    categoryTree,
    allLayers,
    initDashboard,
    selectGampong,
    refreshActiveGampong,
    refreshBootstrap,
    loadVisibleLayers,
    reloadLayer,
    toggleLayer,
    toggleCategoryTree,
    setAllLayersVisible,
    isolateLayer,
    refreshSnapshots,
    refreshInfrastructurePlans,
    refreshBoundaries,
  }
})
