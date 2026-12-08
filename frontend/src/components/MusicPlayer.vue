<script setup lang="ts">
import { StarFilled } from '@element-plus/icons-vue'
import { computed, nextTick, ref, watch, onMounted, onUnmounted } from 'vue'
import ProgressBar from '@/components/ProgressBar.vue'
import { usePlayerStore } from '@/stores/player'
import { Events } from '@wailsio/runtime'
import { loadLyricApi } from '@/apis/songs'
import { parseWordLrc } from '@/util/parseLrc'
import { LyricLine, ParseLrcService } from '../../bindings/changeme/utils/index'
const playerStore = usePlayerStore()
import { PlayerService } from '../../bindings/changeme/services/index'
import { useConfigStore } from '@/stores/config'
const configStore = useConfigStore()

// 监听 Pinia 里的当前歌曲变化，去拉取音频流
watch(
  () => playerStore.currentSong,
  async (newSong) => {
    if (!newSong) return
    if (playerStore.isPlaying) {
      try {
        await PlayerService.Play(
          `${configStore.serverAddr}/api/v1/music/stream?id=${newSong.id}&source=${newSong.source}`
        )
        console.log('已调用go代码播放音乐')
      } catch (err) {
        console.error('播放失败：', (err as Error).message)
      }
    }

    // 加载歌词
    playerStore.setLyrics([])
    const lyricData = await loadLyricApi(newSong.id, newSong.source)
    // 如果当前播放的音频和新的不是同一个，下面就不再渲染歌词
    if (playerStore.currentSong?.id !== newSong.id) return

    // 判断歌词是否存在
    if (lyricData.lyric) {
      const gc = await ParseLrcService.Parse(lyricData.lyric)
      const lines = (gc ?? []).filter((l): l is LyricLine => l !== null)
      playerStore.setLyrics(lines)
      await Events.Emit('player-lyrics-sync', gc)
    }
  }
)

// 监听 Play/Pause 状态
// watch(
//   () => playerStore.isPlaying,
//   (playing) => {
//     if (!audioRef.value) return
//     playing ? audioRef.value.play().catch((e) => console.error(e)) : audioRef.value.pause()
//   }
// )

const handleSeek = async (time: number) => {
  // playerStore.setCurrentTime(time)
  // await PlayerService.Seek(time)
}

const textContainerRef = ref<HTMLElement | null>(null)
const textInnerRef = ref<HTMLElement | null>(null)
const isHovering = ref(false)
const textWidth = ref(0)
const containerWidth = ref(0)

// 计算是否溢出
const isOverflow = computed(() => {
  return textWidth.value > containerWidth.value
})

// 计算移动距离（向左为负）
const moveDistance = computed(() => {
  return isOverflow.value ? -(textWidth.value - containerWidth.value + 10) : 0
})

// 计算动画时长（距离越远时间越长，每秒 20px）
const duration = computed(() => {
  if (!isOverflow.value) return '0.3s'
  return `${Math.abs(moveDistance.value) / 20}s`
})

// 监听鼠标移入
const handleMouseEnter = async () => {
  if (!textContainerRef.value || !textInnerRef.value) return
  await nextTick()

  containerWidth.value = textContainerRef.value.offsetWidth
  textWidth.value = textInnerRef.value.offsetWidth

  isHovering.value = true
}

// 监听鼠标移出
const handleMouseLeave = () => {
  isHovering.value = false
}

// 页面初次加载时测一次宽度
const initWidth = () => {
  if (!textContainerRef.value || !textInnerRef.value) return
  containerWidth.value = textContainerRef.value.offsetWidth
  textWidth.value = textInnerRef.value.offsetWidth
}

initWidth()

const audioRef = ref<HTMLAudioElement | null>(null)

const showLyric = () => {
  Events.Emit('open-lyric-window')
}

// 主窗口监听歌词窗口的呼唤
Events.On('lyric-window-ready', () => {
  if (playerStore.currentSong) {
    // 把当前的歌词同步过去
    Events.Emit('player-lyrics-sync', playerStore.lyrics)
    // 把当前的时间同步过去
    // if (audioRef.value) {
    //   Events.Emit('player-time-sync', audioRef.value.currentTime)
    // }
  }
})

// --------------- 播放音乐go事件相关 ---------------
</script>

<template>
  <div
    class="text-white flex items-center justify-between h-full p-4 cursor-pointer"
    @mouseenter="handleMouseEnter"
    @mouseleave="handleMouseLeave"
  >
    <div class="flex gap-3 max-w-52 w-1/4 shrink-0 items-center">
      <div
        class="w-12 h-12 rounded-lg bg-linear-to-br from-indigo-600/40 to-purple-800/40 flex items-center justify-center shadow-lg shrink-0"
      >
        <img
          :src="playerStore.currentSong.cover?.replace('http://', 'https://')"
          referrerpolicy="no-referrer"
          v-if="playerStore.currentSong"
          alt="22"
        />
      </div>

      <!-- 关键：使用 flex-1 和 min-w-0 强制限定内部宽度 -->
      <div class="flex-1 min-w-0 flex flex-col justify-center">
        <div class="text-sm text-white font-semibold truncate w-full">
          {{ playerStore.currentSong?.name || '未知' }}
        </div>

        <!-- 文本容器，这里测试宽度 -->
        <div ref="textContainerRef" class="w-full overflow-hidden mt-0.5">
          <!-- 文本本体 -->
          <div
            ref="textInnerRef"
            class="text-[11px] text-gray-500 whitespace-nowrap inline-block"
            :style="{
              transform: `translateX(${isHovering && isOverflow ? moveDistance : 0}px)`,
              transition: `transform ${isHovering && isOverflow ? duration : '0.3s'} linear`,
            }"
          >
            {{ playerStore.currentSong?.artist }} - {{ playerStore.currentSong?.album }}
          </div>
        </div>
      </div>

      <div
        v-if="playerStore.currentSong"
        class="shrink-0 text-gray-500 hover:text-white cursor-pointer transition-colors ml-1"
      >
        <el-icon size="16"><StarFilled /></el-icon>
      </div>
    </div>
    <div class="w-2/4">
      <!--      进度条-->
      <ProgressBar @seek="handleSeek" />
    </div>
    <div class="w-1/4">
      <!--      控制-->
      <button @click="showLyric">
        <i-mdi-subtitles class="text-xl" />
      </button>
    </div>
  </div>
</template>
