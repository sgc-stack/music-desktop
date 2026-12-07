export interface SupportScan {
  name: string
  source: string
}

export interface QrCodeRes {
  source: string
  key: string
  url: string
  expires_at: number
  image_url: string
}

export interface KugouResponse {
  source: string
  key: string
  status: string
  message: string
  cookie: string

  cookies: {
    KUGOU_API_DEV: string
    KUGOU_API_GUID: string
    KUGOU_API_MAC: string
    KUGOU_API_MID: string
    token: string
    userid: string
  }
  extra: {
    cookie_length: string
    cookie_saved: string
    cookie_source: string
    error_code: string
    status: string
  }
}

export interface SystemCookies {
  kugou: string
  netease: string
  qq: string
}
