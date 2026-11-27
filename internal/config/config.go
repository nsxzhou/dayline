// Package config 读写应用设置。
//
// 设置不进库：库要能被单独复制和迁移，设置跟着这台机器走。
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// ErrNoLibrary 表示设置里没有库位置。
var ErrNoLibrary = errors.New("config: 没有库位置")

// Config 是用户数据目录下的配置。
type Config struct {
	// Library 是库目录的绝对路径；空表示还没选过，用默认位置。
	Library string `json:"library"`
	// Language 是界面语言；空表示跟随系统。
	Language string `json:"language,omitempty"`
	// TimeFormat 是 "24" 或 "12"；空按 24 小时。
	TimeFormat string `json:"timeFormat,omitempty"`
	// LastExportUnix 是上次成功导出的 Unix 毫秒；0 表示从未导出。
	LastExportUnix int64 `json:"lastExport,omitempty"`
	// EdgeSide 是边缘胶囊停靠侧："right"（默认）或 "left"。
	EdgeSide string `json:"edgeSide,omitempty"`
	// EdgeYRatio 是边缘胶囊在工作区垂直可移动范围内的相对比例（0..1）；nil 表示默认 1/3 处。
	EdgeYRatio *float64 `json:"edgeYRatio,omitempty"`
	// EdgeDisplayID 是边缘胶囊锚定的显示器 ID；0 表示使用主显示器。
	EdgeDisplayID int64 `json:"edgeDisplayId,omitempty"`
}

// Load 读取配置；文件不存在不是错误，返回零值。
//
// 文件损坏是错误：不要静默回到默认库，那会让用户以为数据丢了。
func Load(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("config: 读取 %s: %w", path, err)
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return Config{}, fmt.Errorf("config: %s 不是有效的 JSON: %w", path, err)
	}
	return c, nil
}

// Save 原子地写入配置：先写临时文件，再改名。
func (c Config) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("config: 创建目录: %w", err)
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("config: 编码: %w", err)
	}
	b = append(b, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-*")
	if err != nil {
		return fmt.Errorf("config: 写临时文件: %w", err)
	}
	name := tmp.Name()
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		os.Remove(name)
		return fmt.Errorf("config: 写 %s: %w", name, err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return fmt.Errorf("config: 关闭 %s: %w", name, err)
	}
	if err := os.Rename(name, path); err != nil {
		os.Remove(name)
		return fmt.Errorf("config: 替换 %s: %w", path, err)
	}
	return nil
}
