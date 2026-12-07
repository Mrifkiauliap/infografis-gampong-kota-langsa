import type { LayerCategoryGroup, LayerSummary } from '@/types/api'

export interface CategoryTreeNode extends LayerCategoryGroup {
  children: CategoryTreeNode[]
}

/**
 * Membangun struktur pohon kategori hierarki dari daftar flat (`parent_id`),
 * aman terhadap siklus parent atau node yatim (orphan).
 */
export function buildCategoryTree(categories: LayerCategoryGroup[]): CategoryTreeNode[] {
  const byId = new Map<number, CategoryTreeNode>()
  for (const c of categories) {
    byId.set(c.id, { ...c, children: [] })
  }

  const roots: CategoryTreeNode[] = []
  for (const node of byId.values()) {
    const pid = node.parent_id
    if (pid && pid !== node.id && byId.has(pid) && !createsCycle(node.id, pid, byId)) {
      byId.get(pid)!.children.push(node)
    } else {
      roots.push(node)
    }
  }

  const sortNodes = (nodes: CategoryTreeNode[]) => {
    nodes.sort((a, b) => (a.sort_order - b.sort_order) || (a.id - b.id))
    for (const n of nodes) {
      n.layers = [...n.layers].sort((a, b) => ((a.sort_order ?? 0) - (b.sort_order ?? 0)) || (a.id - b.id))
      sortNodes(n.children)
    }
  }
  sortNodes(roots)
  return roots
}

function createsCycle(nodeId: number, candidateParentId: number, byId: Map<number, CategoryTreeNode>): boolean {
  let cur: number | null | undefined = candidateParentId
  const visited = new Set<number>([nodeId])
  while (cur) {
    if (visited.has(cur)) return true
    visited.add(cur)
    cur = byId.get(cur)?.parent_id
  }
  return false
}

export function collectDescendantLayers(node: CategoryTreeNode): LayerSummary[] {
  const all: LayerSummary[] = [...node.layers]
  for (const child of node.children) {
    all.push(...collectDescendantLayers(child))
  }
  return all
}

const EARTH_RADIUS_M = 6371008.8

function toRad(deg: number): number {
  return (deg * Math.PI) / 180
}

/**
 * Menghitung panjang polyline ([lng, lat]) dalam satuan meter menggunakan rumus Haversine.
 */
export function calculatePolylineLengthMeters(coords: Array<[number, number]>): number {
  if (coords.length < 2) return 0
  let total = 0
  for (let i = 1; i < coords.length; i++) {
    const p1 = coords[i - 1]
    const p2 = coords[i]
    if (!p1 || !p2) continue
    const dLat = toRad(p2[1] - p1[1])
    const dLng = toRad(p2[0] - p1[0])
    const lat1 = toRad(p1[1])
    const lat2 = toRad(p2[1])
    const a =
      Math.sin(dLat / 2) * Math.sin(dLat / 2) +
      Math.cos(lat1) * Math.cos(lat2) * Math.sin(dLng / 2) * Math.sin(dLng / 2)
    total += 2 * EARTH_RADIUS_M * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a))
  }
  return total
}

/**
 * Mengestimasi luas poligon ([lng, lat]) dalam m2 menggunakan proyeksi equirectangular lokal & rumus shoelace.
 */
export function calculatePolygonAreaSqMeters(coords: Array<[number, number]>): number {
  if (coords.length < 3) return 0
  let sumLat = 0
  for (const pt of coords) {
    sumLat += pt[1]
  }
  const refLatRad = toRad(sumLat / coords.length)
  const cosLat = Math.cos(refLatRad)

  let areaSum = 0
  for (let i = 0; i < coords.length; i++) {
    const cur = coords[i]
    const nxt = coords[(i + 1) % coords.length]
    if (!cur || !nxt) continue
    const x1 = toRad(cur[0]) * EARTH_RADIUS_M * cosLat
    const y1 = toRad(cur[1]) * EARTH_RADIUS_M
    const x2 = toRad(nxt[0]) * EARTH_RADIUS_M * cosLat
    const y2 = toRad(nxt[1]) * EARTH_RADIUS_M
    areaSum += x1 * y2 - x2 * y1
  }
  return Math.abs(areaSum) / 2
}

export function formatDistance(meters: number): string {
  if (meters >= 1000) {
    return `${(meters / 1000).toFixed(2)} km`
  }
  return `${Math.round(meters)} m`
}

export function formatArea(sqMeters: number): string {
  if (sqMeters >= 10000) {
    return `${(sqMeters / 10000).toFixed(2)} ha`
  }
  return `${Math.round(sqMeters)} m²`
}

export function geometryTypeLabel(geomType: string): string {
  switch (geomType) {
    case 'polygon':
      return 'Poligon Area'
    case 'point':
      return 'Titik Pinpoint'
    case 'line':
      return 'Garis / Jalur'
    case 'mixed':
      return 'Campuran'
    default:
      return geomType
  }
}
