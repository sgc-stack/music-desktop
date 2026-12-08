<script setup lang="ts">
import { onMounted, ref } from 'vue'
import PlayListItem from '@/views/dscoverView/components/PlayListItem.vue'
import { getRecommendPlaylists } from '@/apis/playlist'
import { PlaylistItem } from '@/apis/playlist/types'
import { useRouter } from 'vue-router'
const router = useRouter()
const recommendList = ref<PlaylistItem[]>([])

const loadRecommendPlaylists = async () => {
  const data = await getRecommendPlaylists()
  console.log('推荐歌单：' + JSON.stringify(data))
  recommendList.value = data
}

const goToDetail = (item: PlaylistItem) => {
  router.push({
    path: '/play-detail',
    query: { id: item.id, source: item.source },
    state: {
      cover: item.cover,
      name: item.name,
      creator: item.creator,
      play_count: item.play_count,
      track_count: item.track_count || 0,
    },
  })
}
onMounted(() => {
  loadRecommendPlaylists()
})
</script>

<template>
  <div>
    <div class="mb-4 flex items-center justify-between">
      <div class="flex items-center gap-2">
        <i-ph-fire class="text-orange-400" />
        <h2 class="text-lg font-bold text-white">推荐歌单</h2>
      </div>
      <div
        class="cursor-pointer text-xs text-gray-500 transition hover:text-indigo-400"
      >
        查看全部
      </div>
    </div>
    <div
      class="grid grid-cols-3 gap-4 overflow-hidden md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6"
    >
      <PlayListItem
        v-for="item in recommendList"
        :key="item.id"
        :title="item.name"
        :cover="item.cover"
        :source="item.source"
        :count="item.track_count"
        @click="goToDetail(item)"
      />
    </div>
  </div>
</template>

<style scoped></style>
