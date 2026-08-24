package registry

import (
	"fmt"

	"schemaregistry/internal/compat"
	"schemaregistry/internal/model"
	"schemaregistry/internal/notify"
	"schemaregistry/internal/ref"
	"schemaregistry/internal/validate"
)

// baselineSource 让兼容性检查器读取注册中心的最新版本。
type baselineSource struct {
	r *Registry
}

func (s baselineSource) LatestVersion(name string) (model.Version, bool) {
	return s.r.latestRegistered(name)
}

// refSource 让引用解析器读取注册中心的版本数据。
type refSource struct {
	r *Registry
}

func (s refSource) Versions(name string) []model.Version {
	return s.r.versionsOf(name)
}

func (s refSource) IsRegistered(name string) bool {
	_, ok := s.r.latestRegistered(name)
	return ok
}

// Schemas 返回全部 schema 元信息。
func (r *Registry) Schemas() []model.Schema {
	r.mu.Lock()
	defer r.mu.Unlock()
	names := r.allNames()
	out := make([]model.Schema, 0, len(names))
	for _, name := range names {
		versions := r.versionsOf(name)
		description := fmt.Sprintf("%d version(s)", len(versions))
		createdAt := int64(0)
		for _, version := range versions {
			if version.CreatedAt > createdAt {
				createdAt = version.CreatedAt
			}
		}
		out = append(out, model.Schema{Name: name, Description: description, CreatedAt: createdAt})
	}
	return out
}

// Versions 返回某个 schema 的全部版本副本。
func (r *Registry) Versions(name string) []model.Version {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.versionsOf(name)
}

// LatestVersion 返回某个 schema 最新已注册版本。
func (r *Registry) LatestVersion(name string) (model.Version, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.latestRegistered(name)
}

// IsRegistered 判断 schema 是否有已注册版本。
func (r *Registry) IsRegistered(name string) bool {
	_, ok := r.LatestVersion(name)
	return ok
}

// RefTargets 返回某个 schema 当前解析到的引用目标。
func (r *Registry) RefTargets(name string) []model.RefTarget {
	return r.resolver.TargetsFor(name)
}

// RefStateOf 返回某条引用的节点状态。
func (r *Registry) RefStateOf(schema, refName string) (model.RefState, bool) {
	return r.resolver.RefStateOf(schema, refName)
}

// Resolver 返回内部引用解析器。
func (r *Registry) Resolver() *ref.Resolver {
	return r.resolver
}

// Notifier 返回内部事件通知器。
func (r *Registry) Notifier() *notify.Notifier {
	return r.notifier
}

// CompatBaselines 返回兼容性检查器当前基准快照。
// 基准始终取各 schema 最新已注册版本，与兼容性检查实际使用的基准保持一致。
func (r *Registry) CompatBaselines() []compat.BaselineSnapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.compat.Snapshot(r.allNames())
}

// HandleOpenCount 返回当前未关闭的校验句柄数量。
func (r *Registry) HandleOpenCount() int {
	return r.HandleStatus().Open
}

// HandleStatus 返回校验句柄池状态。
func (r *Registry) HandleStatus() validate.HandleStatus {
	return r.validator.PoolStatus()
}

// CompatCacheSize 返回兼容性缓存条目数。
func (r *Registry) CompatCacheSize() int {
	return r.compatCache.Size()
}

// ValidateCacheSize 返回校验缓存条目数。
func (r *Registry) ValidateCacheSize() int {
	return r.validator.CacheSize()
}

// Events 返回已提交的通知事件。
func (r *Registry) Events() []model.Event {
	return r.notifier.Events()
}

// Names 返回已知 schema 名称。
func (r *Registry) Names() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.allNames()
}
