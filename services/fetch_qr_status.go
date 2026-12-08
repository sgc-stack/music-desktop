package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type FetchQrStatusService struct {
}

func NewFetchQrStatusService() *FetchQrStatusService {
	return &FetchQrStatusService{}
}

type QrLoginResult struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data QrData `json:"data"`
}
type QrData struct {
	Source  string  `json:"source"`
	Key     string  `json:"key"`
	Status  string  `json:"status"`
	Cookie  string  `json:"cookie"`
	Message string  `json:"message"`
	Extra   QrExtra `json:"extra"`
}

type QrExtra struct {
	Code string `json:"code"`
}

func (s *FetchQrStatusService) FetchQrStatus(url string) (*QrLoginResult, error) {
	fmt.Println("url:" + url)
	req, err := http.NewRequestWithContext(context.Background(), "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("build request err: %w", err)
	}

	client := &http.Client{
		Transport: &http.Transport{
			MaxIdleConns:       10,
			IdleConnTimeout:    30 * time.Second,
			DisableCompression: false,
		},
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request err: %w", err)
	}
	defer resp.Body.Close()

	// 读取全部原始内容
	bodyRaw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body err: %w", err)
	}

	// 打印原始响应
	fmt.Println("===== raw response body =====")
	fmt.Println(string(bodyRaw))
	fmt.Println("============================")

	// 把读过的内容重新塞回去，给 json 解码器继续用
	resp.Body = io.NopCloser(bytes.NewBuffer(bodyRaw))

	var res QrLoginResult
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, fmt.Errorf("decode json err: %w", err)
	}

	fmt.Printf("%+v\n", res)

	return &res, nil
}
