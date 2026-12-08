<script setup lang="ts">
import { ref, onUnmounted } from 'vue'
import { usePlayerStore } from '@/stores/player'
import { formatNumber, formatTime } from '@/util/format'
import { Song } from '@/apis/playlist/types'
const playerStore = usePlayerStore()
const showPanel = ref(false)
const panelPosition = ref({ bottom: '0px', left: '0px' })

// 假数据（实际开发中，请用 Pinia 传入真实的播放列表）
const mockPlaylist = ref([
  { id: 1, name: '夜曲', artist: '周杰伦', duration: '03:46' },
  { id: 2, name: '晴天', artist: '周杰伦', duration: '04:29' },
  { id: 3, name: '稻香', artist: '周杰伦', duration: '03:43' },
  { id: 4, name: '七里香', artist: '周杰伦', duration: '04:59' },
  { id: 5, name: '告白气球', artist: '周杰伦', duration: '03:35' },
])

const panelRef = ref<HTMLElement | null>(null)
// 点击外部关闭
const handleClickOutside = (e: MouseEvent) => {
  const target = e.target as Node
  if (panelRef.value && !panelRef.value.contains(target)) {
    showPanel.value = false
    document.removeEventListener('click', handleClickOutside)
  }
}
// 切换显示
const togglePanel = (e: MouseEvent) => {
  showPanel.value = !showPanel.value
  if (showPanel.value) {
    const btn = e.currentTarget as HTMLElement
    const rect = btn.getBoundingClientRect()

    // 弹窗的固定宽度，假设你在 css 里写的是 w-80 (320px)
    const panelWidth = 320
    const padding = 16 // 距离屏幕边缘的最小留白

    // 默认计算：让弹窗中心对准按钮中心
    let calculatedLeft = rect.left + rect.width / 2 - panelWidth / 2

    // 边界限制1：不能超出屏幕左侧
    if (calculatedLeft < padding) {
      calculatedLeft = padding
    }

    // 边界限制2：不能超出屏幕右侧
    if (calculatedLeft + panelWidth > window.innerWidth - padding) {
      calculatedLeft = window.innerWidth - panelWidth - padding
    }

    panelPosition.value = {
      bottom: `${window.innerHeight - rect.top + 10}px`,
      left: `${calculatedLeft}px`,
    }

    setTimeout(() => {
      document.addEventListener('click', handleClickOutside)
    }, 0)
  } else {
    document.removeEventListener('click', handleClickOutside)
  }
}
const playSong = (s: Song) => {
  playerStore.playSong(s)
}
const clearPlayList = () => {
  if (playerStore.playlist.length == 0) return
  playerStore.clearPlayList()
}
onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<template>
  <div class="group box-sizing relative flex items-center justify-center">
    <button
      @click="togglePanel"
      class="flex h-9 items-center justify-center rounded-full text-gray-400 transition-colors hover:text-white"
      title="播放列表"
    >
      <i-lucide-list-music class="text-[18px]" />
    </button>

    <Teleport to="body">
      <div
        v-if="showPanel"
        ref="panelRef"
        class="fixed z-9999 flex max-h-100 w-80 flex-col rounded-xl border border-[#333] bg-[#1e1e24] shadow-2xl"
        :style="panelPosition"
      >
        <!-- 头部 -->
        <div
          class="flex shrink-0 items-center justify-between border-b border-[#333] px-4 py-3"
        >
          <h3 class="text-sm font-semibold text-white">
            当前播放 ({{ playerStore.playlist.length }}首)
          </h3>
          <button
            class="text-xs text-indigo-400 transition-colors hover:text-indigo-300"
            @click="clearPlayList"
          >
            清空列表
          </button>
        </div>

        <!-- 列表内容 (可滚动) -->
        <div class="custom-scrollbar flex-1 overflow-y-auto p-2">
          <div
            v-if="playerStore.playlist.length === 0"
            class="flex flex-col items-center justify-center py-10 text-gray-500"
          >
            <i-lucide-music-4 class="mb-2 text-3xl opacity-50" />
            <span class="text-xs">播放列表为空</span>
          </div>

          <div
            v-else
            v-for="(song, index) in playerStore.playlist"
            :key="song.id"
            :class="{
              'active-row': playerStore.currentSong?.id === song.id,
            }"
            @dblclick="playSong(song)"
            class="group flex cursor-pointer items-center gap-3 rounded-lg p-2 transition-colors hover:bg-[#2a2a35]"
          >
            <!-- 序号 / 播放动画 -->
            <span
              class="w-4 text-center text-xs text-gray-500 group-hover:hidden"
              >{{ index + 1 }}</span
            >
            <i-lucide-play
              class="hidden w-4 text-[12px] text-indigo-400 group-hover:block"
            />

            <!-- 歌曲信息 -->
            <div class="min-w-0 flex-1">
              <div class="truncate text-sm text-white">{{ song.name }}</div>
              <div class="truncate text-[11px] text-gray-400">
                {{ song.artist }}
              </div>
            </div>

            <!-- 时长 -->
            <span class="text-[11px] text-gray-500">{{
              formatTime(song.duration)
            }}</span>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.active-row {
  background: rgba(66, 153, 255, 0.18);
  border-left: 3px solid #4299ff;
}

/* hover 再叠加一层，交互更好 */
tr:hover {
  background: rgba(255, 255, 255, 0.06);
}
/* 避免 hover 覆盖激活高亮 */
.active-row:hover {
  background: rgba(66, 153, 255, 0.24);
}

/* 自定义细窄滚动条，更美观 */
.custom-scrollbar::-webkit-scrollbar {
  width: 6px;
}
.custom-scrollbar::-webkit-scrollbar-track {
  background: transparent;
}
.custom-scrollbar::-webkit-scrollbar-thumb {
  background: #444;
  border-radius: 4px;
}
.custom-scrollbar::-webkit-scrollbar-thumb:hover {
  background: #666;
}
</style>
