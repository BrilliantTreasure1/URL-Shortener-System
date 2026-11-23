import { ref } from 'vue'
import { defineStore } from 'pinia'
import { reportsApi } from '@/api/reports'
import { apiMessage } from '@/api/client'
import type { OverviewResponse } from '@/types/api'

export const useReportsStore = defineStore('reports', () => {
  const overview = ref<OverviewResponse | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  async function fetchOverview(): Promise<void> {
    loading.value = true
    error.value = null
    try {
      const { data } = await reportsApi.overview()
      overview.value = data
    } catch (e) {
      error.value = apiMessage(e, 'دریافت آمار ناموفق بود.')
    } finally {
      loading.value = false
    }
  }

  return { overview, loading, error, fetchOverview }
})
