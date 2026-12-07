import { createApp } from 'vue'
import App from './App.vue'
import '@/static/index.css'
import router from './router'
import { createPinia } from 'pinia'

// const app = createApp(App)
// const pinia = createPinia()
// app.use(pinia)
// app.use(router)
// const configStore = useConfigStore()
// configStore.loadServerAddr()
// initRequest(configStore)
// app.mount('#app')

// 使用一个启动函数，避免顶层 await 引发的兼容性/编译白屏问题
async function bootstrap() {
  const app = createApp(App)
  const pinia = createPinia()

  app.use(pinia)
  app.use(router)

  app.mount('#app')
}

// 启动
bootstrap().then((r) => console.log('加载完成'))
