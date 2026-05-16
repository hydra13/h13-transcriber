export function formatTimestamp(ms: number): string {
  const safe = Math.max(0, Math.floor(ms / 1000))
  const h = Math.floor(safe / 3600)
  const m = Math.floor((safe % 3600) / 60)
  const s = safe % 60

  return [h, m, s].map((value) => String(value).padStart(2, '0')).join(':')
}

export function formatPercent(value: number): string {
  return `${Math.round(Math.max(0, Math.min(1, value)) * 100)}%`
}
