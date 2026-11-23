<script setup lang="ts">
import { onMounted } from 'vue'
import StatCard from '@/components/StatCard.vue'
import { useReportsStore } from '@/stores/reports'
import { formatNumber } from '@/utils/links'

const reports = useReportsStore()

onMounted(() => {
  void reports.fetchOverview()
})
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-end justify-between gap-3">
      <div>
        <h1 class="text-2xl font-bold text-slate-900">نمای کلی</h1>
        <p class="mt-1 text-sm text-slate-500">آمار لینکها و کلیکهای حساب شما.</p>
      </div>
      <RouterLink :to="{ name: 'links' }" class="btn-primary">مدیریت لینکها</RouterLink>
    </div>

    <p v-if="reports.error" class="alert-error" role="alert">{{ reports.error }}</p>

    <div class="grid gap-4 sm:grid-cols-3">
      <StatCard
        label="کل لینکها"
        :value="formatNumber(reports.overview?.total_links ?? 0)"
        hint="تعداد لینکهای ساختهشده"
      />
      <StatCard
        label="لینکهای فعال"
        :value="formatNumber(reports.overview?.active_links ?? 0)"
        hint="لینکهایی که هنوز قابل استفادهاند"
      />
      <StatCard
        label="کل کلیکها"
        :value="formatNumber(reports.overview?.total_clicks ?? 0)"
        hint="تعداد دفعاتی که لینکها باز شدهاند"
      />
    </div>

    <div v-if="reports.loading && !reports.overview" class="card p-6 text-center text-sm text-slate-400">
      در حال بارگذاری آمار…
    </div>
  </div>
</template>
