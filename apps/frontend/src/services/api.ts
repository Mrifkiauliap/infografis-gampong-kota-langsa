import type {
  AdminFeatureRecord,
  ApiEnvelope,
  AuthTokenPayload,
  AuthUser,
  BootstrapData,
  EvacuationSnapshot,
  GampongProfile,
  GampongSummary,
  GeoJSONFeatureCollection,
  GeoJSONGeometry,
  IndicatorItem,
  InfrastructurePlan,
  LayerAttributeTemplate,
  LayerCategoryItem,
  LayerSummary,
  PermissionGroup,
  RoleSummary,
  SDGParameterItem,
  StatisticsItem,
  UserAccount,
} from '@/types/api'

const ACCESS_TOKEN_KEY = 'langsa_access_token'
const REFRESH_TOKEN_KEY = 'langsa_refresh_token'

export class ApiError extends Error {
  status: number
  errors?: Record<string, string[]>

  constructor(message: string, status: number, errors?: Record<string, string[]>) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.errors = errors
  }
}

export function getStoredTokens() {
  return {
    accessToken: localStorage.getItem(ACCESS_TOKEN_KEY) || '',
    refreshToken: localStorage.getItem(REFRESH_TOKEN_KEY) || '',
  }
}

export function saveTokens(accessToken: string, refreshToken: string) {
  localStorage.setItem(ACCESS_TOKEN_KEY, accessToken)
  localStorage.setItem(REFRESH_TOKEN_KEY, refreshToken)
}

export function clearTokens() {
  localStorage.removeItem(ACCESS_TOKEN_KEY)
  localStorage.removeItem(REFRESH_TOKEN_KEY)
}

let refreshPromise: Promise<string | null> | null = null

async function tryRefreshAccessToken(): Promise<string | null> {
  if (refreshPromise) {
    return refreshPromise
  }
  const { refreshToken } = getStoredTokens()
  if (!refreshToken) {
    return null
  }
  refreshPromise = (async () => {
    try {
      const res = await fetch('/api/v1/auth/refresh', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ refresh_token: refreshToken }),
      })
      if (!res.ok) {
        clearTokens()
        return null
      }
      const body = (await res.json()) as ApiEnvelope<AuthTokenPayload>
      if (!body.success || !body.data?.access_token) {
        clearTokens()
        return null
      }
      saveTokens(body.data.access_token, body.data.refresh_token)
      return body.data.access_token
    } catch {
      return null
    } finally {
      refreshPromise = null
    }
  })()
  return refreshPromise
}

async function request<T>(
  path: string,
  options: RequestInit = {},
  retryOn401 = true,
): Promise<ApiEnvelope<T>> {
  const { accessToken } = getStoredTokens()
  const headers = new Headers(options.headers)
  if (!(options.body instanceof FormData) && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }
  if (accessToken) {
    headers.set('Authorization', `Bearer ${accessToken}`)
  }

  const res = await fetch(`/api/v1${path}`, {
    ...options,
    headers,
  })

  if (res.status === 401 && retryOn401 && path !== '/auth/login' && path !== '/auth/refresh') {
    const newAccess = await tryRefreshAccessToken()
    if (newAccess) {
      return request<T>(path, options, false)
    }
    clearTokens()
    window.dispatchEvent(new CustomEvent('auth:expired'))
  }

  const text = await res.text()
  let parsed: ApiEnvelope<T>
  try {
    parsed = JSON.parse(text) as ApiEnvelope<T>
  } catch {
    throw new ApiError(res.ok ? 'Respon server tidak valid' : `HTTP ${res.status}`, res.status)
  }

  if (!res.ok || !parsed.success) {
    throw new ApiError(parsed.message || `Permintaan gagal (${res.status})`, res.status, parsed.errors)
  }

  return parsed
}

export async function fetchProtectedBlobUrl(endpoint: string): Promise<string> {
  const { accessToken } = getStoredTokens()
  const url = endpoint.startsWith('/api/') ? endpoint : `/api/v1${endpoint}`
  let res = await fetch(url, {
    headers: accessToken ? { Authorization: `Bearer ${accessToken}` } : {},
  })
  if (res.status === 401) {
    const fresh = await tryRefreshAccessToken()
    if (fresh) {
      res = await fetch(url, { headers: { Authorization: `Bearer ${fresh}` } })
    }
  }
  if (!res.ok) {
    throw new ApiError('Gagal memuat berkas media', res.status)
  }
  const blob = await res.blob()
  return URL.createObjectURL(blob)
}

