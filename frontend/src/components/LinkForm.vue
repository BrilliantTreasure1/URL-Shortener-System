<script setup lang="ts">
import { ref } from 'vue'
import BaseInput from './BaseInput.vue'
import { isHttpUrl } from '@/utils/validators'

const emit = defineEmits<{ create: [url: string] }>()

const originalUrl = ref('')
const error = ref('')

function submit(): void {
  error.value = ''
  const value = originalUrl.value.trim()
  if (!isHttpUrl(value)) {
    error.value = 'آدرس باید با http:// یا https:// شروع شود.'
    return
  }
  emit('create', value)
}

function clear(): void {
  originalUrl.value = ''
  error.value = ''
}

defineExpose({ clear })
</script>

<template>
  <form class="card p-5" @submit.prevent="submit">
    <h2 class="mb-1 text-base font-bold text-slate-900">لینک جدید</h2>
    <p class="mb-4 text-xs text-slate-500">آدرس اصلی را وارد کنید تا لینک کوتاه ساخته شود.</p>

    <div class="flex flex-col gap-3 sm:flex-row sm:items-start">
      <div class="flex-1">
        <BaseInput
          v-model="originalUrl"
          label="آدرس اصلی"
          type="url"
          inputmode="url"
          dir="ltr"
          placeholder="https://example.com/some/long/path"
          autocomplete="url"
        />
        <p v-if="error" class="mt-1.5 text-xs text-rose-600">{{ error }}</p>
      </div>
      <button type="submit" class="btn-primary mt-0 sm:mt-[26px]">کوتاه کردن</button>
    </div>
  </form>
</template>
