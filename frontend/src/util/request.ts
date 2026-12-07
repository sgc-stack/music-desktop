import axios from 'axios'
import type { AxiosInstance, AxiosRequestConfig, AxiosResponse } from 'axios'
import type { ApiResponse } from '@/types/api'

class Request {
  private instance: AxiosInstance

  constructor(config: AxiosRequestConfig) {
    // 1. 创建 axios 实例
    this.instance = axios.create(config)

    // 2. 请求拦截器 (可以在这里统一加上 Token 等)
    this.instance.interceptors.request.use(
      (config) => {
        // 比如：如果有 token，就加上
        // const token = localStorage.getItem('token')
        // if (token) config.headers.Authorization = `Bearer ${token}`
        return config
      },
      (error) => {
        return Promise.reject(error)
      }
    )

    // 3. 响应拦截器 (统一处理错误，剥离无用数据)
    this.instance.interceptors.response.use(
      (response: AxiosResponse) => {
        const res = response.data

        // 存在 code 字段，代表是带业务码的包装返回
        if (res.code !== undefined) {
          if (res.code !== 200) {
            console.error('业务错误:', res.msg)
            return Promise.reject(new Error(res.msg || 'Error'))
          }
          return res.data
        }
        // 没有 code，直接返回原始对象（适配你这个接口）
        return res

        // 假设你的后端业务错误码不是 200，在这里统一弹窗提示
        // if (res.code !== 200 && res.code !== undefined) {
        //   console.error('业务错误:', res.msg)
        //   // 可以接入 Element Plus 的 ElMessage 提示
        //   return Promise.reject(new Error(res.msg || 'Error'))
        // }
        //
        // // 直接返回数据，这样页面里就不用写 res.data 了
        // return res.data
      },
      (error) => {
        // 处理 HTTP 错误状态码
        console.error('网络请求错误:', error.message)
        return Promise.reject(error)
      }
    )
  }

  // 封装泛型请求方法
  public get<T = any>(url: string, config?: AxiosRequestConfig): Promise<T> {
    return this.instance.get(url, config)
  }

  public post<T = any>(url: string, data?: any, config?: AxiosRequestConfig): Promise<T> {
    return this.instance.post(url, data, config)
  }

  // 按需补充 put、delete 等...
  public put<T = any>(url: string, data?: any, config?: AxiosRequestConfig): Promise<T> {
    return this.instance.put(url, data, config)
  }

  public delete<T = any>(url: string, config?: AxiosRequestConfig): Promise<T> {
    return this.instance.delete(url, config)
  }
}

// 导出配置好的 axios 实例
export default new Request({
  // 你的 Go 后端地址
  baseURL: '/api/v1',
  timeout: 10000,
})
