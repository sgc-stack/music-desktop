package menus

import (
	"context"
	"log"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func GenMenu(app *application.App) {
	menu := app.Menu.New()

	if runtime.GOOS == "darwin" {
		menu.AddRole(application.AppMenu)
	}

	help := menu.AddSubmenu("帮助")

	help.Add("项目GitHub").OnClick(func(ctx *application.Context) {
		url := "https://github.com/sgc-stack/music-desktop"
		err := app.Browser.OpenURL(url)
		if err != nil {
			app.Logger.Error("打开链接失败", "err", err)
			app.Dialog.Error().SetMessage("无法打开网页").Show()
		}
	})

	help.Add("检查更新…").OnClick(func(ctx *application.Context) {
		go func() {
			if err := app.Updater.CheckAndInstall(context.Background()); err != nil {
				// 这里可以添加日志或用户提示
				log.Printf("检查更新失败: %v", err)
			}
		}()
	})

	// 关键步骤：将菜单应用到 App
	app.Menu.Set(menu)
}
