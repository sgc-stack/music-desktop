import { LyricLine, Word } from '@/apis/songs/types'

/** 解析你的这种单字 lrc */
export function parseWordLrc(raw: string): LyricLine[] {
  const lineGroups = raw.split('\n')
  const result: LyricLine[] = []
  const timeReg = /\[(\d{2}):(\d{2})\.(\d{2,3})](.*)/

  for (const group of lineGroups) {
    const words: Word[] = []
    // 一行分组里可能连续多个 [xx:xx.xx]字
    let match: RegExpExecArray | null
    const subStr = group
    const regG = new RegExp(timeReg, 'g')
    while ((match = regG.exec(subStr)) !== null) {
      const min = Number(match[1])
      const sec = Number(match[2])
      const msStr = match[3]
      const secTotal = min * 60 + sec + Number(msStr) / (msStr.length === 2 ? 100 : 1000)
      const char = match[4].trim()
      if (char) {
        words.push({ text: char, time: secTotal })
      }
    }
    if (words.length === 0) continue
    result.push({
      start: words[0].time,
      end: words[words.length - 1].time,
      words,
    })
  }
  return result
}
