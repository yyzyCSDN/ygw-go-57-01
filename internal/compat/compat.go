package compat

import (
	"errors"
	"fmt"

	"schemaregistry/internal/model"
)

// ErrNoBaseline 表示 schema 还没有可作为基准的已注册版本。
var ErrNoBaseline = errors.New("no registered baseline version")

// Checker 负责在注册流程中执行兼容性检查。
type Checker struct {
	source BaselineSource
}

// NewChecker 构造兼容性检查器。
func NewChecker(source BaselineSource) *Checker {
	return &Checker{source: source}
}

// CheckAgainstLatest 以 schema 当前最新的已注册版本作为基准检查候选版本。
// 基准永远取最新已注册版本，不做任何缓存或冻结，因此不兼容的变更一定能被检出。
func (c *Checker) CheckAgainstLatest(name string, candidate model.Version, mode model.CompatMode) (model.CompatResult, error) {
	latest, ok := c.source.LatestVersion(name)
	if !ok {
		return model.CompatResult{}, fmt.Errorf("%s: %w", name, ErrNoBaseline)
	}
	return CheckPair(latest, candidate, mode)
}

// Snapshot 返回各 schema 当前最新已注册版本的基准快照。
// 基准始终反映注册中心的最新状态，保证状态接口看到的基准与检查实际使用的基准一致。
func (c *Checker) Snapshot(names []string) []BaselineSnapshot {
	out := make([]BaselineSnapshot, 0, len(names))
	for _, name := range names {
		latest, ok := c.source.LatestVersion(name)
		if !ok {
			continue
		}
		out = append(out, BaselineSnapshot{Name: name, Version: latest})
	}
	return out
}
