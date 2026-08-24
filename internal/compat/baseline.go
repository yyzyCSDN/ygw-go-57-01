package compat

import (
	"schemaregistry/internal/model"
)

// BaselineSource 提供某个 schema 当前应作为兼容性基准的版本。
type BaselineSource interface {
	LatestVersion(name string) (model.Version, bool)
}

// BaselineSnapshot 记录检查器最近一次使用的基准版本。
type BaselineSnapshot struct {
	Name    string
	Version model.Version
}
