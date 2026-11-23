import axios, { AxiosError, type InternalAxiosRequestConfig } from 'axios'
import type { ApiError } from '@/types/api'

const TOKEN_HEADER = 'Authorization'

let authToken: string | null = null
let unauthorizedHandler: (() => void) | null = null

/** توکن فعلی را به کلاینت axios تزریق میکند (بدون وابستگی چرخهای به Pinia). */
export function setAuthToken(token: string | null): void {
  authToken = token
}

/** هندلر 401 توسط استور احراز هویت ثبت میشود. */
export function setUnauthorizedHandler(handler: () => void): void {
  unauthorizedHandler = handler
}

export const http = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api',
  timeout: 15000,
  headers: { 'Content-Type': 'application/json' },
})

http.interceptors.request.use((config: InternalAxiosRequestConfig) => {
  if (authToken) {
    config.headers.set(TOKEN_HEADER, `Bearer ${authToken}`)
  }
  return config
})

http.interceptors.response.use(
  (response) => response,
  (error: AxiosError<ApiError>) => {
    const isAuthRequest = error.config?.url?.includes('/users/') ?? false
    if (error.response?.status === 401 && !isAuthRequest) {
      unauthorizedHandler?.()
    }
    return Promise.reject(error)
  },
)

/** پیام خطای بکاند ({error}) را استخراج میکند. */
export function apiMessage(error: unknown, fallback = 'خطایی رخ داد. لطفاً دوباره تلاش کنید.'): string {
  if (axios.isAxiosError<ApiError>(error)) {
    return error.response?.data?.error || fallback
  }
  return fallback
}
