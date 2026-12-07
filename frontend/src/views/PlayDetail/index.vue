<script setup lang="ts">
import { useRoute } from 'vue-router'
import { onMounted, ref } from 'vue'
import {
  sourceColorMap,
  sourceNameMap,
  sourceShortNameMap,
  sourceTextColorMap,
} from '@/constants/source'
import MusicTable from '@/views/PlayDetail/components/MusicTable.vue'
import { loadMusicListApi } from '@/apis/playlist'
import { Song } from '@/apis/playlist/types'
import { usePlayerStore } from '@/stores/player'

const playerStore = usePlayerStore()
const route = useRoute()
// 1. 从 URL 拿 id 和 source
const id = route.query.id as string
const source = route.query.source as string

// 2. 从 state 拿封面和名字
// 注意：state 在刷新页面后会丢失，所以要做个兜底（比如拿不到就用默认图）
const historyState = window.history.state
const cover = historyState?.cover || ''
const play_count = historyState?.play_count || ''
const creator = historyState?.creator || ''
const track_count: number = historyState?.track_count || 0
const name = historyState?.name || '正在加载...'

const tableData = ref<Song[]>([])

const loadMusicList = async () => {
  tableData.value = await loadMusicListApi(id, source)
}

onMounted(() => {
  loadMusicList()
})

const formatNumber = (num: number | string | undefined | null): string => {
  // 兜底处理：如果没传值，返回 '0'
  if (num === undefined || num === null || num === '') return '0'

  const count = Number(num)

  // 如果不是有效数字，直接原样返回
  if (isNaN(count)) return String(num)

  // 1. 小于 10000
  if (count < 10000) {
    return count.toString()
  }

  // 2. 大于等于 100000 (10万及以上)
  if (count >= 100000) {
    // 直接向下取整，比如 104567 -> 10
    return `${Math.floor(count / 10000)}w`
  }

  // 3. 10000 到 99999 之间 (1万 到 9.9万)
  // 保留 1 位小数
  let formatted = (count / 10000).toFixed(1)

  // 去掉末尾的 .0 (比如 1.0w 变成 1w)
  if (formatted.endsWith('.0')) {
    formatted = formatted.replace('.0', '')
  }

  return `${formatted}w`
}

const playAll = () => {
  console.log('点击了播放全部')
  if (tableData.value.length === 0) return
  // 👇 明确告诉 Store，从第 0 首开始播
  playerStore.playList(tableData.value, 0)
}
</script>

<template>
  <div class="flex items-end gap-6 mb-8">
    <div
      class="w-48 h-48 rounded-xl bg-linear-to-br from-indigo-600/50 to-purple-800/50 flex items-center justify-center shadow-2xl shadow-indigo-900/30 shrink-0 relative overflow-hidden group"
    >
      <img :src="cover" alt="name" />
    </div>
    <div class="flex-1 pb-2">
      <div class="text-[11px] uppercase tracking-widest text-indigo-400 font-semibold mb-2">
        PLAYLIST
      </div>
      <h1 class="text-3xl font-bold text-white mb-3">{{ name }}</h1>
      <div class="flex items-center gap-4 text-xs text-gray-400 mb-6">
        <span class="flex items-center gap-1.5">
          <span
            class="w-5 h-5 rounded-full flex items-center justify-center text-[10px] font-bold"
            :class="[sourceColorMap[source], sourceTextColorMap[source]]"
            >{{ sourceShortNameMap[source] }}</span
          >
          {{ sourceNameMap[source] }}
        </span>
        <span>·</span>
        <span>创建者: {{ creator }}</span>
        <span>·</span>
        <span>播放量: {{ formatNumber(play_count) }}</span>
        <template v-if="track_count > 0">
          <span>·</span>
          <span>共 {{ track_count }} 首歌曲</span>
        </template>
      </div>
      <div class="flex items-center gap-3">
        <button
          class="px-6 py-2.5 rounded-full bg-indigo-500 hover:bg-indigo-400 text-white text-sm font-semibold flex items-center gap-2 transition shadow-lg shadow-indigo-500/25"
          @click="playAll"
        >
          <i-mdi-playlist-play />
          播放全部
        </button>
        <button
          class="px-5 py-2.5 rounded-full bg-white/5 hover:bg-white/10 text-gray-300 text-sm flex items-center gap-2 transition border border-white/10"
        >
          <i-mdi-heart />
          收藏
        </button>
        <button
          class="px-5 py-2.5 rounded-full bg-white/5 hover:bg-white/10 text-gray-300 text-sm flex items-center gap-2 transition border border-white/10"
        >
          <i-mdi-download />
          下载
        </button>
      </div>
    </div>
  </div>
  <MusicTable :songs="tableData" />
</template>

<style scoped></style>
