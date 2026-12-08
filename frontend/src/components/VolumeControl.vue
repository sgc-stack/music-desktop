<template>
  <!-- 使用 relative 作为定位基准 -->
  <div class="group relative flex items-center justify-center" ref="triggerRef">
    <!-- 触发按钮 -->
    <button
      class="flex h-9 w-9 items-center justify-center rounded-full text-gray-400 transition-colors hover:text-white"
      title="调节音量"
    >
      <component :is="iconComponent" class="text-[18px]" />
    </button>

    <!-- 垂直滑块面板：利用 group-hover 控制显示隐藏，加上过渡 -->
    <div
      class="invisible absolute bottom-full left-1/2 z-[999] mb-3 flex -translate-x-1/2 translate-y-2 flex-col items-center rounded-xl border border-[#333] bg-[#1e1e24] p-3 opacity-0 shadow-xl transition-all duration-200 ease-out group-hover:visible group-hover:translate-y-0 group-hover:opacity-100"
    >
      <!-- 小三角箭头 -->
      <div
        class="absolute -bottom-1.5 left-1/2 h-3 w-3 -translate-x-1/2 rotate-45 border-r border-b border-[#333] bg-[#1e1e24]"
      ></div>

      <!-- 音量百分比 -->
      <span class="mb-3 font-mono text-xs text-gray-300"
        >{{ Math.round(volume * 100) }}%</span
      >

      <!-- 垂直滑块区域 -->
      <div
        ref="sliderRef"
        class="group/slider relative h-32 w-2 cursor-pointer rounded-full bg-gray-700"
        @mousedown="handleMouseDown"
      >
        <!-- 进度填充 -->
        <div
          class="pointer-events-none absolute bottom-0 w-full rounded-full bg-indigo-500"
          :style="{ height: `${volume * 100}%` }"
        ></div>

        <!-- 拖拽圆点 -->
        <div
          class="pointer-events-none absolute left-1/2 h-4 w-4 -translate-x-1/2 rounded-full bg-white shadow transition-transform group-hover/slider:scale-110"
          :style="{ bottom: `calc(${volume * 100}% - 8px)` }"
        ></div>
      </div>

      <!-- 静音按钮 -->
      <button
        @click.stop="toggleMute"
        class="mt-3 text-gray-400 hover:text-white"
      >
        <component
          :is="volume === 0 ? 'i-lucide-volume-x' : 'i-lucide-volume-2'"
          class="text-[14px]"
        />
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onUnmounted } from 'vue'
import IconVolume1 from '~icons/lucide/volume-1'
import IconVolume2 from '~icons/lucide/volume-2'
import IconVolumeX from '~icons/lucide/volume-x'
import { PlayerService } from '../../bindings/changeme/services/index'
const volume = ref(0.7)
const sliderRef = ref<HTMLElement | null>(null)
let lastVolume = 0.7

const iconComponent = computed(() => {
  if (volume.value === 0) return IconVolumeX
  if (volume.value < 0.5) return IconVolume1
  return IconVolume2
})

const updateVolume = (e: MouseEvent) => {
  if (!sliderRef.value) return
  const rect = sliderRef.value.getBoundingClientRect()
  let clientY = e.clientY
  if (clientY < rect.top) clientY = rect.top
  if (clientY > rect.bottom) clientY = rect.bottom
  const distanceToBottom = rect.bottom - clientY
  volume.value = Math.max(0, Math.min(1, distanceToBottom / rect.height))
}

const handleMouseDown = (e: MouseEvent) => {
  updateVolume(e)
  window.addEventListener('mousemove', updateVolume)
  window.addEventListener('mouseup', handleMouseUp)
}

const emitVolumeToGo = async (val: number) => {
  const intVol = Math.round(val * 100)
  await PlayerService.SetVolume(intVol)
}

const handleMouseUp = () => {
  window.removeEventListener('mousemove', updateVolume)
  window.removeEventListener('mouseup', handleMouseUp)

  emitVolumeToGo(volume.value)
}

const toggleMute = () => {
  if (volume.value > 0) {
    lastVolume = volume.value
    volume.value = 0
  } else {
    volume.value = lastVolume
  }
}

onUnmounted(() => {
  window.removeEventListener('mousemove', updateVolume)
  window.removeEventListener('mouseup', handleMouseUp)
})
</script>

<style scoped>
/* 移除了无用的 fade-slide 过渡，全部使用 Tailwind 的 group-hover 和 transition 实现 */
</style>
