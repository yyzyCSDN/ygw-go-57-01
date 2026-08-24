package ref

import (
	"errors"
	"fmt"
	"sync"

	"schemaregistry/internal/cycle"
	"schemaregistry/internal/model"
)

// ErrUnknownSchema 表示引用目标 schema 尚未注册任何版本。
var ErrUnknownSchema = errors.New("unknown schema")

// ErrUnknownVersion 表示引用目标 schema 未注册所声明的具体版本。
var ErrUnknownVersion = errors.New("unknown schema version")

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
	source   Source
	index    map[string]map[string]refEntry
	referrers map[string]map[string]bool
	detector *cycle.Detector
	mu       sync.RWMutex
}

// NewResolver 构造引用解析器。
func NewResolver(source Source) *Resolver {
	return &Resolver{
		source:     source,
		index:      make(map[string]map[string]refEntry),
		referrers:  make(map[string]map[string]bool),
		detector:   cycle.NewDetector(16),
	}
}

// Resolve 解析版本声明中的全部引用字段；任一引用目标未注册时返回错误，
// 绝不合成指向未注册 schema 的回退目标，以免引用指向错误版本。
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
	registered := r.registeredVersions(refName)
	if len(registered) == 0 {
		return model.RefTarget{}, fmt.Errorf("%s: %w", refName, ErrUnknownSchema)
	}
	if refVersion > 0 {
		for _, v := range registered {
			if v.Number == refVersion {
				return model.RefTarget{Name: refName, Version: v.Number}, nil
			}
		}
		return model.RefTarget{}, fmt.Errorf("%s@%d: %w", refName, refVersion, ErrUnknownVersion)
	}
	latest, _ := model.LatestVersion(registered)
	return model.RefTarget{Name: refName, Version: latest.Number}, nil
}

// registeredVersions 返回目标 schema 状态为 registered 的版本副本，
// 避免在解析过程中就地改写源切片导致后续元素被覆盖。
func (r *Resolver) registeredVersions(refName string) []model.Version {
	var out []model.Version
	for _, v := range r.source.Versions(refName) {
		if v.State == model.Registered {
			out = append(out, v)
		}
	}
	return out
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
