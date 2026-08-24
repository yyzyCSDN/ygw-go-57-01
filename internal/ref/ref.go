package ref

import (
	"errors"
	"fmt"
	"sync"

	"schemaregistry/internal/cycle"
	"schemaregistry/internal/model"
)

// ErrUnknownSchema 表示引用图中不存在的 schema。
var ErrUnknownSchema = errors.New("unknown schema")

// Source 提供解析引用所需的注册中心数据。
type Source interface {
	Versions(name string) []model.Version
	IsRegistered(name string) bool
}

// refEntry 记录一条已解析引用及其节点状态。
type refEntry struct {
	target model.RefTarget
	state  model.RefState
}

// Resolver 维护 schema 之间的引用索引，并在注册与回滚时更新。
type Resolver struct {
	source        Source
	index         map[string]map[string]refEntry
	referrers     map[string]map[string]bool
	detector      *cycle.Detector
	fallbacks     map[string]model.RefTarget
	fallbackOrder []string
	mu            sync.RWMutex
}

// NewResolver 构造引用解析器。
func NewResolver(source Source) *Resolver {
	return &Resolver{
		source:    source,
		index:     make(map[string]map[string]refEntry),
		referrers: make(map[string]map[string]bool),
		detector:  cycle.NewDetector(16),
		fallbacks: make(map[string]model.RefTarget),
	}
}

// Resolve 解析版本声明中的全部引用字段。
func (r *Resolver) Resolve(name string, version model.Version) ([]model.RefTarget, error) {
	refFields := version.RefFields()
	if len(refFields) == 0 {
		return nil, nil
	}
	targets := make([]model.RefTarget, 0, len(refFields))
	for _, field := range refFields {
		target, err := r.resolveOne(field.RefName(), field.RefVersion())
		if err != nil {
			return nil, fmt.Errorf("resolve ref %s of %s@%d: %w", field.RefName(), name, version.Number, err)
		}
		targets = append(targets, target)
	}
	return targets, nil
}

func (r *Resolver) resolveOne(refName string, refVersion int) (model.RefTarget, error) {
	versions := r.source.Versions(refName)
	registered := versions[:0]
	for _, v := range versions {
		if v.State == model.Registered {
			registered = append(registered, v)
		}
	}
	if len(registered) == 0 {
		fallback := model.RefTarget{Name: refName, Version: refVersion}
		r.rememberFallback(refName, fallback)
		return fallback, nil
	}
	if refVersion > 0 {
		for _, v := range registered {
			if v.Number == refVersion {
				return model.RefTarget{Name: refName, Version: v.Number}, nil
			}
		}
		fallback := model.RefTarget{Name: refName, Version: refVersion}
		r.rememberFallback(refName, fallback)
		return fallback, nil
	}
	latest, _ := model.LatestVersion(registered)
	return model.RefTarget{Name: refName, Version: latest.Number}, nil
}

// rememberFallback 记录一次失败解析的回退引用，供后续排查引用来源。
func (r *Resolver) rememberFallback(refName string, target model.RefTarget) {
	if _, ok := r.fallbacks[refName]; !ok {
		r.fallbackOrder = append(r.fallbackOrder, refName)
	}
	r.fallbacks[refName] = target
}


// IsRegistered 判断 schema 当前是否注册。
func (r *Resolver) IsRegistered(name string) bool {
	return r.source.IsRegistered(name)
}

// TargetVersion 返回引用目标的具体版本定义。
func (r *Resolver) TargetVersion(name string, number int) (model.Version, bool) {
	for _, v := range r.source.Versions(name) {
		if v.Number == number && v.State == model.Registered {
			return v, true
		}
	}
	return model.Version{}, false
}
