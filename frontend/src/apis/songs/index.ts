import request from '@/util/request'
import { Lyric } from '@/apis/songs/types'
import { Song, SongWrap } from '@/apis/playlist/types'
import { arrayParamsSerializer } from '@/util/format'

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
  // source: string[] = ['qq', 'kugou', 'netease', 'soda']
  source: string[] = ['qq', 'kugou', 'netease']
) => {
  return request.get<SongWrap>('/music/search', {
    params: {
      q: keyWord,
      type: type,
      sources: source,
    },
    paramsSerializer: arrayParamsSerializer,
  })
}
