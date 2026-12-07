import { describe, expect, it } from 'vitest'
import {
  buildCategoryTree,
  calculatePolygonAreaSqMeters,
  calculatePolylineLengthMeters,
  collectDescendantLayers,
  formatArea,
  formatDistance,
} from '@/utils/spatial'
import type { LayerCategoryGroup } from '@/types/api'

describe('spatial utilities', () => {
  it('builds nested category tree safely and collects descendant layers', () => {
    const flat: LayerCategoryGroup[] = [
      {
        id: 1,
        parent_id: null,
        slug: 'induk',
        nama: 'Induk',
        sort_order: 1,
        layers: [{ id: 10, slug: 'l1', nama: 'Layer 1', geometry_type: 'point', color_hex: '#000', icon_key: 'pin', default_visible: true }],
      },
      {
        id: 2,
        parent_id: 1,
        slug: 'anak',
        nama: 'Anak',
        sort_order: 1,
        layers: [{ id: 11, slug: 'l2', nama: 'Layer 2', geometry_type: 'polygon', color_hex: '#111', icon_key: 'poly', default_visible: false }],
      },
    ]

    const tree = buildCategoryTree(flat)
    expect(tree).toHaveLength(1)
    expect(tree[0]?.children).toHaveLength(1)
    expect(collectDescendantLayers(tree[0]!)).toHaveLength(2)
  })

  it('estimates Haversine distance and polygon area near Kota Langsa', () => {
    const dist = calculatePolylineLengthMeters([
      [97.967, 4.462],
      [97.977, 4.462],
    ])
    expect(dist).toBeGreaterThan(1000)
    expect(dist).toBeLessThan(1200)
    expect(formatDistance(dist)).toContain('km')

    const area = calculatePolygonAreaSqMeters([
      [97.96, 4.46],
      [97.962, 4.46],
      [97.962, 4.462],
      [97.96, 4.462],
    ])
    expect(area).toBeGreaterThan(40000)
    expect(formatArea(area)).toContain('ha')
  })
})
