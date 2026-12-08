<div align="center">
  <!-- LOGO 占位符，已替换为你的真实图片路径 -->
  <img src="https://github.com/sgc-stack/music-desktop/blob/main/build/appicon.png?raw=true" alt="Go Music Desktop Logo" width="120" height="120" style="border-radius: 24px; box-shadow: 0 4px 12px rgba(0,0,0,0.15);" />
  <h1>Go Music Desktop</h1>
  <p><b>✨ 一款基于 Wails v3 + Vue 3 构建的极简跨平台桌面音乐播放器 ✨</b></p>

  <!-- 徽章 (Badges) -->
  <p>
    <img src="https://img.shields.io/badge/Wails-v3-DF2B2B?style=flat-square&logo=go" alt="Wails" />
    <img src="https://img.shields.io/badge/Vue-3.x-42b883?style=flat-square&logo=vue.js" alt="Vue3" />
    <img src="https://img.shields.io/badge/TypeScript-5.x-3178C6?style=flat-square&logo=typescript" alt="TypeScript" />
    <img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat-square&logo=go" alt="Go" />
    <img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="License" />
  </p>

  <p>
    <a href="#-简介">简介</a> •
    <a href="#-核心特性">特性</a> •
    <a href="#-技术栈">技术栈</a> •
    <a href="#-快速开始">快速开始</a> •
    <a href="#-免责声明">免责声明</a>
  </p>
</div>

---

## 📖 简介 (Introduction)

**Go Music Desktop** 是一款轻量级、高颜值的跨平台桌面音乐播放器。它通过底层的 [go-music-api](https://github.com/guohuiyuan/go-music-api) 服务，为你提供统一、纯净、极致的无广告听歌体验。

告别臃肿的官方客户端，享受原生的极简 UI 设计与丝滑流畅的过渡动画。

## ✨ 核心特性 (Features)

- 🎨 **现代化极简 UI**：暗黑模式优先的 UI 设计，顺滑的过渡动画，支持全屏沉浸式体验。
- 🚀 **多平台聚合搜索**：底层依托 `go-music-api`，聚合网易云、QQ音乐、酷狗等平台资源。
- 🔄 **智能音源切换**：当当前平台版权受限时，一键无缝切换至其他平台的同首歌曲。
- 🎧 **完美音质支持**：支持标准、无损甚至 Hi-Res 音质播放（取决于您的账号权限）。
- 📥 **本地下载管理**：直接将受保护的音频流安全下载并解密至本地目录。
- 📝 **全功能播放控制**：包含播放/暂停、上下曲、进度条拖拽、垂直音量控制及静音功能。
- 🔐 **扫码登录**：在设置页直接通过二维码扫码登录各大平台，自动保存 Cookie。

## 🛠️ 技术栈 (Tech Stack)

| 分类 | 技术 |
| :--- | :--- |
| **前端框架** | [Vue 3](https://vuejs.org/) (Composition API) + [TypeScript](https://www.typescriptlang.org/) |
| **样式与图标** | [Tailwind CSS](https://tailwindcss.com/) + [Iconify](https://iconify.design/) |
| **桌面端框架** | [Wails v3](https://v3.wails.io/) (基于 Go 的高性能跨平台框架) |
| **状态管理** | [Pinia](https://pinia.vuejs.org/) |

## 📦 快速开始 (Getting Started)

### 1. 环境要求
- [Go](https://go.dev/dl/) `1.26` 或更高版本
- [Node.js](https://nodejs.org/) `18.x` 或更高版本
- Wails v3 CLI (执行 `go install github.com/wailsapp/wails/v3/cmd/wails3@latest` 安装)

⚠️ 免责声明 (Disclaimer)

> [!WARNING]
请仔细阅读以下条款，使用本软件即代表您同意以下声明：

1. 工具中立：本软件（Go Music Desktop）是一个完全开源、免费的第三方客户端工具。不内置、不托管、不传播任何受版权保护的音频文件内容。
2. 数据流向：软件内提供的所有搜索、播放及下载功能，均仅作为技术通道。音频数据流由用户自行配置的第三方接口或官方平台提供，并直接传输至用户本地设备。
3. 版权责任：本软件不破解任何平台的加密协议，下载功能仅供用户对已获授权（如已购买 VIP）的合法内容进行本地备份。用户需自行承担因下载、传播未经授权内容而产生的法律责任。
4. 仅供学习和技术交流使用。下载的音乐资源请在 24 小时内删除。
