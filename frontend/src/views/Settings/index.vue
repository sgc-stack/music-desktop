<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useConfigStore } from '@/stores/config'
import { getQrAddr, loadSystemCookies, textConnApi } from '@/apis/system'
import { QRService, SelectFolder } from '../../../bindings/changeme/utils/index'
import { FetchQrStatusService } from '../../../bindings/changeme/services/index'
import { showWarning } from '@/composables/useToast'

const configStore = useConfigStore()

interface SoftwareConfig {
  serverAddr?: string
  downLocation?: string
}
const kugouCookie = ref<string>('')
const qqCookie = ref<string>('')
const wangYiCookie = ref<string>('')
const qrDialog = reactive({
  visible: false, // 弹窗是否显示
  loading: false, // 是否正在获取二维码
  status: 'loading', // 当前状态：loading | waiting | scanned | success | expired | error
  platform: '', // 平台 key，如 'kugou'
  platformLabel: '', // 平台显示名，如 '酷狗音乐'
  key: '', // go-music-api 返回的扫码会话 key，用于轮询
  expireAt: 0, // 过期时间（毫秒时间戳），由 expires_at 换算
  statusText: '正在获取二维码...', // 状态提示文字
  statusColor: '#ffffff', // 状态文字颜色
  canRefresh: false, // 是否显示「重新获取二维码」按钮
})

const qrCodeContent = ref<string>('')
const softwareCnf = ref<SoftwareConfig>({
  serverAddr: '',
  downLocation: '',
})

const selectDir = async () => {
  try {
    softwareCnf.value.downLocation = await SelectFolder.SelectDownloadFolder()
    await configStore.saveDownLocation(softwareCnf.value.downLocation)
  } catch (e) {
    showWarning('目录打开失败')
  }
}
//保存地址
const saveAddr = async () => {
  if (!softwareCnf.value.serverAddr) {
    return
  }
  await configStore.saveServerAddr(softwareCnf.value.serverAddr)
}

// const saveDownLocation = async () => {
//   if (!softwareCnf.value.downLocation) {
//     return
//   }
// }

const testing = ref<boolean>(false)
const connStatus = ref<{
  ok: boolean
  msg: string
} | null>({
  ok: false,
  msg: '',
})
const testConn = async () => {
  testing.value = true
  connStatus.value = null
  try {
    const res = await textConnApi()
    if (res.length >= 0) {
      connStatus.value = { ok: true, msg: '连接成功' }
    } else {
      connStatus.value = { ok: false, msg: `连接失败` }
    }
  } catch {
    connStatus.value = { ok: false, msg: '无法连接，请检查地址与服务状态' }
  } finally {
    testing.value = false
  }
}
let pollTimer: number | null = null
const pollInterval = 3000
const openQrWin = async (name: string, source: string) => {
  qrDialog.visible = true
  qrDialog.platform = source
  qrDialog.platformLabel = name
  const data = await getQrAddr(source)
  if (source === 'qq') {
    qrCodeContent.value = data.image_url
  } else {
    const qrCodeBase = await QRService.Generate(data.url, 200)
    qrCodeContent.value = 'data:image/png;base64, ' + (qrCodeBase ?? '')
  }
  qrDialog.key = data.key
  qrDialog.expireAt = data.expires_at
  qrDialog.statusText = '获取二维码成功'

  startPoll()
  // 先跑一次，再定时
  await checkStatus()
  pollTimer = window.setInterval(checkStatus, pollInterval)
}

// 启动轮询
const startPoll = () => {
  stopPoll()
  poll()
}

