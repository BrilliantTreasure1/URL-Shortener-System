<script setup lang="ts">
defineProps<{
  offset: number
  total: number
  pageSize: number
}>()

const emit = defineEmits<{ change: [offset: number] }>()

function go(offset: number): void {
  emit('change', Math.max(0, offset))
}
</script>

<template>
  <div class="flex flex-wrap items-center justify-between gap-3 text-sm text-slate-500">
    <span>
      نمایش {{ total === 0 ? 0 : offset + 1 }}–
      {{ Math.min(offset + pageSize, total) }} از {{ total }}
    </span>
    <div class="flex items-center gap-2">
      <button
        type="button"
        class="btn-secondary !px-3 !py-1.5 !text-xs"
        :disabled="offset === 0"
        @click="go(offset - pageSize)"
      >
        قبلی
      </button>
      <button
        type="button"
        class="btn-secondary !px-3 !py-1.5 !text-xs"
        :disabled="offset + pageSize >= total"
        @click="go(offset + pageSize)"
      >
        بعدی
      </button>
    </div>
  </div>
</template>
