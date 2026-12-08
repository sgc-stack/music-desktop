import { ref } from 'vue'

// 定义 Toast 类型
export type ToastType = 'success' | 'warning'

export interface ToastItem {
  id: number
  message: string
  type: ToastType
  duration: number
}

// 全局响应式数组，供 Toast.vue 渲染
export const toasts = ref<ToastItem[]>([])
let idCounter = 0

/**
 * 核心方法：展示 Toast
 * @param message 提示内容
 * @param type 提示类型
 * @param duration 显示时间（毫秒），默认 3000ms
 */
export function showToast(message: string, type: ToastType = 'success', duration = 3000) {
  const id = ++idCounter

  toasts.value.push({
    id,
    message,
    type,
    duration,
  })

  // 定时自动移除
  setTimeout(() => {
    const index = toasts.value.findIndex((t) => t.id === id)
    if (index > -1) {
      toasts.value.splice(index, 1)
    }
  }, duration)
}

// 快捷方法：成功
export function showSuccess(message: string, duration = 3000) {
  showToast(message, 'success', duration)
}

// 快捷方法：警告
export function showWarning(message: string, duration = 3000) {
  showToast(message, 'warning', duration)
}
