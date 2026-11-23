import { http } from './client'
import type { CreateLinkRequest, LinkResponse, ListLinksResponse } from '@/types/api'

export const linksApi = {
  create: (payload: CreateLinkRequest) => http.post<LinkResponse>('/links', payload),
  list: (offset: number, limit: number) =>
    http.get<ListLinksResponse>('/links', { params: { offset, limit } }),
  disable: (shortCode: string) =>
    http.patch<LinkResponse>(`/links/${encodeURIComponent(shortCode)}`),
}
