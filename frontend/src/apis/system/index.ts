import request from '@/util/request'
import { KugouResponse, QrCodeRes, SupportScan, SystemCookies } from '@/apis/system/types'
export const textConnApi = () => {
  return request.get<SupportScan[]>('/system/qr_login/sources')
}

export const getQrAddr = (source: string) => {
  return request.post<QrCodeRes>(`/system/qr_login/${source}`)
}

export const checkQrScanState = (source: string, key: string) => {
  return request.get<KugouResponse>(
    `/system/qr_login/${source}?key=${encodeURIComponent(key)}&_t=${encodeURIComponent(Date.now().toString())}`,
    {
      headers: {
        'Cache-Control': 'no-cache',
        Pragma: 'no-cache',
      },
    }
  )
}

export const loadSystemCookies = () => {
  return request.get<SystemCookies>('/system/cookies')
}
