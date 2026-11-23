/** کپی دقیق DTOهای سرویس Go (url-service). */

export interface LinkResponse {
  id: number
  original_url: string
  short_code: string
  created_at: string
  is_active: boolean
}

export interface UserResponse {
  id: number
  username: string
  email: string
  phonenumber: string
  token?: string
}

export interface LoginRequest {
  email: string
  password: string
}

export interface LoginResponse {
  token: string
}

export interface RegisterRequest {
  username: string
  email: string
  phonenumber: string
  password: string
}

export interface CreateLinkRequest {
  original_url: string
}

export interface ListLinksResponse {
  links: LinkResponse[]
  total: number
}

export interface OverviewResponse {
  total_links: number
  active_links: number
  total_clicks: number
}

export interface ApiError {
  error?: string
}
