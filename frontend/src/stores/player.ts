import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { Song } from '@/apis/playlist/types'
import { LyricLine } from '../../bindings/changeme/utils'
import { PlayerService } from '../../bindings/changeme/services/index'
// import { LyricLine } from '@/apis/songs/types'

export const usePlayerStore = defineStore('player', () => {
  // --- State (状态) ---
  const playlist = ref<Song[]>([])
  const currentIndex = ref<number>(-1) // 当前播放的歌曲
  const isPlaying = ref(false) // 是否正在播放
  const currentTime = ref(0) // 当前播放时间（秒）
  const duration = ref(0) // 总时长（秒）

  const currentSong = computed(() => {
    if (currentIndex.value >= 0 && currentIndex.value < playlist.value.length) {
      return playlist.value[currentIndex.value]
    }
    return null
  })

  const playList = (songs: any[], startIndex: number = 0) => {
    if (currentIndex.value === startIndex && playlist.value === songs) {
      isPlaying.value = false
      setTimeout(() => {
        isPlaying.value = true
      }, 50)
      return
    }

    playlist.value = songs
    currentIndex.value = startIndex
    isPlaying.value = true
  }

  // --- Getters (计算属性) ---
  const progress = computed(() => {
    return duration.value > 0 ? (currentTime.value / duration.value) * 100 : 0
  })

  // --- Actions (方法) ---
  const playSong = (song: any) => {
    const index = playlist.value.findIndex((s) => s.id === song.id)
    if (index !== -1) {
      currentIndex.value = index
    } else {
      playlist.value.push(song)
      currentIndex.value = playlist.value.length - 1
    }
    isPlaying.value = true
  }

  const togglePlay = () => {
    isPlaying.value = !isPlaying.value
  }

  const setPlaying = (status: boolean) => {
    isPlaying.value = status
  }

  const setCurrentTime = (time: number) => {
    currentTime.value = time
  }

  const clearPlayList = () => {
    PlayerService.Stop().then(() => {
      playlist.value = []
      currentIndex.value = -1
    }) //暂停当前播放的歌曲
  }

  // 3. 下一首
  const next = () => {
    if (playlist.value.length === 0) return
    // 如果到了最后一首，循环回第一首（或者你可以改成暂停）
    currentIndex.value = (currentIndex.value + 1) % playlist.value.length
    // isPlaying.value = true
  }
  const setDuration = (time: number) => {
    duration.value = time
  }
  // 4. 上一首
  const prev = () => {
    if (playlist.value.length === 0) return
    // 如果到了第一首，循环回最后一首
    currentIndex.value =
      (currentIndex.value - 1 + playlist.value.length) % playlist.value.length
    isPlaying.value = true
  }

  const lyrics = ref<LyricLine[]>([])
  const currentLyricIndex = ref(-1)

  // 设置歌词（接收解析后的数组）
  const setLyrics = (newLyrics: LyricLine[]) => {
    lyrics.value = newLyrics
    currentLyricIndex.value = -1 // 切歌时重置高亮索引
  }

  // 根据当前播放时间（秒），计算当前应该高亮哪一句
  const updateLyricIndex = (currentSec: number) => {}

  // 必须 return 出去才能在组件里使用
  return {
    playlist,
    playList,
    currentIndex,
    currentSong,
    isPlaying,
    currentTime,
    duration,
    playSong,
    next,
    prev,
    setPlaying,
    togglePlay,
    setCurrentTime,
    setDuration,
    setLyrics,
    updateLyricIndex,
    lyrics,
    clearPlayList,
  }
})
