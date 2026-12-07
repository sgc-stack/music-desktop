<script setup lang="ts">
import { useRoute } from 'vue-router'
import { ref, watch } from 'vue'
import MusicTable from '@/views/PlayDetail/components/MusicTable.vue'
import { searchSongs } from '@/apis/songs'
import { Song } from '@/apis/playlist/types'
const route = useRoute()

const keyword = ref<string>('')
const type = ref<string>('')
const songTable = ref<Song[]>([])
// 推荐做法：监听路由变化。这样用户在搜索页顶部再次搜索时，页面不用刷新，数据直接变
watch(
  () => route.query,
  async (newQuery) => {
    const newKeyword = newQuery.keyword as string
    const newType = newQuery.type as string

    if (newKeyword) {
      songTable.value = []
      // 调用你的接口获取数据
      console.log('搜索关键字：', newKeyword, '类型：', newType)
      // fetchSearchData(newKeyword, newType)
      keyword.value = newKeyword
      type.value = newType
      try {
        const res = await searchSongs(newKeyword, newType)
        songTable.value = res.songs
      } catch (e) {
        console.error('搜索失败', e)
      }
    }
  },
  { immediate: true }
)
</script>

<template>
  <div class="flex items-center justify-between mb-6">
    <div>
      <h1 class="text-2xl font-bold set-text flex items-center gap-2">
        搜索" <span class="text-[#6366f1]">{{ keyword }}</span>"
      </h1>
      <p class="text-sm set-muted mt-1 text-[#676e7b]">找到{{ songTable.length ?? 0 }}首单曲</p>
    </div>
  </div>
  <MusicTable :songs="songTable" />
</template>

<style scoped></style>
