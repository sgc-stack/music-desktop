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

	// 添加 Help 菜单角色
	menu.AddRole(application.HelpMenu)

	// 获取 Help 的子菜单并添加自定义项
	helpSubmenu := menu.FindByRole(application.HelpMenu).GetSubmenu()
	helpSubmenu.Add("检查更新…").OnClick(func(ctx *application.Context) {
		// 确保 app.Updater 已初始化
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
