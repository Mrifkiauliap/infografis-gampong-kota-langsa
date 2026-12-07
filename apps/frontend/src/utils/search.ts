/**
 * Menghitung skor kemiripan antara teks sumber dan kata kunci pencarian.
 * Mengembalikan 0 jika tidak cocok, hingga 100 untuk kecocokan persis.
 */
export function scoreSearchMatch(haystack: string, query: string): number {
  const h = haystack.trim().toLowerCase()
  const q = query.trim().toLowerCase()
  if (!h || !q) return 0

  if (h === q) return 100
  if (h.startsWith(q)) return 85

  const words = h.split(/[\s/,._()-]+/).filter(Boolean)
  if (words.some((w) => w.startsWith(q))) return 70

  if (h.includes(q)) return 55

  const tokens = q.split(/\s+/).filter(Boolean)
  if (tokens.length > 1 && tokens.every((token) => h.includes(token))) {
    return 40
  }

  const compactQuery = q.replace(/\s+/g, '')
  if (compactQuery.length >= 2) {
    let qi = 0
    for (let hi = 0; hi < h.length && qi < compactQuery.length; hi++) {
      if (h[hi] === compactQuery[qi]) {
        qi++
      }
    }
    if (qi === compactQuery.length) {
      return 20
    }
  }

  return 0
}

/**
 * Mengambil skor kecocokan tertinggi dari beberapa kolom teks kandidat.
 */
export function scoreCandidateFields(
  fields: Array<string | undefined | null>,
  query: string,
): number {
  let best = 0
  for (const field of fields) {
    if (!field) continue
    const score = scoreSearchMatch(field, query)
    if (score > best) best = score
    if (best === 100) break
  }
  return best
}
