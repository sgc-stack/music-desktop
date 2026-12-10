/**
 * 格式化播放量/数字，超过万显示“万”
 * @param num 传入的数字
 * @returns 格式化后的字符串
 */
export function formatNumber(num: number | undefined | null): string {
  // 处理空值
  if (num === undefined || num === null || isNaN(num)) return '0'

  // 小于 10000 原样显示
  if (num < 10000) {
    return num.toString()
  }

  // 超过 10000，转为以万为单位
  const wanValue = num / 10000

  // 如果超过 1 亿，为了阅读体验，可以继续处理（可选）
  // if (wanValue >= 10000) {
  //   return (wanValue / 10000).toFixed(1).replace(/\.0$/, '') + '亿';
  // }

  // 保留 1 位小数（比如 1.2万），并把末尾的 .0 去掉（比如 1.0万 变成 1万）
  return wanValue.toFixed(1).replace(/\.0$/, '') + '万'
}

export const formatTime = (time: number) => {
  if (!time || isNaN(time)) return '00:00'
  const m = Math.floor(time / 60)
  const s = Math.floor(time % 60)
  return `${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`
}

/**
 * 将数组类型的参数序列化为重复 key 的形式
 * 例: { sources: ['qq', 'kugou'] } => 'sources=qq&sources=kugou'
 */
export const arrayParamsSerializer = {
  serialize: (params: Record<string, any>) => {
    const parts: string[] = []

    for (const key in params) {
      const value = params[key]

      if (Array.isArray(value)) {
        value.forEach((val) => {
          parts.push(`${key}=${encodeURIComponent(val)}`)
        })
      } else if (value !== undefined && value !== null) {
        parts.push(`${key}=${encodeURIComponent(value)}`)
      }
    }

    return parts.join('&')
  },
}
