<script setup lang="ts">
import { PlaylistItem } from '@/apis/playlist/types'
import { sourceColorMap, sourceNameMap } from '@/constants/source'

interface Props {
  title: string
  cover: string
  source: string // 比如 'qq', 'netease'
  count: number // 歌曲数量
}

const prop = defineProps<Props>()
</script>

<template>
  <div
    class="playlist-card group transform cursor-pointer overflow-hidden rounded-xl bg-[#16161d] transition-all duration-300 hover:scale-105"
  >
    <div
      class="relative flex aspect-square items-center justify-center bg-linear-to-br from-indigo-600/40 to-purple-800/40"
    >
      <img :src="prop.cover" :alt="prop.title" />
    </div>
    <div class="p-3">
      <div class="truncate text-[13px] font-medium text-white">
        {{ prop.title }}
      </div>
      <div class="mt-1 flex items-center gap-1 text-[11px] text-gray-500">
        <span
          class="h-1.5 w-1.5 rounded-full"
          :class="sourceColorMap[prop.source] || 'bg-gray-500'"
        ></span>
        {{ sourceNameMap[prop.source] || '未知' }}
        <span v-if="prop.count > 0">· {{ prop.count }}首</span>
      </div>
    </div>
  </div>
</template>

<style scoped></style>
