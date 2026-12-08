<script setup lang="ts">
import { KugouToplist, NeteaseToplist, QqToplist } from '@/apis/rank/types'
import { formatNumber } from '@/util/format'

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
</script>

<template>
  <div
    class="border rounded-2xl border-[#252529] hover:border-[#6366f1] transition-colors duration-1000 cursor-pointer flex flex-col"
  >
    <!--    头部-->
    <div class="p-4 flex justify-between items-center gap-1.5">
      <img :src="toplist.cover" class="w-12 h-12 rounded" />
      <div class="flex-1">
        <div class="flex gap-2">
          <h1 class="text-sm font-semibold set-text truncate">{{ toplist.name }}</h1>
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
        <p class="text-[11px] set-muted mt-0.5 text-[#6b7280]">每日更新</p>
      </div>
    </div>
    <!--    身体-->
    <div class="px-4 pb-3 space-y-1.5 text-[11px] text-[#616772] flex-1">
      <div class="flex items-center gap-1.5">
        <i-lucide-list-music class="text-[#616772] w-3 h-3" />
        <span>共 {{ toplist.track_count }}首</span>
      </div>

      <div class="flex items-center gap-1.5">
        <i-lucide-headphones class="text-[#616772] w-3 h-3" />
        <span>播放量 {{ formatNumber(toplist.play_count) }}</span>
      </div>

      <div class="flex items-start gap-1.5">
        <i-lucide-info class="text-[#616772] w-3 h-3 mt-0.5 shrink-0" />
        <span v-if="toplist.description" class="line-clamp-2">{{ toplist.description }}</span>
        <span v-else> 无 </span>
      </div>
    </div>
    <!--    脚部-->
    <div
      class="flex items-center justify-between px-4 py-2.5 h-10"
      style="border-top: 1px solid #252529"
    >
      <span class="text-[10px] set-muted text-[#6b7280]">每日更新 · 300首</span>
      <button class="text-[11px] font-medium" style="color: #6366f1">查看全部</button>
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
