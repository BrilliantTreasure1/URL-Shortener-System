import { http } from './client'
import type { LoginRequest, LoginResponse, RegisterRequest, UserResponse } from '@/types/api'

export const authApi = {
  register: (payload: RegisterRequest) => http.post<UserResponse>('/users/register', payload),
  login: (payload: LoginRequest) => http.post<LoginResponse>('/users/login', payload),
}
