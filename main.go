package main

import (
	"changeme/config"
	"changeme/menus"
	"changeme/services"
	"changeme/utils"
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS
var (
	lyricWindow    *application.WebviewWindow
	windowMu       sync.Mutex
	currentVersion = "dev"
)

func init() {
	// Register a custom event whose associated data type is string.
	// This is not required, but the binding generator will pick up registered events
	// and provide a strongly typed JS/TS API for them.
	application.RegisterEvent[string]("time")
}

// main function serves as the application's entry point. It initializes the application, creates a window,
// and starts a goroutine that emits a time-based event every second. It subsequently runs the application and
// logs any error that might occur.
func main() {

	// Create a new Wails application by providing the necessary options.
	// Variables 'Name' and 'Description' are for application metadata.
	// 'Assets' configures the asset server with the 'FS' variable pointing to the frontend files.
	// 'Bind' is a list of Go struct instances. The frontend has access to the methods of these instances.
	// 'Mac' options tailor the application when running an macOS.
	app := application.New(application.Options{
		Name:        "music-desktop",
		Description: "A demo of using raw HTML & CSS",
		Services: []application.Service{
			application.NewService(&GreetService{}),
			application.NewService(utils.NewParseLrcService()),
			application.NewService(config.NewAppConfig()),
			application.NewService(utils.NewQRService()),
			application.NewService(services.NewFetchQrStatusService()),
			application.NewService(utils.NewDownloadService()),
			application.NewService(utils.NewSelectFolder()),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})
	//注册播放音频的服务
	playService := application.NewService(services.NewPlayerService(app))
	app.RegisterService(playService)

	// Create a new window with the necessary options.
	// 'Title' is the title of the window.
	// 'Mac' options tailor the window when running on macOS.
	// 'BackgroundColour' is the background colour of the window.
	// 'URL' is the URL that will be loaded into the webview.
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Window 1",
		Name:  "主窗口",
		// Window sized to the golden ratio (1000 / 618 ≈ 1.618).
		Width:     1050,
		Frameless: true,
		Height:    752,
		MinHeight: 752,
		MinWidth:  1050,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
	})

	// 注册一个事件，用于在前端调用时打开歌词窗口
	app.Event.On("open-lyric-window", func(e *application.CustomEvent) {
		windowMu.Lock()
		defer windowMu.Unlock()
		// 1. 如果窗口已经存在，并且没有被关闭
		if lyricWindow != nil {
			// 将其显示出来（防止用户点了隐藏），并置顶
			if lyricWindow.IsVisible() {
				// true是显示出来
				lyricWindow.Hide()
			} else {
				lyricWindow.Show()
				lyricWindow.Focus()
			}

			return
		}

		const bottomMargin = 20 // 距离底部的边距

		// 获取主屏幕信息
		primaryScreen := app.Screen.GetPrimary()
		workArea := primaryScreen.WorkArea // 扣除菜单栏、Dock的可用区域

		// 计算位置：水平居中，垂直靠下
		posX := workArea.X + (workArea.Width-800)/2
		posY := workArea.Y + workArea.Height - 150 - bottomMargin
		// 2. 如果不存在，则创建一个新的透明歌词窗口
		lyricWindow = app.Window.NewWithOptions(application.WebviewWindowOptions{
			Title:           "桌面歌词",
			Name:            "桌面歌词",
			Width:           800,
			Height:          80,
			Frameless:       true,
			AlwaysOnTop:     true,
			InitialPosition: application.WindowXY,
			X:               posX,
			Y:               posY,
			BackgroundType:  application.BackgroundTypeTranslucent,
			URL:             "/#/lyric",
			Mac: application.MacWindow{
				// 核心：开启系统原生毛玻璃效果
				Backdrop: application.MacBackdropTranslucent,
				TitleBar: application.MacTitleBarHiddenInset,
			},
		})

		lyricWindow.OnWindowEvent(events.Common.WindowClosing, func(event *application.WindowEvent) {
			windowMu.Lock()
			lyricWindow = nil
			windowMu.Unlock()
		})
	})

	app.Event.On("setting-widnows", func(e *application.CustomEvent) {

		b, err := json.MarshalIndent(e.Data, "", "  ")
		if err != nil {
			panic(err)
		}
		fmt.Println(string(b))
	})

	app.Event.On("lw-lyric-window-ready", func(e *application.CustomEvent) {
		if lyricWin, ok := app.Window.GetByName("主窗口"); ok {
			lyricWin.EmitEvent("lyric-window-ready", e.Data)
		}
	})

	app.Event.On("player-lyrics-sync", func(e *application.CustomEvent) {
		if lyricWindow != nil {
			lyricWindow.EmitEvent("lw-player-lyrics-sync", e.Data)
		}
	})

	app.Event.On("player-time-sync", func(e *application.CustomEvent) {
		if lyricWindow != nil {
			lyricWindow.EmitEvent("lw-player-time-sync", e.Data)
		}
	})

	// Create a goroutine that emits an event containing the current time every second.
	// The frontend can listen to this event and update the UI accordingly.
	go func() {
		for {
			now := time.Now().Format(time.RFC1123)
			app.Event.Emit("time", now)
			time.Sleep(time.Second)
		}
	}()

	menus.GenMenu(app)

	gh, err := github.New(github.Config{
		Repository:    "sgc-stack/music-desktop", // 例如 "myorg/myapp"
		ChecksumAsset: "SHA256SUMS",              // 可选，用于校验文件完整性
	})
	if err != nil {
		log.Fatalf("github.New: %v", err)
	}

	if err := app.Updater.Init(updater.Config{
		CurrentVersion: currentVersion,
		Providers:      []updater.Provider{gh}, // 把上面配好的 GitHub 源放进这里
	}); err != nil {
		log.Fatalf("Updater.Init: %v", err)
	}

	// Run the application. This blocks until the application has been exited.
	err = app.Run()

	// If an error occurred while running the application, log it and exit.
	if err != nil {
		log.Fatal(err)
	}
}
