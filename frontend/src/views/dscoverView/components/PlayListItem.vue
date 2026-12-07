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
  <div class="playlist-card bg-[#16161d] rounded-xl overflow-hidden cursor-pointer group">
    <div
      class="relative aspect-square bg-linear-to-br from-indigo-600/40 to-purple-800/40 flex items-center justify-center"
    >
      <img :src="prop.cover" :alt="prop.title" />
    </div>
    <div class="p-3">
      <div class="text-[13px] font-medium text-white truncate">{{ prop.title }}</div>
      <div class="text-[11px] text-gray-500 mt-1 flex items-center gap-1">
        <span
          class="w-1.5 h-1.5 rounded-full"
          :class="sourceColorMap[prop.source] || 'bg-gray-500'"
        ></span>
        {{ sourceNameMap[prop.source] || '未知' }}
        <span v-if="prop.count > 0">· {{ prop.count }}首</span>
      </div>
    </div>
  </div>
</template>

<style scoped></style>
