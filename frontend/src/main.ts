import { createApp } from 'vue'
import { createPinia } from 'pinia'
import '@fontsource/vazir/400.css'
import '@fontsource/vazir/500.css'
import '@fontsource/vazir/700.css'
import './assets/main.css'
import App from './App.vue'
import router from './router'
import { setUnauthorizedHandler } from './api/client'
import { useAuthStore } from './stores/auth'

const app = createApp(App)
const pinia = createPinia()

app.use(pinia)

setUnauthorizedHandler(() => {
  useAuthStore().logout()
  if (router.currentRoute.value.name !== 'login') {
    void router.push({ name: 'login' })
  }
})

app.use(router)
app.mount('#app')
