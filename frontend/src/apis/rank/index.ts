import request from '@/util/request'
import { ToplistResponse } from '@/apis/rank/types'

export const geRankList = (sources: string[] = ['qq', 'kugou', 'netease']) => {
  return request.get<ToplistResponse>('/ranking/toplists', {
    params: {
      sources: sources,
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
