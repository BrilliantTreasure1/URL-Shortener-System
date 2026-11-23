export function isEmail(value: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim())
}

export function isPhoneNumber(value: string): boolean {
  return /^\+?[0-9]{8,15}$/.test(value.trim())
}

export function isStrongPassword(value: string): boolean {
  return value.length >= 8
}

/** فقط پروتکل http/https معتبر است (همان چیزی که بکاند ذخیره میکند). */
export function isHttpUrl(value: string): boolean {
  try {
    const parsed = new URL(value.trim())
    return parsed.protocol === 'http:' || parsed.protocol === 'https:'
  } catch {
    return false
  }
}
