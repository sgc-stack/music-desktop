import { createRouter, createWebHashHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

// 1. 定义路由表
const routes: RouteRecordRaw[] = [
  {
    path: '/lyric',
    name: 'Lyric',
    component: () => import('@/views/LyricWindow/index.vue'),
  },

  {
    path: '/',
    name: 'layout',
    redirect: '/discover',
    component: () => import('@/layout/index.vue'),
    children: [
      {
        path: 'discover',
        name: 'Discover',
        component: () => import('@/views/dscoverView/index.vue'),
      },
      {
        path: 'search',
        name: 'Search',
        component: () => import('@/views/SearchView/index.vue'),
      },
      {
        path: 'ranking',
        name: 'Ranking',
        component: () => import('@/views/rank/RankingView/index.vue'),
      },
      {
        path: 'my-playlist',
        name: 'MyPlaylist',
        component: () => import('@/views/MyPlaylistView/index.vue'),
      },
      {
        path: 'play-detail',
        name: '歌单详情',
        component: () => import('@/views/PlayDetail/index.vue'),
      },
      {
        path: 'setting',
        name: '设置',
        component: () => import('@/views/Settings/index.vue'),
      },
      {
        path: 'search-result',
        name: '搜索结果',
        component: () => import('@/views/SearchResult/index.vue'),
      },
      {
        path: 'rank-detail',
        name: '榜单详情',
        component: () => import('@/views/rank/RankDetail/index.vue'),
      },
    ],
  },
]

// 2. 创建路由实例
const router = createRouter({
  history: createWebHashHistory(), // 使用 Hash 模式，URL 会带 #
  routes,
})

// 3. 导出路由实例
export default router
