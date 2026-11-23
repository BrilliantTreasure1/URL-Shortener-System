import { http } from './client'
import type { OverviewResponse } from '@/types/api'

export const reportsApi = {
  overview: () => http.get<OverviewResponse>('/reports/overview'),
}
