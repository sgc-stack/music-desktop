import request from '@/util/request'
import { PlaylistItem, Song } from '@/apis/playlist/types'

// 获取推荐歌单
export const getRecommendPlaylists = (sources: string[] = ['qq', 'kugou', 'netease']) => {
  return request.get<PlaylistItem[]>('/playlist/recommend', {
    params: { sources },
    paramsSerializer: {
      serialize: (params: Record<string, any>) => {
        const parts: string[] = []

        for (const key in params) {
          const value = params[key]

          if (Array.isArray(value)) {
            // 👇 核心改动：遍历数组，每个值都拼上 key=
            // 结果就是 sources=qq&sources=kugou&sources=netease
            value.forEach((val) => {
              parts.push(`${key}=${encodeURIComponent(val)}`)
            })
          } else if (value !== undefined && value !== null) {
            parts.push(`${key}=${encodeURIComponent(value)}`)
          }
        }

        return parts.join('&')
      },
    },
  })
}

export const loadMusicListApi = (id: string, source: string) => {
  return request.get<Song[]>('/playlist/detail', {
    params: {
      id: id,
      source: source,
    },
  })
}
