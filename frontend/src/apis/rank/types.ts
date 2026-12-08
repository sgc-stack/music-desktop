// 通用榜单基础字段（qq / kugou 共用）
export interface ToplistBase {
  id: string
  name: string
  cover: string
  description: string
  update_frequency: string
  track_count: number
  play_count: number
  link: string
}

// QQ 音乐的 extra
export interface QqToplistExtra {
  group: string
  group_id: string
  grouptype: string
  period: string
  title_detail: string
  top_type: string
  update_time: string
}

export interface QqToplist extends ToplistBase {
  source: 'qq'
  extra: QqToplistExtra
}

// 酷狗音乐的 extra
export interface KugouToplistExtra {
  classify: string
  freq_type: string
  group: string
  issue: string
  publish_time: string
  rank_cid: string
  rank_type: string
}
export interface NeteaseToplistExtra {
  toplist_type: string // 比如 "S"
  update_time: string // 时间戳字符串，比如 "1796708468646"
}
export interface NeteaseToplist extends ToplistBase {
  source: 'netease'
  extra: NeteaseToplistExtra
}

export interface KugouToplist extends ToplistBase {
  source: 'kugou'
  extra: KugouToplistExtra
}

// 联合类型
export type Toplist = QqToplist | KugouToplist | NeteaseToplist

// 按平台分组的来源
export interface ToplistSource<T extends Toplist = Toplist> {
  source: T['source']
  name: string
  toplists: T[]
}

// 接口响应
export interface ToplistResponse {
  sources: ToplistSource[]
  toplists: Toplist[]
}