export const api = {
  async login(email: string, password: string) {
    const res = await request<AuthTokenPayload>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    }, false)
    saveTokens(res.data.access_token, res.data.refresh_token)
    return res.data
  },

  async me() {
    const res = await request<AuthUser>('/auth/me')
    return res.data
  },

  async updateProfile(payload: { name: string; email: string }) {
    const res = await request<AuthUser>('/auth/me', {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
    return res.data
  },

  async changePassword(payload: { current_password: string; new_password: string }) {
    await request<null>('/auth/password', {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
  },

  async logoutAllDevices() {
    try {
      await request<null>('/auth/logout', {
        method: 'POST',
        body: JSON.stringify({ all_devices: true }),
      })
    } finally {
      clearTokens()
    }
  },

  async logout() {
    const { refreshToken } = getStoredTokens()
    try {
      await request<null>('/auth/logout', {
        method: 'POST',
        body: JSON.stringify({ refresh_token: refreshToken }),
      })
    } finally {
      clearTokens()
    }
  },

  async bootstrap() {
    const res = await request<BootstrapData>('/bootstrap')
    return res.data
  },

  async listGampong(params?: { q?: string; kecamatan_id?: number; status?: string }) {
    const qs = new URLSearchParams({ per_page: '100' })
    if (params?.q) qs.set('q', params.q)
    if (params?.kecamatan_id) qs.set('kecamatan_id', String(params.kecamatan_id))
    if (params?.status) qs.set('status', params.status)
    const res = await request<GampongSummary[]>(`/gampong?${qs.toString()}`)
    return res.data
  },

  async getBoundaries(kecamatanId?: number) {
    const qs = kecamatanId ? `?kecamatan_id=${kecamatanId}` : ''
    const res = await request<GeoJSONFeatureCollection>(`/gampong/boundaries${qs}`)
    return res.data
  },

  async getGampongDetail(slug: string, tahun?: number, bulan?: number) {
    const qs = new URLSearchParams()
    if (tahun) qs.set('tahun', String(tahun))
    if (bulan !== undefined) qs.set('bulan', String(bulan))
    const suffix = qs.toString() ? `?${qs.toString()}` : ''
    const res = await request<GampongProfile>(`/gampong/${slug}${suffix}`)
    return res.data
  },

  async updateGampong(
    id: number,
    payload: {
      kecamatan_id: number
      kode_gampong: string
      slug: string
      nama: string
      kategori: string
      deskripsi: string
      center_lat: number | null
      center_lng: number | null
      is_evacuation_hub: boolean
      status: 'active' | 'draft'
    },
  ) {
    const res = await request<GampongProfile>(`/gampong/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
    return res.data
  },

  async upsertStatistics(id: number, payload: StatisticsItem & { tahun: number; bulan: number }) {
    await request<null>(`/gampong/${id}/statistics`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
  },

  async upsertSDGs(
    id: number,
    payload: {
      tahun: number
      bulan: number
      scores: Array<{
        code: string
        score: number
        score_source: 'calculated' | 'manual'
        notes: string
        parameters: SDGParameterItem[]
      }>
    },
  ) {
    await request<null>(`/gampong/${id}/sdgs`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
  },

  async replaceIndicators(
    id: number,
    payload: { tahun: number; bulan: number; indicators: IndicatorItem[] },
  ) {
    await request<null>(`/gampong/${id}/indicators`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
  },

  async uploadMedia(gampongId: number, file: File, title: string, caption: string, isCover = false) {
    const fd = new FormData()
    fd.append('file', file)
    fd.append('title', title)
    fd.append('caption', caption)
    fd.append('is_cover', isCover ? 'true' : 'false')
    const res = await request<{ id: number; file_endpoint: string }>(`/gampong/${gampongId}/media`, {
      method: 'POST',
      body: fd,
    })
    return res.data
  },

  async deleteMedia(mediaId: number) {
    await request<null>(`/media/${mediaId}`, { method: 'DELETE' })
  },

  async getLayerFeatures(layerSlug: string): Promise<GeoJSONFeatureCollection> {
    const res = await request<{
      layer?: { slug: string; nama: string; color_hex: string; icon_key: string }
      feature_collection?: GeoJSONFeatureCollection
      features?: GeoJSONFeatureCollection['features']
      type?: 'FeatureCollection'
    }>(`/layers/${layerSlug}/features`)
    const fc = res.data?.feature_collection ?? {
      type: 'FeatureCollection' as const,
      features: res.data?.features ?? [],
    }
    return {
      type: 'FeatureCollection',
      features: (fc.features ?? []).map((feat) => {
        const rawProps = (feat.properties ?? {}) as Record<string, unknown>
        const attrs =
          rawProps.attributes && typeof rawProps.attributes === 'object'
            ? (rawProps.attributes as Record<string, unknown>)
            : {}
        return {
          ...feat,
          properties: {
            ...attrs,
            ...rawProps,
          },
        }
      }),
    }
  },

  async listLayerCategories() {
    const res = await request<LayerCategoryItem[]>('/layer-categories')
    return res.data
  },

  async createLayerCategory(payload: {
    parent_id: number | null
    nama: string
    slug?: string
    icon_key?: string
    description?: string
    sort_order?: number
  }) {
    const res = await request<LayerCategoryItem>('/layer-categories', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    return res.data
  },

  async updateLayerCategory(
    id: number,
    payload: {
      parent_id: number | null
      nama: string
      slug?: string
      icon_key?: string
      description?: string
      sort_order?: number
    },
  ) {
    const res = await request<LayerCategoryItem>(`/layer-categories/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
    return res.data
  },

  async deleteLayerCategory(id: number) {
    await request<null>(`/layer-categories/${id}`, { method: 'DELETE' })
  },

  async listAllLayers() {
    const res = await request<LayerSummary[]>('/layers')
    return res.data
  },

  async createLayer(payload: {
    category_id: number
    nama: string
    slug?: string
    geometry_type: 'polygon' | 'line' | 'point' | 'mixed'
    color_hex: string
    icon_key?: string
    description?: string
    default_attributes?: LayerAttributeTemplate[]
    default_visible?: boolean
    sort_order?: number
    is_active?: boolean
  }) {
    const res = await request<LayerSummary>('/layers', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    return res.data
  },

  async updateLayer(
    id: number,
    payload: {
      category_id: number
      nama: string
      slug?: string
      geometry_type: 'polygon' | 'line' | 'point' | 'mixed'
      color_hex: string
      icon_key?: string
      description?: string
      default_attributes?: LayerAttributeTemplate[]
      default_visible?: boolean
      sort_order?: number
      is_active?: boolean
    },
  ) {
    const res = await request<LayerSummary>(`/layers/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
    return res.data
  },

  async deleteLayer(id: number) {
    await request<null>(`/layers/${id}`, { method: 'DELETE' })
  },

  async importLayerGeoJSON(
    layerId: number,
    geojson: Record<string, unknown>,
    replace = false,
  ) {
    const suffix = replace ? '?replace=true' : ''
    const res = await request<{ imported_count: number; replaced: boolean }>(
      `/layers/${layerId}/import-geojson${suffix}`,
      {
        method: 'POST',
        body: JSON.stringify(geojson),
      },
    )
    return res.data
  },

  async listLayerFeaturesAdmin(layerId: number) {
    const res = await request<AdminFeatureRecord[]>(`/layers/${layerId}/features`)
    return res.data
  },

  async createFeature(payload: {
    layer_id: number
    gampong_id: number | null
    nama: string
    deskripsi: string
    geometry: GeoJSONGeometry
    properties: Record<string, unknown>
    recorded_at?: string
  }) {
    const res = await request<{ id: number }>('/features', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    return res.data
  },

  async updateFeature(
    id: number,
    payload: {
      layer_id: number
      gampong_id: number | null
      nama: string
      deskripsi: string
      geometry: GeoJSONGeometry
      properties: Record<string, unknown>
      recorded_at?: string
    },
  ) {
    await request<unknown>(`/features/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
  },

  async deleteFeature(id: number) {
    await request<null>(`/features/${id}`, { method: 'DELETE' })
  },

  async listEvacuationSnapshots(params?: { gampong_id?: number; ahc_hazard_level?: string }) {
    const qs = new URLSearchParams()
    if (params?.gampong_id) qs.set('gampong_id', String(params.gampong_id))
    if (params?.ahc_hazard_level) qs.set('ahc_hazard_level', params.ahc_hazard_level)
    const suffix = qs.toString() ? `?${qs.toString()}` : ''
    const res = await request<EvacuationSnapshot[]>(`/evacuation-snapshots${suffix}`)
    return res.data
  },

  async createEvacuationSnapshot(payload: {
    gampong_id: number | null
    nama_lokasi: string
    asal_lat: number
    asal_lng: number
    tujuan_nama: string
    tujuan_lat: number
    tujuan_lng: number
    ahc_hazard_level: string
    ahc_parameters?: Record<string, unknown>
    route_geojson?: GeoJSONGeometry | null
    kedalaman_cm: number | null
    periode_bulan: string
    catatan: string
  }) {
    const res = await request<EvacuationSnapshot>('/evacuation-snapshots', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    return res.data
  },

  async deleteEvacuationSnapshot(id: number) {
    await request<null>(`/evacuation-snapshots/${id}`, { method: 'DELETE' })
  },

  async listInfrastructurePlans(params?: { gampong_id?: number; status_rencana?: string }) {
    const qs = new URLSearchParams()
    if (params?.gampong_id) qs.set('gampong_id', String(params.gampong_id))
    if (params?.status_rencana) qs.set('status_rencana', params.status_rencana)
    const suffix = qs.toString() ? `?${qs.toString()}` : ''
    const res = await request<InfrastructurePlan[]>(`/infrastructure-plans${suffix}`)
    return res.data
  },

  async createInfrastructurePlan(payload: {
    gampong_id: number
    nama_rencana: string
    kategori: string
    status_rencana: string
    tahun_target: number | null
    bulan_target: number | null
    estimasi_biaya: number | null
    latitude: number | null
    longitude: number | null
    deskripsi: string
  }) {
    const res = await request<InfrastructurePlan>('/infrastructure-plans', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    return res.data
  },

  async updateInfrastructurePlan(
    id: number,
    payload: {
      gampong_id: number
      nama_rencana: string
      kategori: string
      status_rencana: string
      tahun_target: number | null
      bulan_target: number | null
      estimasi_biaya: number | null
      latitude: number | null
      longitude: number | null
      deskripsi: string
    },
  ) {
    const res = await request<InfrastructurePlan>(`/infrastructure-plans/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
    return res.data
  },

  async deleteInfrastructurePlan(id: number) {
    await request<null>(`/infrastructure-plans/${id}`, { method: 'DELETE' })
  },

  async listPermissions() {
    const res = await request<PermissionGroup[]>('/permissions')
    return res.data
  },

  async listRoles() {
    const res = await request<RoleSummary[]>('/roles')
    return res.data
  },

  async getRole(id: number) {
    const res = await request<RoleSummary>(`/roles/${id}`)
    return res.data
  },

  async createRole(payload: { name: string; slug?: string; description: string; permission_codes: string[] }) {
    const res = await request<RoleSummary>('/roles', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    return res.data
  },

  async updateRole(id: number, payload: { name: string; description: string; permission_codes: string[] }) {
    const res = await request<RoleSummary>(`/roles/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
    return res.data
  },

  async deleteRole(id: number) {
    await request<null>(`/roles/${id}`, { method: 'DELETE' })
  },

  async listUsers() {
    const res = await request<UserAccount[]>('/users?per_page=100')
    return res.data
  },

  async createUser(payload: { name: string; email: string; password: string; role_id: number }) {
    const res = await request<UserAccount>('/users', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    return res.data
  },

  async updateUser(id: number, payload: { name: string; role_id: number; is_active: boolean }) {
    const res = await request<UserAccount>(`/users/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
    return res.data
  },

  async resetUserPassword(id: number, password: string) {
    await request<null>(`/users/${id}/reset-password`, {
      method: 'PUT',
      body: JSON.stringify({ password }),
    })
  },
}
