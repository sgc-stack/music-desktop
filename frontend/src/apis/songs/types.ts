export interface Lyric {
  lyric: string
}

export type Word = {
  text: string
  time: number // 秒
}
export type LyricLine = {
  start: number
  end: number
  words: Word[]
}
