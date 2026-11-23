<script setup lang="ts">
import type { LinkResponse } from '@/types/api'
import { formatDate, shortLinkUrl } from '@/utils/links'

defineProps<{
  links: LinkResponse[]
  loading: boolean
}>()

const emit = defineEmits<{
  disable: [link: LinkResponse]
  copied: [url: string]
}>()

async function copyLink(link: LinkResponse): Promise<void> {
  const url = shortLinkUrl(link.short_code)
  try {
    await navigator.clipboard.writeText(url)
    emit('copied', url)
  } catch {
    emit('copied', '')
  }
}
</script>

<template>
  <div class="card overflow-hidden">
    <div class="overflow-x-auto">
      <table class="w-full min-w-[720px] text-right text-sm">
        <thead class="border-b border-slate-200 bg-slate-50 text-xs font-medium text-slate-500">
          <tr>
            <th scope="col" class="px-4 py-3">آدرس اصلی</th>
            <th scope="col" class="px-4 py-3">لینک کوتاه</th>
            <th scope="col" class="px-4 py-3">تاریخ ساخت</th>
            <th scope="col" class="px-4 py-3">وضعیت</th>
            <th scope="col" class="px-4 py-3 text-left">عملیات</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-if="loading && links.length === 0">
            <td colspan="5" class="px-4 py-10 text-center text-slate-400">در حال بارگذاری…</td>
          </tr>
          <tr v-else-if="links.length === 0">
            <td colspan="5" class="px-4 py-10 text-center text-slate-400">
              هنوز لینکی ساخته نشده است.
            </td>
          </tr>
          <tr v-for="link in links" :key="link.id" class="transition hover:bg-slate-50/70">
            <td class="max-w-xs px-4 py-3">
              <a
                :href="link.original_url"
                target="_blank"
                rel="noopener noreferrer"
                :title="link.original_url"
                class="block truncate text-slate-700 hover:text-brand-600 hover:underline"
                dir="ltr"
              >
                {{ link.original_url }}
              </a>
            </td>
            <td class="px-4 py-3">
              <span class="rounded bg-slate-100 px-2 py-1 font-mono text-xs text-slate-700" dir="ltr">
                /{{ link.short_code }}
              </span>
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-xs text-slate-500">
              {{ formatDate(link.created_at) }}
            </td>
            <td class="px-4 py-3">
              <span
                class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-xs font-medium"
                :class="link.is_active ? 'bg-emerald-50 text-emerald-700' : 'bg-slate-100 text-slate-500'"
              >
                <span
                  class="h-1.5 w-1.5 rounded-full"
                  :class="link.is_active ? 'bg-emerald-500' : 'bg-slate-400'"
                />
                {{ link.is_active ? 'فعال' : 'غیرفعال' }}
              </span>
            </td>
            <td class="px-4 py-3">
              <div class="flex items-center justify-end gap-2">
                <button
                  type="button"
                  class="btn-secondary !px-2.5 !py-1.5 !text-xs"
                  :disabled="!link.is_active"
                  @click="copyLink(link)"
                >
                  کپی
                </button>
                <button
                  type="button"
                  class="btn-danger !px-2.5 !py-1.5 !text-xs"
                  :disabled="!link.is_active"
                  @click="emit('disable', link)"
                >
                  غیرفعال
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
