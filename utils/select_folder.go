package utils

import "github.com/wailsapp/wails/v3/pkg/application"

type SelectFolder struct{}

func NewSelectFolder() *SelectFolder {
	return &SelectFolder{}
}

func (d *SelectFolder) SelectDownloadFolder() (string, error) {
	// 假设你可以获取到 app 实例，或者直接使用全局的 application.Get()
	app := application.Get()

	path, err := app.Dialog.OpenFile().
		SetTitle("请选择下载目录").        // 设置对话框标题
		CanChooseDirectories(true). // 允许选择目录
		CanChooseFiles(false).      // 禁止选择文件
		PromptForSingleSelection()  // 只允许单选

	if err != nil {
		// 用户取消或发生错误
		return "", err
	}

	// 如果 path 为空字符串，也代表用户取消了选择
	if path == "" {
		return "", nil
	}

	return path, nil
}
