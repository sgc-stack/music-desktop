package utils

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type DownloadService struct {
	ctx context.Context
}

func NewDownloadService() *DownloadService {
	return &DownloadService{}
}
func (d *DownloadService) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	d.ctx = ctx
	return nil
}

// StarDownload 开始下载
func (d *DownloadService) StarDownload(id, fileName, source, artist, savePath, httpUrl string) (string, error) {
	if savePath == "" {
		application.Get().Event.Emit("download:error", "请设置文件保存位置")
		return "", fmt.Errorf("下载位置不能为空")
	}
	if httpUrl == "" {
		application.Get().Event.Emit("download:error", "请设置服务器地址")
		return "", fmt.Errorf("服务器不能为空")
	}
	params := url.Values{}
	// 2. 添加参数 (Add 会追加，Set 会覆盖)
	params.Add("id", id)
	params.Add("source", source)
	params.Add("name", fileName)
	params.Add("artist", artist)
	params.Add("quality", "auto") // 同名字段会自动变成数组/切片形式
	// 3. 自动编码并生成查询字符串 (Encode 方法会自动处理中文编码和连接符)
	queryString := params.Encode()

	allUrl := fmt.Sprintf(httpUrl+"/api/v1/music/stream?%s", queryString)
	go func() {
		err := d.downloadWorker(allUrl, savePath, fileName)
		if err != nil {
			fmt.Print("报错了")
			// 发送失败事件给前端
			application.Get().Event.Emit("download:error", err.Error())
			return
		}
		application.Get().Event.Emit("download:success", "下载成功")
	}()
	return "下载已开始", nil
}

func (d *DownloadService) downloadWorker(allUrl string, savePath string, fileName string) error {
	resp, err := http.Get(allUrl)
	if err != nil {
		return fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%d,资源不存在，请更换其它源", resp.StatusCode)
	}

	ext := ".mp3"

	// 优先尝试从 Content-Disposition 获取
	contentDisposition := resp.Header.Get("Content-Disposition")
	if strings.Contains(contentDisposition, "filename=") {
		// 解析 filename="xxx.mp3"
		parts := strings.Split(contentDisposition, "filename=")
		if len(parts) > 1 {
			fileNameFromHeader := strings.Trim(parts[1], `"' `)
			realExt := filepath.Ext(fileNameFromHeader)
			if realExt != "" {
				ext = realExt
			}
		}
	} else {
		// 如果没有 disposition，根据 Content-Type 判断
		contentType := resp.Header.Get("Content-Type")
		switch {
		case strings.Contains(contentType, "mpeg"), strings.Contains(contentType, "mp3"):
			ext = ".mp3"
		case strings.Contains(contentType, "flac"):
			ext = ".flac"
		case strings.Contains(contentType, "mp4"), strings.Contains(contentType, "aac"):
			ext = ".m4a"
		case strings.Contains(contentType, "wav"):
			ext = ".wav"
		}
	}

	// 3. 拼接文件名和保存路径
	// 清理掉 songName 中可能包含的非法字符
	safeSongName := strings.NewReplacer("/", "_", "\\", "_", ":", "_", "*", "_").Replace(fileName)
	fileName = safeSongName + ext

	// 3. 创建本地文件
	out, err := os.Create(savePath + "/" + fileName)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer out.Close()

	// 4. 将网络数据流拷贝到本地文件
	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}
	return nil
}
