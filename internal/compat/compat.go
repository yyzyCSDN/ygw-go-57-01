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
	source    BaselineSource
	baselines map[string]model.Version
}

// NewChecker 构造兼容性检查器。
func NewChecker(source BaselineSource) *Checker {
	return &Checker{
		source:    source,
		baselines: make(map[string]model.Version),
	}
}

// CheckAgainstLatest 以该 schema 最新注册版本为基准检查候选版本。
func (c *Checker) CheckAgainstLatest(name string, candidate model.Version, mode model.CompatMode) (model.CompatResult, error) {
	if latest, ok := c.source.LatestVersion(name); ok {
		c.baselines[name] = latest
	}
	base, ok := c.baselines[name]
	if !ok {
		return model.CompatResult{}, fmt.Errorf("%s: %w", name, ErrNoBaseline)
	}
	return CheckPair(base, candidate, mode)
}

// ResetBaseline 清除某个 schema 的基准缓存，下一次检查会重新读取最新版本。
func (c *Checker) ResetBaseline(name string) {
	delete(c.baselines, name)
}

// Snapshot 返回全部已记录的基准版本快照。
func (c *Checker) Snapshot() []BaselineSnapshot {
	names := make([]string, 0, len(c.baselines))
	for name := range c.baselines {
		names = append(names, name)
	}
	// 排序保证输出稳定。
	for i := 1; i < len(names); i++ {
		for j := i; j > 0 && names[j] < names[j-1]; j-- {
			names[j], names[j-1] = names[j-1], names[j]
		}
	}
	out := make([]BaselineSnapshot, 0, len(names))
	for _, name := range names {
		out = append(out, BaselineSnapshot{Name: name, Version: c.baselines[name]})
	}
	return out
}
