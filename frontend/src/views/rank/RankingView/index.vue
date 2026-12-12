<script setup lang="ts">
import RakingCard from '@/views/rank/RankingView/components/RakingCard.vue'
import { onMounted, ref } from 'vue'
import { geRankList } from '@/apis/rank'
import { Toplist } from '@/apis/rank/types'

const rankData = ref<Toplist[]>()

const doRankList = async () => {
  const data = await geRankList()
  const r = data.sources
  rankData.value = r.flatMap((platform) => platform.toplists || [])
}

onMounted(() => {
  doRankList()
})
</script>

<template>
  <div class="mb-6">
    <h1 class="set-text text-2xl font-bold">排行榜</h1>
    <p class="set-muted mt-1 text-sm text-[#6b7280]">
      QQ音乐 · 酷狗音乐 · 实时榜单
    </p>
  </div>
  <div class="grid grid-cols-1 gap-5 lg:grid-cols-2 xl:grid-cols-3">
    <RakingCard v-for="item in rankData" :key="item.id" :toplist="item" />
  </div>
</template>

<style scoped></style>
