<script setup lang="ts">
import { Avatar, ColdDrink, Compass, Search, TrendCharts } from '@element-plus/icons-vue'
import IconMusic from '~icons/mdi/music-note'
import IconPlaylist from '~icons/mdi/playlist-music'
import IconAlbum from '~icons/mdi/album'
import type { Component } from 'vue'
import { Window } from '@wailsio/runtime'
import { ref } from 'vue'
import MusicPlayer from '@/components/MusicPlayer.vue'
import { useRouter } from 'vue-router'
const router = useRouter()
interface RightListItem {
  title: string
  icon: Component
  path: string
}

interface SearchParam {
  keyword: string
  type: string
}

const closeWindows = () => {
  Window.Close()
}

const minWindow = () => {
  Window.Minimise()
}

const searchData = ref<SearchParam>({
  keyword: '',
  type: 'song',
})

const options = [
  { label: '单曲', value: 'song', icon: IconMusic },
  { label: '歌单', value: 'playlist', icon: IconPlaylist },
  { label: '专辑', value: 'album', icon: IconAlbum },
]

const rightData: RightListItem[] = [
  { title: '发现', icon: Compass, path: '/discover' },
  { title: '搜索', icon: Search, path: '/search' },
  { title: '榜单', icon: TrendCharts, path: '/ranking' },
  { title: '我的歌单', icon: Avatar, path: '/my-playlist' },
]

const openSettingPage = () => {
  router.push({
    path: '/setting',
  })
}

const handleSearch = () => {
  router.push({
    path: '/search-result',
    query: {
      keyword: searchData.value.keyword,
      type: searchData.value.type,
    },
  })
}
</script>

<template>
  <!-- 整体垂直布局：上面是主内容，下面是播放器 -->
  <div class="flex flex-col h-screen overflow-hidden bg-[#0b0b0f]">
    <!-- 上半部分：左右分栏 -->
    <div class="flex flex-1 overflow-hidden flex-row text-white">
      <!-- 左侧侧边栏 -->
      <div class="w-56 bg-[#121218] flex flex-col shrink-0">
        <div
          class="h-16 border-b border-[#222227] flex items-center px-4 gap-3 cursor-pointer select-none"
        >
          <div
            class="w-8 h-8 rounded-lg bg-linear-to-br from-indigo-500 to-purple-600 flex items-center justify-center shadow-lg shadow-indigo-500/20"
          >
            <!--            <el-icon><ColdDrink /></el-icon>-->
            <img src="../static/appicon.png" alt="1" />
          </div>
          <div class="flex flex-col justify-center">
            <span class="text-white text-[15px] font-bold leading-tight tracking-wide"
              >Go Music</span
            >
            <span class="text-[10px] text-gray-500 font-medium">桌面播放器</span>
          </div>
        </div>

        <nav class="flex-1">
          <div class="space-y-1 p-4 overflow-y-auto">
            <router-link
              v-for="item in rightData"
              :key="item.path"
              class="text-sm font-medium flex gap-1 items-center text-gray-400 hover:bg-white/5 hover:text-white transition-colors cursor-pointer py-2.5 px-3 rounded-xl"
              :to="item.path"
              active-class="!bg-white/10 !text-white"
            >
              <el-icon> <component :is="item.icon" /></el-icon>
              <span>{{ item.title }}</span>
            </router-link>
          </div>

          <div class="p-4">
            <div class="mb-2 px-3 text-[11px] uppercase tracking-wider text-gray-500 font-semibold">
              平台
            </div>
            <div class="space-y-1">
              <button
                class="w-full flex items-center gap-3 px-3 py-2 rounded-lg text-sm text-gray-300 hover:bg-white/5 transition"
              >
                <span
                  class="w-5 h-5 rounded bg-red-500/20 text-red-400 flex items-center justify-center text-[9px] font-bold"
                  >网</span
                >
                网易云
              </button>
              <button
                class="w-full flex items-center gap-3 px-3 py-2 rounded-lg text-sm text-gray-300 hover:bg-white/5 transition"
              >
                <span
                  class="w-5 h-5 rounded bg-green-500/20 text-green-400 flex items-center justify-center text-[9px] font-bold"
                  >Q</span
                >
                QQ音乐
              </button>
              <button
                class="w-full flex items-center gap-3 px-3 py-2 rounded-lg text-sm text-gray-300 hover:bg-white/5 transition"
              >
                <span
                  class="w-5 h-5 rounded bg-blue-500/20 text-blue-400 flex items-center justify-center text-[9px] font-bold"
                  >酷</span
                >
                酷狗
              </button>
            </div>
          </div>
        </nav>
        <div class="px-3 py-3 border-t border-[#222227] h-16">
          <button
            class="w-full flex items-center gap-3 px-3 py-2 rounded-lg set-subtext hover:bg-white/5 text-sm transition"
            @click="openSettingPage"
          >
            <i-lucide-settings class="text-[#9ca3af]" />
            <span class="text-[#9ca3af]">设置</span>
            <i-ei-chevron-right class="ml-auto text-[10px] opacity-50 w-6 h-6" />
          </button>
        </div>
      </div>

      <!-- 右侧主内容区 -->
      <!-- 👇 这里用 flex-col 和 overflow-hidden 彻底干掉全局白边 -->
      <div class="flex-1 flex flex-col overflow-hidden bg-[#0b0b0f]">
        <!-- 顶部 Header（固定高度，不参与滚动） -->
        <header
          class="h-16 border-b border-[#222227] shrink-0 flex items-center justify-between pl-4 pr-0"
        >
          <div class="flex gap-4">
            <el-input
              v-model="searchData.keyword"
              placeholder="搜索歌单名、关键词..."
              class="custom-input custom-search-input"
              @keydown.enter="handleSearch"
            >
              <template #prefix>
                <el-icon class="el-input__icon"><Search /></el-icon>
              </template>
            </el-input>

            <el-segmented v-model="searchData.type" :options="options" class="custom-segmented">
              <template #default="scope">
                <div class="flex items-center gap-1">
                  <el-icon :size="16">
                    <component :is="scope.item.icon" />
                  </el-icon>
                  <span>{{ scope.item.label }}</span>
                </div>
              </template>
            </el-segmented>
          </div>

          <div class="h-full flex">
            <button
              class="group w-14 h-full flex items-center justify-center hover:bg-gray-600 text-gray-400 hover:text-white transition-colors duration-200 cursor-pointer"
              @click="minWindow"
            >
              <svg
                class="w-4 h-4"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path d="M5 12h14" />
              </svg>
            </button>

            <button
              class="group w-14 h-full flex items-center justify-center hover:bg-red-500 text-gray-400 hover:text-white transition-colors duration-200 cursor-pointer"
              @click="closeWindows"
            >
              <svg
                class="w-4 h-4"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path d="M18 6L6 18M6 6l12 12" />
              </svg>
            </button>
          </div>
        </header>

        <!-- 真正的滚动区域（只有这里会出现滚动条） -->
        <main class="flex-1 overflow-y-auto p-6">
          <router-view />
        </main>
      </div>
    </div>

    <!-- 底部播放器（固定高度） -->
    <!-- 👇 h-22 改成 h-[88px]，或者用 h-24 -->
    <div class="h-22 shrink-0 bg-[#121216] border-t border-[#313133]">
      <MusicPlayer />
    </div>
  </div>