// 停止轮询
const stopPoll = () => {
  if (pollTimer) {
    clearTimeout(pollTimer)
    pollTimer = null
  }
}
const loadAllCookies = async () => {
  const data = await loadSystemCookies()
  kugouCookie.value = data.kugou
  wangYiCookie.value = data.netease
  qqCookie.value = data.qq
}
onMounted(async () => {
  softwareCnf.value.serverAddr = configStore.serverAddr
  softwareCnf.value.downLocation = configStore.downLocation
  console.log('下载位置：' + configStore.downLocation)
  await loadAllCookies()
})
const refreshQr = () => {}
const closeQrDialog = () => {
  qrDialog.visible = false
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

// 轮询方法
const checkStatus = async () => {
  if (!qrDialog.visible) {
    stopPoll()
    return
  }
  try {
    const data = await FetchQrStatusService.FetchQrStatus(
      softwareCnf.value.serverAddr +
        '/api/v1/system/qr_login/' +
        qrDialog.platform +
        '?key=' +
        encodeURIComponent(qrDialog.key) + //(key)
        '&_t=' +
        encodeURIComponent(Date.now().toString())
    )

    if (data?.data.status === 'success') {
      if (qrDialog.platform === 'kugou') {
        kugouCookie.value = data.data.cookie
      } else if (qrDialog.platform === 'netease') {
        wangYiCookie.value = data.data.cookie
      } else if (qrDialog.platform === 'qq') {
        qqCookie.value = data.data.cookie
      }

      qrDialog.visible = false
      stopPoll()
      return
    }
  } catch (err) {
    console.error('扫码状态校验失败：', err)
  }

  // 继续下一轮
  pollTimer = window.setTimeout(poll, pollInterval)
}
const poll = checkStatus
</script>

<template>
  <div class="settings-page">
    <div class="mx-auto max-w-3xl space-y-6">
      <div class="mb-2">
        <h1 class="set-text text-2xl font-bold">设置</h1>
        <p class="set-muted mt-1 text-sm">配置服务器地址与各平台账号 Cookie</p>
      </div>
      <div class="rounded-2xl border border-[#2b2b2e] bg-[#121218] p-5">
        <div class="mb-4 flex items-center gap-3">
          <div
            class="flex h-9 w-9 items-center justify-center rounded-xl bg-[#20213f] text-[#6366f1]"
          >
            <i-lucide-server />
          </div>
          <div>
            <h2 class="set-text text-sm font-semibold">服务器地址</h2>
            <p class="set-muted text-[11px]">go-music-api 服务端地址</p>
          </div>
        </div>
        <div class="flex gap-2">
          <input
            placeholder="请输入服务端地址"
            v-model="softwareCnf.serverAddr"
            @keyup.enter="saveAddr"
            class="flex-1 rounded-xl border border-[#39393e] bg-[#25252a] pt-2.5 pr-3 pb-2.5 pl-3 text-[13px]"
          />
          <button class="set-btn-ghost" @click="testConn">
            <i-lucide-plug-zap />
            测试地址
          </button>
        </div>
      </div>

      <div class="rounded-2xl border border-[#2b2b2e] bg-[#121218] p-5">
        <div class="mb-4 flex items-center gap-3">
          <div
            class="flex h-9 w-9 items-center justify-center rounded-xl bg-[#20213f] text-[#6366f1]"
          >
            <i-lucide-cookie />
          </div>
          <div>
            <h2 class="set-text text-sm font-semibold">平台账号Cookie</h2>
            <p class="set-muted text-[11px]">用于访问需要登录的歌曲与歌单</p>
          </div>
        </div>

        <div class="mb-4 rounded-2xl bg-[#25252a] p-3">
          <div class="mb-2 flex items-center gap-3">
            <span
              class="flex h-6 w-6 items-center justify-center rounded-lg bg-[#482a2d] text-[10px] font-bold text-[#f87171]"
              >网</span
            >
            <span class="set-text text-sm font-medium">网易云音乐</span>
          </div>
          <div class="flex gap-3">
            <input
              placeholder="粘贴网易云 Cookie"
              v-model="wangYiCookie"
              class="set-input flex-1 font-mono text-xs"
            />
            <button
              class="set-btn-ghost"
              @click="openQrWin('网易云音乐', 'netease')"
            >
              <i-simple-icons-neteasecloudmusic />
              扫码
            </button>
          </div>
        </div>

        <div class="mb-4 rounded-2xl bg-[#25252a] p-3">
          <div class="mb-2 flex items-center gap-3">
            <span
              class="flex h-6 w-6 items-center justify-center rounded-lg bg-[#254032] text-[10px] font-bold text-[#4ade80]"
              >Q</span
            >
            <span class="set-text text-sm font-medium">QQ音乐</span>
          </div>
          <div class="flex gap-3">
            <input
              placeholder="粘贴QQ音乐 Cookie"
              v-model="qqCookie"
              class="set-input flex-1 font-mono text-xs"
            />
            <button class="set-btn-ghost" @click="openQrWin('QQ音乐', 'qq')">
              <i-bxl-qq />
              QQ扫码
            </button>
            <button class="set-btn-ghost" @click="openQrWin('微信', 'qq_wx')">
              <i-mingcute-wechat-line />
              微信扫码
            </button>
          </div>
        </div>

        <div class="rounded-2xl bg-[#25252a] p-3">
          <div class="mb-2 flex items-center gap-3">
            <span
              class="flex h-6 w-6 items-center justify-center rounded-lg bg-[#28344d] text-[10px] font-bold text-[#60a5fa]"
              >酷</span
            >
            <span class="set-text text-sm font-medium">酷狗音乐</span>
          </div>
          <div class="flex gap-3">
            <input
              v-model="kugouCookie"
              placeholder="粘贴酷狗音乐 Cookie"
              class="set-input flex-1 font-mono text-xs"
            />
            <button
              class="set-btn-ghost"
              @click="openQrWin('酷狗音乐', 'kugou')"
            >
              <i-ooui-qr-code />
              扫码
            </button>
          </div>
        </div>
      </div>

      <div class="rounded-2xl border border-[#2b2b2e] bg-[#121218] p-5">
        <div class="mb-4 flex items-center gap-3">
          <div
            class="flex h-9 w-9 items-center justify-center rounded-xl bg-[#20213f] text-[#6366f1]"
          >
            <i-lucide-server />
          </div>
          <div>
            <h2 class="set-text text-sm font-semibold">下载位置</h2>
            <p class="set-muted text-[11px]">歌曲下载到电脑上的位置</p>
          </div>
        </div>
        <div class="flex gap-2">
          <input
            placeholder="请输入歌曲保存位置"
            v-model="softwareCnf.downLocation"
            disabled
            class="flex-1 rounded-xl border border-[#39393e] bg-[#25252a] pt-2.5 pr-3 pb-2.5 pl-3 text-[13px]"
          />
          <button class="set-btn-ghost" @click="selectDir">选择下载目录</button>
        </div>
      </div>
    </div>
  </div>
  <!-- ========== 扫码 Dialog ========== -->
  <Teleport to="body">
    <Transition name="fade">
      <div
        v-if="qrDialog.visible"
        class="fixed inset-0 z-100 flex items-center justify-center p-4"
        style="background: rgba(0, 0, 0, 0.6); backdrop-filter: blur(8px)"
        @click.self="closeQrDialog"
      >
        <!-- 加了轻微边框和深色背景，并带一点微光阴影 -->
        <div
          class="qr-card w-full max-w-sm overflow-hidden"
          style="
            background: #16161c;
            border: 1px solid rgba(255, 255, 255, 0.1);
            border-radius: 16px;
            box-shadow: 0 20px 40px rgba(0, 0, 0, 0.5);
          "
        >
          <!-- 头部 -->
          <div
            class="flex items-center justify-between px-5 py-4"
            style="border-bottom: 1px solid rgba(255, 255, 255, 0.08)"
          >
            <h3 class="text-sm font-semibold" style="color: #e5e7eb">
              {{ qrDialog.platformLabel }} 扫码登录
            </h3>
            <button
              class="set-icon-btn"
              @click="closeQrDialog"
              style="color: #9ca3af"
            >
              <i-lucide-x class="w-4.5" />
            </button>
          </div>

          <!-- 内容区 -->
          <div class="flex flex-col items-center px-6 py-8 text-center">
            <!-- 加载中：用暗色背景代替突兀的白块 -->
            <div
              v-if="qrDialog.loading"
              class="flex h-48 w-48 items-center justify-center rounded-2xl"
              style="
                background: rgba(255, 255, 255, 0.04);
                border: 1px dashed rgba(255, 255, 255, 0.1);
              "
            >
              <i-lucide-loader-2 class="spin w-8 text-[#6366f1]" />
            </div>

            <!-- 二维码生成成功：白底 -->
            <div
              v-else-if="qrDialog.status !== 'error'"
              id="qrCanvasBox"
              class="flex h-48 w-48 items-center justify-center rounded-2xl bg-white p-2 shadow-lg"
            >
              <img :src="qrCodeContent" alt="1" />
            </div>

            <!-- 错误状态 -->
            <div
              v-else
              class="flex h-48 w-48 flex-col items-center justify-center gap-2 rounded-2xl"
              style="
                background: rgba(255, 255, 255, 0.04);
                border: 1px dashed rgba(255, 255, 255, 0.1);
              "
            >
              <i-lucide-qr-code />
              <span class="text-xs" style="color: #9ca3af">二维码加载失败</span>
            </div>

            <!-- 状态文字：调亮了颜色，保证可读性 -->
            <p
              class="mt-5 text-sm font-medium"
              :style="{ color: qrDialog.statusColor || '#e5e7eb' }"
            >
              {{ qrDialog.statusText }}
            </p>
            <p class="mt-1.5 text-[12px]" style="color: #9ca3af">
              请使用 {{ qrDialog.platformLabel }} App 扫描二维码
            </p>

            <button
              v-if="qrDialog.canRefresh"
              class="set-btn-ghost mt-5"
              @click="refreshQr"
              style="color: #e5e7eb; border-color: rgba(255, 255, 255, 0.15)"
            >
              <i-lucide-refresh-cw />
              重新获取二维码
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.set-btn-ghost {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 14px;
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.1);
  font-size: 13px;
  font-weight: 500;
  transition: all 0.2s;
}
.set-btn-ghost:hover {
  background: rgba(255, 255, 255, 0.1);
}
.spin {
  animation: spin 1s linear infinite;
}
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
.set-icon-btn {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: background 0.2s;
}
.set-icon-btn:hover {
  background: rgba(255, 255, 255, 0.08);
}

.set-input {
  background: #343439;
  border: 1px solid #48484b;
  border-radius: 10px;
  padding: 10px 12px;
  color: #636976;
  outline: none;
  transition: border-color 0.2s;
}

.set-input:focus {
  border-color: #6366f1;
}
</style>
