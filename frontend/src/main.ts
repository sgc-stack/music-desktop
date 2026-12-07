import { createApp } from 'vue'
import App from './App.vue'
import '@/static/index.css'
import router from './router'
import { createPinia } from 'pinia'
import { useConfigStore } from './stores/config'
const app = createApp(App)
const pinia = createPinia()
app.use(pinia)
app.use(router)
const configStore = useConfigStore()
await configStore.loadServerAddr()
app.mount('#app')
