import { describe, expect, it } from 'vitest'
import { formatPeriode, formatRupiah, labelHazardAHC } from '@/utils/format'

describe('format utilities', () => {
  it('formats monthly and annual periods in Indonesian', () => {
    expect(formatPeriode(2026, 5)).toBe('Mei 2026')
    expect(formatPeriode(2026, 0)).toBe('Tahun 2026')
  })

  it('formats AHC hazard class labels cleanly', () => {
    expect(labelHazardAHC('tinggi')).toContain('Tinggi')
    expect(labelHazardAHC('belum_diklasifikasi')).toContain('AHC')
  })

  it('formats Indonesian Rupiah cleanly', () => {
    expect(formatRupiah(null)).toBe('—')
    expect(formatRupiah(1500000)).toContain('1.500.000')
  })
})
