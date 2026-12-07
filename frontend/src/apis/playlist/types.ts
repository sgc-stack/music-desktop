export interface PlaylistItem {
  id: string
  name: string
  cover: string
  track_count: number
  play_count: number
  creator: string
  description: string
  source: string
  link: string
}

export interface SongWrap {
  albums: string
  playlists: string
  type: string
  songs: Song[]
}

export interface Song {
  id: string
  name: string
  artist: string
  album: string
  album_id: string
  duration: number
  size: number
  bitrate: number
  source: string
  url: string
  ext: string
  cover: string
  link: string
  extra: {
    song_id: string
  }
}
