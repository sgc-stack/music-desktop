<script setup lang="ts">
import { KugouToplist, NeteaseToplist, QqToplist } from '@/apis/rank/types'
import { formatNumber } from '@/util/format'
import { useRouter } from 'vue-router'
const router = useRouter()

const props = defineProps<{
  toplist: QqToplist | KugouToplist | NeteaseToplist
}>()

const sourceName = (source: string): string => {
  if (source === 'qq') {
    return 'QQ音乐'
  } else if (source === 'kugou') {
    return '酷狗'
  } else {
    return '网易云'
  }
}

// 跳转到榜单详情
const jumpRankDetail = () => {
  router.push({
    path: '/rank-detail',
    query: {
      rankId: props.toplist.id,
    },
  })
}
</script>

<template>
  <div
    class="flex cursor-pointer flex-col rounded-2xl border border-[#252529] transition-colors duration-1000 hover:border-[#6366f1]"
  >
    <!--    头部-->
    <div class="flex items-center justify-between gap-1.5 p-4">
      <img :src="toplist.cover" class="h-12 w-12 rounded" />
      <div class="flex-1">
        <div class="flex gap-2">
          <h1 class="set-text truncate text-sm font-semibold">
            {{ toplist.name }}
          </h1>
          <span
            class="platform-tag"
            :class="{
              'platform-qq': toplist.source === 'qq',
              'platform-kg': toplist.source === 'kugou',
              'platform-wy': toplist.source === 'netease',
            }"
            >{{ sourceName(toplist.source) }}</span
          >
        </div>
        <p class="set-muted mt-0.5 text-[11px] text-[#6b7280]">每日更新</p>
      </div>
    </div>
    <!--    身体-->
    <div class="flex-1 space-y-1.5 px-4 pb-3 text-[11px] text-[#616772]">
      <div class="flex items-center gap-1.5">
        <i-lucide-list-music class="h-3 w-3 text-[#616772]" />
        <span>共 {{ toplist.track_count }}首</span>
      </div>

      <div class="flex items-center gap-1.5">
        <i-lucide-headphones class="h-3 w-3 text-[#616772]" />
        <span>播放量 {{ formatNumber(toplist.play_count) }}</span>
      </div>

      <div class="flex items-start gap-1.5">
        <i-lucide-info class="mt-0.5 h-3 w-3 shrink-0 text-[#616772]" />
        <span v-if="toplist.description" class="line-clamp-2">{{
          toplist.description
        }}</span>
        <span v-else> 无 </span>
      </div>
    </div>
    <!--    脚部-->
    <div
      class="flex h-10 items-center justify-between px-4 py-2.5"
      style="border-top: 1px solid #252529"
    >
      <span class="set-muted text-[10px] text-[#6b7280]"
        >每日更新 · {{ toplist.track_count }}首</span
      >
      <button
        class="text-[11px] font-medium"
        style="color: #6366f1"
        @click="jumpRankDetail"
      >
        查看全部
      </button>
    </div>
  </div>
</template>

<style scoped>
.line-clamp-2 {
  overflow: hidden;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}
.rank-badge-1 {
  background: linear-gradient(135deg, #f59e0b, #ef4444);
  color: #fff;
}

.rank-badge-2 {
  background: linear-gradient(135deg, #94a3b8, #64748b);
  color: #fff;
}

.rank-badge-3 {
  background: linear-gradient(135deg, #c2410c, #9a3412);
  color: #fff;
}

.rank-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: 8px;
  font-size: 11px;
  font-weight: 700;
  flex-shrink: 0;
}

.platform-tag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 10px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 6px;
}

.platform-qq {
  background: rgba(34, 197, 94, 0.15);
  color: #4ade80;
}

.platform-kg {
  background: #1b2648;
  color: #5a97ff;
}

.platform-wy {
  background: #3f171b;
  color: #d64c4b;
}
</style>
