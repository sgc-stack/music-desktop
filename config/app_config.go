package config

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type AppConfig struct {
	ServerAddr   string `json:"serverAddr"`
	DownLocation string `json:"downLocation"`
}

func NewAppConfig() *AppConfig {
	return &AppConfig{}
}

// ServiceStartup 实现 ServiceStartup 接口，Wails 启动时会自动调用
func (ac *AppConfig) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {

	// 在这里调用你的方法
	if err := ac.LoadConfig(); err != nil {
		return fmt.Errorf("加载配置失败: %w", err)
	}
	return nil
}

func (ac *AppConfig) SetDownLocation(downLocation string) error {
	path, err := getConfigPath()
	if err != nil {
		return err
	}
	ac.DownLocation = downLocation
	data, _ := json.MarshalIndent(ac, "", "  ")
	return os.WriteFile(path, data, 0644)
}

func (ac *AppConfig) SetServerAddr(address string) error {

	path, err := getConfigPath()
	if err != nil {
		return err
	}
	ac.ServerAddr = address
	data, _ := json.MarshalIndent(ac, "", "  ")
	return os.WriteFile(path, data, 0644)
}

func (ac *AppConfig) GetServerAddr() (string, error) {
	addr := ac.ServerAddr

	return addr, nil
}

func (ac *AppConfig) GetDownLocation() (string, error) {
	addr := ac.DownLocation
	return addr, nil
}

func getConfigPath() (string, error) {
	baseDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	appDir := filepath.Join(baseDir, "go-music-desktop")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return "", err
	}
	return filepath.Join(appDir, "config.json"), nil
}

func (ac *AppConfig) LoadConfig() error {
	path, err := getConfigPath()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			ac.ServerAddr = ""
			return nil
		}
		return err
	}
	var cfg AppConfig
	_ = json.Unmarshal(data, &cfg)
	ac.ServerAddr = cfg.ServerAddr
	ac.DownLocation = cfg.DownLocation
	return nil
}
