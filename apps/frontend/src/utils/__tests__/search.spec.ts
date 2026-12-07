import { describe, expect, it } from 'vitest'
import { scoreCandidateFields, scoreSearchMatch } from '@/utils/search'

describe('scoreSearchMatch & scoreCandidateFields', () => {
  it('memberikan peringkat dari cocok persis, awalan, batas kata, substring, multi-kata, hingga fuzzy', () => {
    const exact = scoreSearchMatch('Sidodadi', 'sidodadi')
    const startsWith = scoreSearchMatch('Sidodadi', 'sido')
    const wordPrefix = scoreSearchMatch('Gampong Pondok Keumuning', 'keu')
    const substring = scoreSearchMatch('Titik Pantau Kualitas Air', 'antau')
    const multiToken = scoreSearchMatch('Mangrove Gampong Sungai Pauh', 'mangrove pauh')
    const fuzzy = scoreSearchMatch('Sidodadi', 'siddadi')

    expect(exact).toBe(100)
    expect(startsWith).toBe(85)
    expect(wordPrefix).toBe(70)
    expect(substring).toBe(55)
    expect(multiToken).toBe(40)
    expect(fuzzy).toBe(20)
    expect(exact).toBeGreaterThan(startsWith)
    expect(startsWith).toBeGreaterThan(wordPrefix)
    expect(wordPrefix).toBeGreaterThan(substring)
    expect(substring).toBeGreaterThan(multiToken)
    expect(multiToken).toBeGreaterThan(fuzzy)
  })

  it('mengembalikan 0 jika input kosong atau tidak cocok', () => {
    expect(scoreSearchMatch('Gampong Sidorejo', '')).toBe(0)
    expect(scoreSearchMatch('', 'sidorejo')).toBe(0)
    expect(scoreSearchMatch('Gampong Sidorejo', 'xyz123')).toBe(0)
  })

  it('mengambil skor terbaik dari beberapa kandidat kolom', () => {
    const score = scoreCandidateFields(
      [null, 'Gampong Pondok Pabrik', 'Kecamatan Langsa Lama'],
      'lama',
    )
    expect(score).toBe(70)
  })
})
