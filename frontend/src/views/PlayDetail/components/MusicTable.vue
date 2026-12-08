<template>
  <div class="overflow-hidden rounded-xl border border-white/5 bg-[#121217]">
    <!-- 表头 -->
    <div
      class="sticky top-0 z-10 grid grid-cols-[50px_1fr_150px_100px_80px_60px] gap-4 border-b border-white/5 bg-[#121217] px-6 py-3 text-[11px] font-semibold tracking-wider text-gray-500 uppercase"
    >
      <div>#</div>
      <div>标题</div>
      <div>专辑</div>
      <div>来源</div>
      <div>时长</div>
      <div class="text-right">操作</div>
    </div>

    <!-- 列表主体 -->
    <div
      v-for="(song, index) in props.songs"
      :key="song.id"
      class="song-row group grid cursor-pointer grid-cols-[50px_1fr_150px_100px_80px_60px] items-center gap-4 border-t border-white/5 px-6 py-3 transition-colors"
      :class="{
        'border-l-2! border-indigo-500! bg-indigo-500/10':
          currentSongId === song.id,
      }"
      @dblclick="playSong(song)"
    >
      <!-- 1. 序号 / 播放状态 -->
      <div class="flex items-center gap-1 text-sm font-semibold text-gray-500">
        <template v-if="currentSongId === song.id">
          <!-- 假设你用的是 Iconify 的图标，如果没有可以用普通的 i 标签代替 -->
          <i-mdi-volume-high class="animate-pulse text-sm text-indigo-400" />
        </template>
        <template v-else>
          <span class="group-hover:hidden">{{ index + 1 }}</span>
          <!-- 悬浮时把序号变成播放小图标 -->
          <i-mdi-play class="hidden text-white group-hover:block" />
        </template>
      </div>

      <!-- 2. 标题 + 歌手 -->
      <div class="flex min-w-0 items-center gap-3">
        <div
          class="h-10 w-10 shrink-0 rounded bg-linear-to-br from-indigo-500/20 to-purple-600/20"
        >
          <img
            :src="song.cover?.replace('http://', 'https://')"
            referrerpolicy="no-referrer"
            class="h-10 w-10 rounded object-cover"
            alt="cover"
          />
        </div>
        <div class="min-w-0">
          <div
            class="truncate text-sm font-medium"
            :class="
              currentSongId === song.id ? 'text-indigo-400' : 'text-gray-200'
            "
          >
            {{ song.name }}
          </div>
          <div class="truncate text-[11px] text-gray-500">
            {{ song.artist }}
          </div>
        </div>
      </div>

      <!-- 3. 专辑 -->
      <div class="truncate text-xs text-gray-400">{{ song.album }}</div>
      <!--      来源-->
      <div class="truncate text-xs text-gray-400">
        <span
          v-if="song.source === 'kugou'"
          class="tag-kg shrink-0 rounded px-1.5 py-0.5 text-[10px] font-medium"
        >
          酷狗
        </span>
        <span
          v-else-if="song.source === 'qq'"
          class="tag-qq shrink-0 rounded px-1.5 py-0.5 text-[10px] font-medium"
        >
          QQ
        </span>
        <span
          v-else-if="song.source === 'netease'"
          class="tag-wy shrink-0 rounded px-1.5 py-0.5 text-[10px] font-medium"
        >
          网易云音乐
        </span>
      </div>

      <!-- 4. 时长 -->
      <div class="text-xs text-gray-500">{{ formatTime(song.duration) }}</div>

      <!-- 6. 操作按钮 -->
      <div class="flex items-center justify-end gap-3 text-gray-500">
        <!-- @click.stop 阻止事件冒泡，防止触发双击播放 -->
        <button
          class="transition hover:text-rose-400"
          @click.stop="toggleLike(song)"
        >
          <i-mdi-heart class="text-base" />
          <!--          :class="{ 'text-rose-400': song.isLiked }"-->
        </button>
        <button
          class="transition hover:text-rose-400"
          @click.stop="downLoad(song)"
        >
          <i-lucide-download class="text-base" />
        </button>
        <button
          class="transition hover:text-white"
          @click.stop="showMore(song)"
        >
          <i-mdi-dots-vertical class="text-base" />
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tag-qq {
  background: rgba(34, 197, 94, 0.15);
  color: #4ade80;
  border: 1px solid rgba(34, 197, 94, 0.2);
}

.tag-kg {
  background: #1b2648;
  color: #5a97ff;
  border: 1px solid rgba(34, 197, 94, 0.2);
}

.tag-wy {
  background: #3f171b;
  color: #f95958;
  border: 1px solid rgba(34, 197, 94, 0.2);
}
</style>

<script setup lang="ts">
import { ref, onUnmounted, onMounted } from 'vue'
import { Song } from '@/apis/playlist/types'
import { usePlayerStore } from '@/stores/player'
import { Events } from '@wailsio/runtime'
import { showSuccess, showWarning } from '@/composables/useToast'
const playerStore = usePlayerStore()
const props = defineProps<{
  songs: Song[]
}>()
import { DownloadService } from '../../../../bindings/changeme/utils/index'
import { useConfigStore } from '@/stores/config'
const configStore = useConfigStore()
const downLoad = async (song: Song) => {
  await DownloadService.StarDownload(
    song.id,
    song.name,
    song.source,
    song.artist,
    configStore.downLocation,
    configStore.serverAddr
  )

  // download: error
}

onMounted(() => {
  Events.On('player:load-error', (ev) => {
    // 资源失效的事件
    console.log('收到错误：', ev.data)
  })

  Events.On('download:error', (ev) => {
    showWarning(ev.data)
  })
  Events.On('download:success', (ev) => {
    showSuccess(ev.data)
  })
})
onUnmounted(() => {
  Events.Off('player:load-error')
  Events.Off('download:error')
  Events.Off('download:success')
})

const currentSongId = ref<string>('1') // 默认第一首在播放

const playSong = (song: Song) => {
  if (currentSongId.value === song.id) return // 如果双击的是当前歌，不做处理

  currentSongId.value = song.id

  playerStore.playSong(song)
}

// ==========================================
// 4. 辅助工具方法
// ==========================================
// 时间格式化：秒 -> mm:ss
const formatTime = (seconds: number) => {
  const m = Math.floor(seconds / 60)
  const s = Math.floor(seconds % 60)
  return `${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`
}

// 切换收藏
const toggleLike = (song: Song) => {
  // song.isLiked = !song.isLiked
  // console.log(`💖 ${song.name} 收藏状态: ${song.isLiked}`)
}

// 更多操作
const showMore = (song: Song) => {
  console.log(`⚙️ 打开 ${song.name} 的更多操作菜单`)
}
</script>
