/** آدرس نهایی لینک کوتاه؛ فعلاً localhost:8080، بعداً قابل تغییر از طریق env. */
export function shortLinkUrl(shortCode: string): string {
  const base = (import.meta.env.VITE_SHORT_BASE_URL || 'http://localhost:8080').replace(/\/+$/, '')
  return `${base}/${shortCode}`
}

export function formatNumber(value: number): string {
  return value.toLocaleString('fa-IR')
}

export function formatDate(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return new Intl.DateTimeFormat('fa-IR', {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(date)
}
