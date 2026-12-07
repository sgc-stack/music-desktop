<script setup lang="ts">
import { onMounted, ref, onUnmounted, computed } from 'vue'
import { Events } from '@wailsio/runtime'

import { LyricLine, WordItem } from '../../../bindings/changeme/utils'

const lyricLines = ref<LyricLine[]>([])
const currentWord = ref<WordItem | null>(null)
const currentIndex = ref(-1)
const playTime = ref(0)

const t = ref<string>('')

// 每帧计算当前行 / 当前字
let raf = 0
function tick() {
  const t = playTime.value
  const lines = lyricLines.value

  // 二分查找当前行（lines 已按 lineStart 排序）
  let lo = 0,
    hi = lines.length - 1,
    idx = -1
  while (lo <= hi) {
    const mid = (lo + hi) >> 1
    if (lines[mid].lineStart <= t) {
      idx = mid
      lo = mid + 1
    } else hi = mid - 1
  }
  currentIndex.value = idx

  // 行内再找当前字
  currentWord.value = null
  const line = lines[idx]
  if (line && t < line.lineEnd) {
    for (const w of line.words ?? []) {
      if (w.start <= t && t < w.end) {
        currentWord.value = w
        break
      }
    }
  }
  raf = requestAnimationFrame(tick)
}
const currentLine = computed(() =>
  currentIndex.value >= 0 ? lyricLines.value[currentIndex.value] : null
)
const nextLine = computed(() =>
  currentIndex.value >= 0 ? lyricLines.value[currentIndex.value + 1] : null
)
const nextLineText = computed(() => nextLine.value?.words?.map((w) => w.text).join('') ?? '')

let cancelLyric: (() => void) | null = null
let cancelTime: (() => void) | null = null
onMounted(() => {
  lyricLines.value = []
  currentIndex.value = -1
  currentWord.value = null
  Events.Emit('lw-lyric-window-ready')

  cancelLyric = Events.On('lw-player-lyrics-sync', (e) => {
    const lines = e.data as LyricLine[]
    const t = lines.sort((a, b) => a.lineStart - b.lineStart)
    if (Array.isArray(t)) {
      lyricLines.value = t // 直接覆盖
    } else {
      lyricLines.value = []
    }
    currentIndex.value = -1
    currentWord.value = null
  })

  cancelTime = Events.On('player:time-pos', (e) => {
    playTime.value = e.data
  })
  raf = requestAnimationFrame(tick)
})
onUnmounted(() => {
  if (cancelLyric) cancelLyric()
  if (cancelTime) cancelTime()
  cancelAnimationFrame(raf)
})
</script>

<template>
  <div
    class="w-full h-screen flex items-start gap-4 bg-transparent select-none p-4"
    style="--wails-draggable: drag"
  >
    <!-- 左上：当前行 -->
    <div class="flex-1 h-full flex items-start">
      <span v-if="currentLine" class="text-[26px] text-gray-300 tracking-wider drop-shadow-lg">
        <span
          v-for="(w, i) in currentLine.words"
          :key="i"
          :class="w.end <= playTime ? 'text-white' : 'text-gray-500'"
          >{{ w.text }}</span
        >
      </span>
    </div>

    <!-- 右下：下一行 -->
    <div class="flex-1 h-full flex items-end">
      <span v-if="nextLine" class="text-[26px] tracking-wider drop-shadow-lg text-gray-400">
        {{ nextLineText }}
      </span>
    </div>
  </div>
</template>

<style scoped></style>
