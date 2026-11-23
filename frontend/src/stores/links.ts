import { ref } from 'vue'
import { defineStore } from 'pinia'
import { linksApi } from '@/api/links'
import { apiMessage } from '@/api/client'
import type { LinkResponse } from '@/types/api'

export const LINKS_PAGE_SIZE = 15

export const useLinksStore = defineStore('links', () => {
  const items = ref<LinkResponse[]>([])
  const total = ref(0)
  const offset = ref(0)
  const loading = ref(false)
  const error = ref<string | null>(null)

  async function fetchLinks(nextOffset = offset.value): Promise<void> {
    loading.value = true
    error.value = null
    try {
      const { data } = await linksApi.list(nextOffset, LINKS_PAGE_SIZE)
      items.value = data.links
      total.value = data.total
      offset.value = nextOffset
    } catch (e) {
      error.value = apiMessage(e, 'دریافت لینکها ناموفق بود.')
    } finally {
      loading.value = false
    }
  }

  async function createLink(originalUrl: string): Promise<LinkResponse | null> {
    error.value = null
    try {
      const { data } = await linksApi.create({ original_url: originalUrl.trim() })
      await fetchLinks(0)
      return data
    } catch (e) {
      error.value = apiMessage(e, 'ساخت لینک ناموفق بود.')
      return null
    }
  }

  async function disableLink(shortCode: string): Promise<boolean> {
    error.value = null
    try {
      await linksApi.disable(shortCode)
      await fetchLinks(offset.value)
      return true
    } catch (e) {
      error.value = apiMessage(e, 'غیرفعالسازی لینک ناموفق بود.')
      return false
    }
  }

  return { items, total, offset, loading, error, fetchLinks, createLink, disableLink }
})
