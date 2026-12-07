import request from '@/util/request'
import { Lyric } from '@/apis/songs/types'
import { Song, SongWrap } from '@/apis/playlist/types'

export const loadLyricApi = (id: string, source: string) => {
  return request.get<Lyric>('music/lyric', {
    params: {
      id: id,
      source: source,
    },
  })
}

export const searchSongs = (
  keyWord: string,
  type: string,
  source: string[] = ['qq', 'kugou', 'netease']
) => {
  return request.get<SongWrap>('/music/search', {
    params: {
      q: keyWord,
      type: type,
      sources: source,
    },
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
