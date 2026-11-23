<script setup lang="ts">
import { computed } from 'vue'
import { RouterView } from 'vue-router'
import AppHeader from '@/components/AppHeader.vue'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const showHeader = computed(() => auth.isAuthenticated)
</script>

<template>
  <div class="flex min-h-screen flex-col bg-slate-50 text-slate-900">
    <AppHeader v-if="showHeader" />
    <main class="mx-auto w-full max-w-6xl flex-1 px-4 py-8 sm:px-6">
      <RouterView />
    </main>
    <footer class="border-t border-slate-200 py-4 text-center text-xs text-slate-400">
      کوتاهکننده لینک · Vue 3 + TypeScript
    </footer>
  </div>
</template>
