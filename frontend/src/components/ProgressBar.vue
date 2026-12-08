<script setup lang="ts">
import { computed, ref, watch, onMounted } from 'vue'
import IconPause from '~icons/mdi/pause'
import IconPlay from '~icons/mdi/play'
import { usePlayerStore } from '@/stores/player'
import { Events } from '@wailsio/runtime'
import { PlayerService } from '../../bindings/changeme/services/index'
const playerStore = usePlayerStore()
const emit = defineEmits<{
  (e: 'seek', value: number): void
}>()

// 1. 用局部变量记录拖动状态，防止拖动时被音频进度顶回去
const isDragging = ref(false)
const localTime = ref(0)

// 3. 拖动中
const handleInput = async (e: Event) => {
  isDragging.value = true
}
// 4. 松开鼠标，触发真正的跳转
const handleChange = async (e: Event) => {
  if (!canSeek.value) return
  isDragging.value = false
  const jd = Number((e.target as HTMLInputElement).value)
  await PlayerService.Seek(jd)
  emit('seek', jd)
}

// 格式化时间 (秒 -> mm:ss)
const formatTime = (time: number) => {
  if (!time || isNaN(time)) return '00:00'
  const m = Math.floor(time / 60)
  const s = Math.floor(time % 60)
  return `${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`
}

// 播放状态

const switchPlayStatus = async () => {
  if (playerStore.isPlaying) {
    await PlayerService.Pause()
  } else {
    await PlayerService.Resume()
  }
}

onMounted(() => {
  Events.On('player:time-pos', (e) => {
    if (isDragging.value) return
    const t = Number(e.data)

    // duration 已知时，钳制到 [0, duration]
    if (playerStore.duration > 0) {
      localTime.value = Math.min(t, playerStore.duration)
    } else {
      localTime.value = t
    }
  })
  Events.On('player:duration', (ev) => {
    console.log('音频总时长:', ev.data)
    playerStore.setDuration(ev.data)
  })

  Events.On('player:status', (ev) => {
    const playing = ev.data
    // 从暂停/停止 → 播放，且 duration 还没就绪，说明可能是新歌
    if (playing && playerStore.duration === 0) {
      localTime.value = 0
    }
    playerStore.setPlaying(playing)
  })
  //
  Events.On('player:finished', (ev) => {
    console.log('正常播放完成')
    localTime.value = 0
    playerStore.setDuration(0)
    playerStore.setPlaying(false)
  })
})

const progressPercent = computed(() => {
  const d = playerStore.duration
  if (!d || d <= 0) return 0 // duration 未就绪 → 进度归 0，不要 fallback 100
  return Math.min(100, (localTime.value / d) * 100)
})

const canSeek = computed(() => {
  // 条件 1：列表不能为空
  // 条件 2：必须有歌曲正在加载（时长大于 0）
  // 条件 3：如果你有 isPlaying 状态，也可以加上
  return playerStore.playlist.length > 0 && playerStore.duration > 0
})
</script>

<template>
  <div class="group flex w-full flex-col space-y-2">
    <div class="flex items-center justify-center space-x-4">
      <button @click="playerStore.prev()">
        <i-mdi-skip-previous class="text-xl" />
      </button>
      <button @click="switchPlayStatus">
        <component
          :is="playerStore.isPlaying ? IconPause : IconPlay"
          class="h-6 w-6"
        />
      </button>
      <button @click="playerStore.next()">
        <i-mdi-skip-next class="text-xl" />
      </button>
    </div>
    <div class="flex flex-row items-center gap-3">
      <!-- 当前时间 -->
      <span
        class="w-10 text-right font-mono text-[11px] text-gray-500 select-none"
      >
        {{ formatTime(localTime) }}
      </span>
      <!-- 进度条主体 -->
      <div class="relative flex h-4 flex-1 items-center">
        <input
          type="range"
          min="0"
          :max="playerStore.duration || 100"
          step="0.1"
          :disabled="!canSeek"
          v-model.number="localTime"
          @input="handleInput"
          @change="handleChange"
          class="custom-range absolute z-10 h-1 w-full cursor-pointer appearance-none bg-transparent"
          :style="{
            '--progress': `${progressPercent}%`,
          }"
        />
      </div>
      <!-- 总时长 -->
      <span class="w-10 font-mono text-[11px] text-gray-500 select-none">
        {{ formatTime(playerStore.duration) }}
      </span>
    </div>
  </div>
</template>

<style scoped>
/* 原生 range 样式重置 */
.custom-range {
  outline: none;
}

/* 1. 轨道（Track） */
.custom-range::-webkit-slider-runnable-track {
  width: 100%;
  height: 4px;
  border-radius: 2px;
  /* 使用 CSS 变量动态实现左侧紫色高亮，右侧灰色 */
  background: linear-gradient(
    to right,
    #6366f1 0%,
    /* 已播放颜色 - 紫色 (indigo-500) */ #6366f1 var(--progress),
    rgba(255, 255, 255, 0.1) var(--progress),
    /* 未播放颜色 - 半透明灰 */ rgba(255, 255, 255, 0.1) 100%
  );
  transition: background 0.1s;
}

/* 2. 滑块（Thumb） */
.custom-range::-webkit-slider-thumb {
  -webkit-appearance: none;
  appearance: none;
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background-color: #ffffff;
  box-shadow: 0 0 6px rgba(0, 0, 0, 0.5);
  /* 垂直居中 */
  margin-top: -4px;
  /* 默认隐藏，鼠标悬停时显示 */
  opacity: 0;
  transition:
    opacity 0.2s,
    transform 0.15s;
}

/* 3. 鼠标悬浮时的交互 */
.group:hover .custom-range::-webkit-slider-thumb {
  opacity: 1;
}
.custom-range::-webkit-slider-thumb:hover {
  transform: scale(1.3);
}

/* 4. 兼容 Firefox 的轨道和滑块 */
.custom-range::-moz-range-track {
  width: 100%;
  height: 4px;
  border-radius: 2px;
  background: rgba(255, 255, 255, 0.1);
}

.custom-range::-moz-range-progress {
  height: 4px;
  border-radius: 2px;
  background-color: #6366f1;
}
.custom-range::-moz-range-thumb {
  width: 12px;
  height: 12px;
  border: none;
  border-radius: 50%;
  background-color: #ffffff;
  opacity: 0;
  transition: opacity 0.2s;
}
.group:hover .custom-range::-moz-range-thumb {
  opacity: 1;
}
</style>
