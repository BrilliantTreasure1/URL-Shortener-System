<script setup lang="ts">
defineProps<{
  label: string
  value: string
  hint: string
}>()
</script>

<template>
  <div class="card p-5">
    <p class="text-sm font-medium text-slate-500">{{ label }}</p>
    <p class="mt-2 text-3xl font-bold tracking-tight text-slate-900">{{ value }}</p>
    <p class="mt-1 text-xs text-slate-400">{{ hint }}</p>
  </div>
</template>
