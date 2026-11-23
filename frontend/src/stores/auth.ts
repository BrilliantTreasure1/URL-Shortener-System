import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { authApi } from '@/api/auth'
import { setAuthToken } from '@/api/client'
import type { LoginRequest, RegisterRequest } from '@/types/api'

const TOKEN_KEY = 'url-shortener:token'
const USER_KEY = 'url-shortener:user'

type SessionUser = { id?: number; email: string; username: string }

function readStoredUser(): SessionUser | null {
  try {
    const raw = localStorage.getItem(USER_KEY)
    return raw ? (JSON.parse(raw) as SessionUser) : null
  } catch {
    return null
  }
}

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string | null>(localStorage.getItem(TOKEN_KEY))
  const user = ref<SessionUser | null>(readStoredUser())
  const isAuthenticated = computed(() => Boolean(token.value))

  // hydration: axios باید از همان ابتدا توken را بشناسد.
  setAuthToken(token.value)

  function applyToken(nextToken: string): void {
    token.value = nextToken
    localStorage.setItem(TOKEN_KEY, nextToken)
    setAuthToken(nextToken)
  }

  function persistUser(nextUser: SessionUser): void {
    user.value = nextUser
    localStorage.setItem(USER_KEY, JSON.stringify(nextUser))
  }

  async function login(payload: LoginRequest): Promise<void> {
    const { data } = await authApi.login(payload)
    applyToken(data.token)
    if (!user.value) {
      persistUser({ email: payload.email, username: '', id: undefined })
    } else if (user.value.email !== payload.email) {
      persistUser({ ...user.value, email: payload.email })
    }
  }

  /** ثبتنام و سپس لاگین خودکار مطابق تصمیم نهایی. */
  async function register(payload: RegisterRequest): Promise<void> {
    const { data } = await authApi.register(payload)
    persistUser({ id: data.id, username: data.username, email: data.email })
    await login({ email: payload.email, password: payload.password })
  }

  function logout(): void {
    token.value = null
    user.value = null
    localStorage.removeItem(TOKEN_KEY)
    localStorage.removeItem(USER_KEY)
    setAuthToken(null)
  }

  return { token, user, isAuthenticated, login, register, logout }
})
