<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import BaseInput from '@/components/BaseInput.vue'
import { useAuthStore } from '@/stores/auth'
import { apiMessage } from '@/api/client'
import { isEmail, isStrongPassword } from '@/utils/validators'

const auth = useAuthStore()
const router = useRouter()
const route = useRoute()

const email = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function submit(): Promise<void> {
  error.value = ''
  if (!isEmail(email.value)) {
    error.value = 'ایمیل معتبر وارد کنید.'
    return
  }
  if (!isStrongPassword(password.value)) {
    error.value = 'پسورد باید حداقل ۸ کاراکتر باشد.'
    return
  }

  loading.value = true
  try {
    await auth.login({ email: email.value.trim(), password: password.value })
    const redirect = route.query.redirect
    await router.push(typeof redirect === 'string' ? redirect : { name: 'dashboard' })
  } catch (e) {
    error.value = apiMessage(e, 'ورود ناموفق بود. ایمیل یا پسورد را بررسی کنید.')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="flex min-h-[70vh] items-center justify-center">
    <div class="w-full max-w-md">
      <div class="mb-8 text-center">
        <span class="mx-auto mb-3 flex h-12 w-12 items-center justify-center rounded-xl bg-brand-600 text-xl font-bold text-white">
          ل
        </span>
        <h1 class="text-2xl font-bold text-slate-900">خوش آمدید</h1>
        <p class="mt-1 text-sm text-slate-500">برای مدیریت لینکهایتان وارد شوید.</p>
      </div>

      <form class="card p-6 sm:p-8" @submit.prevent="submit">
        <div class="space-y-4">
          <BaseInput
            v-model="email"
            label="ایمیل"
            type="email"
            inputmode="email"
            dir="ltr"
            placeholder="you@example.com"
            autocomplete="email"
          />
          <BaseInput
            v-model="password"
            label="پسورد"
            type="password"
            placeholder="••••••••"
            autocomplete="current-password"
          />
        </div>

        <p v-if="error" class="alert-error mt-4" role="alert">{{ error }}</p>

        <button type="submit" class="btn-primary mt-6 w-full" :disabled="loading">
          {{ loading ? 'در حال ورود…' : 'ورود' }}
        </button>

        <p class="mt-5 text-center text-sm text-slate-500">
          حساب ندارید؟
          <RouterLink :to="{ name: 'register' }" class="font-medium text-brand-600 hover:underline">
            ثبتنام کنید
          </RouterLink>
        </p>
      </form>
    </div>
  </div>
</template>