</template>

<style scoped>
/* 滚动条美化（解决苹果电脑白边问题） */
:deep(::-webkit-scrollbar) {
  width: 8px;
  height: 8px;
}
:deep(::-webkit-scrollbar-track) {
  background: transparent;
}
:deep(::-webkit-scrollbar-thumb) {
  background: rgba(255, 255, 255, 0.1);
  border-radius: 10px;
}
:deep(::-webkit-scrollbar-thumb:hover) {
  background: rgba(255, 255, 255, 0.2);
}

:deep(.custom-segmented) {
  --el-segmented-bg-color: #16161d;
  --el-segmented-item-selected-bg-color: #6366f1;
  --el-segmented-item-selected-color: #ffffff;
  --el-segmented-item-color: #9ca3af;
  --el-segmented-item-hover-color: #ffffff;
  --el-segmented-item-hover-bg-color: transparent;
  --el-segmented-item-active-bg-color: transparent;
  border: 1px solid rgba(255, 255, 255, 0.05);
  padding: 2px;
  border-radius: 10px;
}

:deep(.custom-search-input) {
  --el-input-height: 38px;
  --el-input-bg-color: #16161d;
  --el-input-border-radius: 12px;
  --el-input-border-color: rgba(255, 255, 255, 0.1);
}

:deep(.custom-input .el-input__wrapper) {
  background-color: #16161d !important;
  box-shadow: 0 0 0 1px rgba(255, 255, 255, 0.1) inset !important;
  border-radius: 12px;
}
:deep(.custom-input .el-input__wrapper.is-focus) {
  background-color: #222227 !important;
  box-shadow: 0 0 0 1px #6366f1 inset !important;
}
:deep(.custom-input .el-input__inner) {
  color: #ffffff;
}
:deep(.custom-input .el-input__inner::placeholder) {
  color: #6b7280;
}
:deep(.custom-input .el-input__prefix),
:deep(.custom-input .el-input__suffix) {
  color: #6b7280;
}
</style>
