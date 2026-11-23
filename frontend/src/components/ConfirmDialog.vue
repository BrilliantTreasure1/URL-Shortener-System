<script setup lang="ts">
withDefaults(
  defineProps<{
    open: boolean
    title: string
    message: string
    confirmText?: string
    loading?: boolean
  }>(),
  { confirmText: 'تأیید', loading: false },
)

const emit = defineEmits<{ confirm: []; cancel: [] }>()
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 px-4"
      role="dialog"
      aria-modal="true"
      @click.self="emit('cancel')"
    >
      <div class="card w-full max-w-md p-6 shadow-xl">
        <h3 class="text-base font-bold text-slate-900">{{ title }}</h3>
        <p class="mt-2 text-sm leading-6 text-slate-600">{{ message }}</p>
        <div class="mt-6 flex justify-end gap-2">
          <button
            type="button"
            class="btn-secondary"
            :disabled="loading"
            @click="emit('cancel')"
          >
            انصراف
          </button>
          <button type="button" class="btn-danger" :disabled="loading" @click="emit('confirm')">
            {{ loading ? 'در حال انجام…' : confirmText }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
