<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()

function onLogout(): void {
  auth.logout()
  void router.push({ name: 'login' })
}
</script>

<template>
  <header class="sticky top-0 z-20 border-b border-slate-200 bg-white/95 backdrop-blur">
    <div class="mx-auto flex h-16 w-full max-w-6xl items-center justify-between px-4 sm:px-6">
      <RouterLink :to="{ name: 'dashboard' }" class="flex items-center gap-2 font-bold text-slate-900">
        <span class="flex h-9 w-9 items-center justify-center rounded-lg bg-brand-600 text-lg text-white">
          ل
        </span>
        <span class="hidden sm:inline">کوتاهکننده لینک</span>
      </RouterLink>

      <nav class="flex items-center gap-1 sm:gap-2">
        <RouterLink
          :to="{ name: 'dashboard' }"
          class="rounded-lg px-3 py-2 text-sm font-medium text-slate-600 transition hover:bg-slate-100 hover:text-slate-900"
          active-class="bg-brand-50 text-brand-700 hover:bg-brand-50"
        >
          آمار
        </RouterLink>
        <RouterLink
          :to="{ name: 'links' }"
          class="rounded-lg px-3 py-2 text-sm font-medium text-slate-600 transition hover:bg-slate-100 hover:text-slate-900"
          active-class="bg-brand-50 text-brand-700 hover:bg-brand-50"
        >
          لینکها
        </RouterLink>
      </nav>

      <div class="flex items-center gap-3">
        <span
          v-if="auth.user?.email"
          class="hidden max-w-40 truncate text-xs text-slate-500 md:inline"
          :title="auth.user.email"
        >
          {{ auth.user.email }}
        </span>
        <button type="button" class="btn-secondary !px-3 !py-2 text-xs" @click="onLogout">
          خروج
        </button>
      </div>
    </div>
  </header>
</template>
