<script setup lang="ts">
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
</script>

<template>
  <div class="flex min-h-[70vh] flex-col items-center justify-center text-center">
    <p class="text-6xl font-bold text-slate-200">۴۰۴</p>
    <h1 class="mt-4 text-xl font-bold text-slate-800">صفحهای پیدا نشد</h1>
    <p class="mt-2 text-sm text-slate-500">آدرس واردشده وجود ندارد یا جابهجا شده است.</p>
    <RouterLink
      :to="{ name: auth.isAuthenticated ? 'dashboard' : 'login' }"
      class="btn-primary mt-6"
    >
      بازگشت
    </RouterLink>
  </div>
</template>
