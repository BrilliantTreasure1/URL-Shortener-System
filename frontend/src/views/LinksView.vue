<script setup lang="ts">
import { onMounted, ref } from 'vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import LinkForm from '@/components/LinkForm.vue'
import LinkTable from '@/components/LinkTable.vue'
import Pagination from '@/components/Pagination.vue'
import { useLinksStore, LINKS_PAGE_SIZE } from '@/stores/links'
import { shortLinkUrl } from '@/utils/links'
import type { LinkResponse } from '@/types/api'

const links = useLinksStore()
const linkForm = ref<InstanceType<typeof LinkForm> | null>(null)
const notice = ref('')
const pendingDisable = ref<LinkResponse | null>(null)
const disabling = ref(false)

onMounted(() => {
  void links.fetchLinks(0)
})

async function onCreate(url: string): Promise<void> {
  notice.value = ''
  const created = await links.createLink(url)
  if (created) {
    linkForm.value?.clear()
    notice.value = `لینک کوتاه ساخته شد: ${shortLinkUrl(created.short_code)}`
  } else {
    notice.value = ''
  }
}

async function confirmDisable(): Promise<void> {
  if (!pendingDisable.value) return
  disabling.value = true
  const ok = await links.disableLink(pendingDisable.value.short_code)
  disabling.value = false
  if (ok) {
    notice.value = 'لینک غیرفعال شد.'
    pendingDisable.value = null
  }
}
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-2xl font-bold text-slate-900">لینکها</h1>
      <p class="mt-1 text-sm text-slate-500">ساخت، مشاهده و غیرفعالسازی لینکهای کوتاه.</p>
    </div>

    <LinkForm ref="linkForm" @create="onCreate" />

    <p v-if="notice" class="alert-success break-all" role="status">{{ notice }}</p>
    <p v-if="links.error" class="alert-error" role="alert">{{ links.error }}</p>

    <LinkTable
      :links="links.items"
      :loading="links.loading"
      @disable="pendingDisable = $event"
      @copied="notice = $event ? `کپی شد: ${$event}` : 'کپی ناموفق بود. دسترسی به clipboard را بررسی کنید.'"
    />

    <Pagination
      :offset="links.offset"
      :total="links.total"
      :page-size="LINKS_PAGE_SIZE"
      @change="links.fetchLinks($event)"
    />

    <ConfirmDialog
      :open="pendingDisable !== null"
      title="غیرفعالسازی لینک"
      :message="`آیا از غیرفعال کردن /${pendingDisable?.short_code ?? ''} اطمینان دارید؟ بعد از این کار سایر بازدیدکنندگان به لینک اصلی هدایت نخواهند شد.`"
      confirm-text="غیرفعال کن"
      :loading="disabling"
      @cancel="pendingDisable = null"
      @confirm="confirmDisable"
    />
  </div>
</template>
