package main

import (
	"time"

	"schemaregistry/internal/registry"
)

// Config 保存服务启动配置。
type Config struct {
	Addr   string
	WebDir string
}

// App 聚合注册中心服务所需的全部组件。
type App struct {
	reg       *registry.Registry
	config    Config
	startedAt int64
}

// NewApp 构造应用实例。
func NewApp(config Config) *App {
	return &App{
		reg:       registry.New(nil),
		config:    config,
		startedAt: time.Now().Unix(),
	}
}

// Registry 返回应用持有的注册中心。
func (a *App) Registry() *registry.Registry {
	return a.reg
}

// Uptime 返回服务启动以来的秒数。
func (a *App) Uptime() int64 {
	return time.Now().Unix() - a.startedAt
}
