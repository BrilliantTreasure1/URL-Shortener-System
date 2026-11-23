<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import BaseInput from '@/components/BaseInput.vue'
import { useAuthStore } from '@/stores/auth'
import { apiMessage } from '@/api/client'
import { isEmail, isPhoneNumber, isStrongPassword } from '@/utils/validators'

const auth = useAuthStore()
const router = useRouter()

const username = ref('')
const email = ref('')
const phonenumber = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function submit(): Promise<void> {
  error.value = ''
  if (username.value.trim().length < 3) {
    error.value = 'نام کاربری باید حداقل ۳ کاراکتر باشد.'
    return
  }
  if (!isEmail(email.value)) {
    error.value = 'ایمیل معتبر وارد کنید.'
    return
  }
  if (!isPhoneNumber(phonenumber.value)) {
    error.value = 'شماره تلفن معتبر وارد کنید.'
    return
  }
  if (!isStrongPassword(password.value)) {
    error.value = 'پسورد باید حداقل ۸ کاراکتر باشد.'
    return
  }

  loading.value = true
  try {
    await auth.register({
      username: username.value.trim(),
      email: email.value.trim(),
      phonenumber: phonenumber.value.trim(),
      password: password.value,
    })
    await router.push({ name: 'dashboard' })
  } catch (e) {
    error.value = apiMessage(e, 'ثبتنام ناموفق بود.')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="flex min-h-[70vh] items-center justify-center py-8">
    <div class="w-full max-w-md">
      <div class="mb-8 text-center">
        <h1 class="text-2xl font-bold text-slate-900">ایجاد حساب</h1>
        <p class="mt-1 text-sm text-slate-500">یک حساب بسازید و لینکهایتان را کوتاه کنید.</p>
      </div>

      <form class="card p-6 sm:p-8" @submit.prevent="submit">
        <div class="space-y-4">
          <BaseInput v-model="username" label="نام کاربری" placeholder="demo" autocomplete="username" />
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
            v-model="phonenumber"
            label="شماره تلفن"
            type="tel"
            inputmode="tel"
            dir="ltr"
            placeholder="09123456789"
            autocomplete="tel"
          />
          <BaseInput
            v-model="password"
            label="پسورد"
            type="password"
            placeholder="••••••••"
            autocomplete="new-password"
          />
        </div>

        <p v-if="error" class="alert-error mt-4" role="alert">{{ error }}</p>

        <button type="submit" class="btn-primary mt-6 w-full" :disabled="loading">
          {{ loading ? 'در حال ثبتنام…' : 'ثبتنام' }}
        </button>

        <p class="mt-5 text-center text-sm text-slate-500">
          حساب دارید؟
          <RouterLink :to="{ name: 'login' }" class="font-medium text-brand-600 hover:underline">
            وارد شوید
          </RouterLink>
        </p>
      </form>
    </div>
  </div>
</template>
