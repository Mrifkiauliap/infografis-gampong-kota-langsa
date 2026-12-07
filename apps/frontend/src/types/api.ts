export interface ApiEnvelope<T> {
  success: boolean
  message: string
  data: T
  errors?: Record<string, string[]>
  meta?: {
    page: number
    per_page: number
    total_items: number
    total_pages: number
  }
}

export interface RoleSummary {
  id: number
  slug: string
  name: string
  description?: string
  is_system?: boolean
  user_count?: number
  permission_codes?: string[]
}

export interface AuthUser {
  id: number
  name: string
  email: string
  role: RoleSummary
  permissions: string[]
}

export interface AuthTokenPayload {
  access_token: string
  refresh_token: string
  token_type: string
  expires_in: number
  expires_at: string
  refresh_expires_at: string
  user: AuthUser
}

export interface PeriodItem {
  tahun: number
  bulan: number
}

export interface KecamatanInfo {
  id: number
  kode_kecamatan?: string
  nama: string
}

export interface LayerAttributeTemplate {
  key: string
  label: string
  unit?: string
  type?: 'text' | 'number'
}

export interface LayerCategoryItem {
  id: number
  parent_id: number | null
  slug: string
  nama: string
  icon_key: string
  description: string
  sort_order: number
}

export interface LayerSummary {
  id: number
  category_id?: number
  slug: string
  nama: string
  geometry_type: 'polygon' | 'line' | 'point' | 'mixed'
  color_hex: string
  icon_key: string
  description?: string
  default_attributes?: LayerAttributeTemplate[]
  default_visible: boolean
  sort_order?: number
  is_active?: boolean
}

export interface LayerCategoryGroup {
  id: number
  parent_id: number | null
  slug: string
  nama: string
  icon_key?: string
  description?: string
  sort_order: number
  layers: LayerSummary[]
}

export interface AdminFeatureRecord {
  id: number
  layer_id: number
  gampong_id: number | null
  gampong_slug: string
  nama: string
  deskripsi: string
  geometry_type: string
  latitude: string | null
  longitude: string | null
  geometry: GeoJSONGeometry
  properties?: Record<string, unknown>
  recorded_at: string | null
}

export interface BootstrapData {
  available_years: number[]
  default_year: number
  available_periods: PeriodItem[]
  default_period: PeriodItem
  kecamatan: KecamatanInfo[]
  layer_categories: LayerCategoryGroup[]
}

export interface CenterPoint {
  lat: number
  lng: number
}

export interface GampongSummary {
  id: number
  slug: string
  kode_gampong: string
  nama: string
  kategori: string
  status: 'active' | 'draft'
  is_evacuation_hub: boolean
  kecamatan: KecamatanInfo
  center: CenterPoint | null
  cover_media_id: number | null
}

export interface MediaItem {
  id: number
  title: string
  caption: string
  file_endpoint: string
  is_cover: boolean
}

export interface SDGParameterItem {
  id?: number
  param_name: string
  param_value: number
  target_value?: number | null
  unit: string
  notes?: string
}

export interface SDGScoreItem {
  code: string
  title: string
  icon_key: string
  color_hex: string
  score: number
  score_source: 'calculated' | 'manual'
  notes?: string
  parameters: SDGParameterItem[]
}

export interface StatisticsItem {
  luas_wilayah_km2: number | null
  jumlah_penduduk: number | null
  kepala_keluarga: number | null
  garis_pantai_km: number | null
  ekosistem_mangrove_ha: number | null
  sumber_data: string
}

export interface IndicatorItem {
  code: string
  label: string
  value: number
  unit: string
  color_key: string
}

export interface GampongProfile {
  id: number
  slug: string
  kode_gampong: string
  nama: string
  status: 'active' | 'draft'
  is_evacuation_hub: boolean
  kecamatan: KecamatanInfo
  kota: string
  kategori: string
  deskripsi: string
  center: CenterPoint | null
  tahun: number
  bulan: number
  available_periods: PeriodItem[]
  gallery: MediaItem[]
  sdg_scores: SDGScoreItem[]
  statistics: StatisticsItem | null
  key_indicators: IndicatorItem[]
}

export interface GeoJSONGeometry {
  type: string
  coordinates: unknown
}

export interface GeoJSONFeature {
  type: 'Feature'
  properties: Record<string, unknown>
  geometry: GeoJSONGeometry
}

export interface GeoJSONFeatureCollection {
  type: 'FeatureCollection'
  features: GeoJSONFeature[]
}

export interface EvacuationSnapshot {
  id: number
  gampong_id: number | null
  gampong_nama: string
  gampong_slug: string
  nama_lokasi: string
  asal_lat: number
  asal_lng: number
  tujuan_nama: string
  tujuan_lat: number
  tujuan_lng: number
  ahc_hazard_level: 'belum_diklasifikasi' | 'rendah' | 'sedang' | 'tinggi' | 'sangat_tinggi'
  ahc_parameters?: Record<string, unknown>
  route_geojson?: GeoJSONGeometry | null
  kedalaman_cm: number | null
  periode_bulan?: string
  catatan?: string
  created_at: string
  updated_at: string
}

export interface InfrastructurePlan {
  id: number
  gampong_id: number
  gampong_nama: string
  gampong_slug: string
  nama_rencana: string
  kategori: string
  status_rencana: 'diusulkan' | 'perencanaan' | 'prioritas' | 'berjalan' | 'selesai'
  tahun_target: number | null
  bulan_target: number | null
  estimasi_biaya: number | null
  latitude: number | null
  longitude: number | null
  deskripsi?: string
  created_at: string
  updated_at: string
}

export interface PermissionItem {
  id: number
  code: string
  name: string
  group_name: string
  description?: string
}

export interface PermissionGroup {
  group_name: string
  permissions: PermissionItem[]
}

export interface UserAccount {
  id: number
  name: string
  email: string
  is_active: boolean
  last_login_at: string | null
  role: RoleSummary
}
