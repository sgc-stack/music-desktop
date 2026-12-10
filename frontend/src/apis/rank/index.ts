import request from '@/util/request'
import { ToplistResponse } from '@/apis/rank/types'
import { arrayParamsSerializer } from '@/util/format'

export const geRankList = (sources: string[] = ['qq', 'kugou', 'netease']) => {
  return request.get<ToplistResponse>('/ranking/toplists', {
    params: {
      sources: sources,
    },
    paramsSerializer: arrayParamsSerializer,
  })
}
