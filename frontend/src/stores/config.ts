import { defineStore } from 'pinia'
import { AppConfig } from '../../bindings/changeme/config/index'

export const useConfigStore = defineStore('config', {
  state: () => ({
    serverAddr: '',
    downLocation: '',
  }),
  actions: {
    // 从 wails go 后端加载配置
    async loadServerAddr() {
      this.serverAddr = await AppConfig.GetServerAddr()
    },

    async loadDownLocation() {
      this.downLocation = await AppConfig.GetDownLocation()
    },

    // 保存到 Go，同时更新状态
    async saveServerAddr(val: string) {
      await AppConfig.SetServerAddr(val)
      this.serverAddr = val
    },

    async saveDownLocation(val: string) {
      await AppConfig.SetDownLocation(val)
      this.downLocation = val
    },
  },
})
