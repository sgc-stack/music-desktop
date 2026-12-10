import request from '@/util/request'
import { PlaylistItem, Song } from '@/apis/playlist/types'
import { arrayParamsSerializer } from '@/util/format'

// 获取推荐歌单
export const getRecommendPlaylists = (
  sources: string[] = ['qq', 'kugou', 'netease']
) => {
  return request.get<PlaylistItem[]>('/playlist/recommend', {
    params: { sources },
    paramsSerializer: arrayParamsSerializer,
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
