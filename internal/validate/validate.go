package validate

import (
	"fmt"

	"schemaregistry/internal/cache"
	"schemaregistry/internal/model"
	"schemaregistry/internal/ref"
)

// Validator 按 schema 校验数据，并缓存校验结果。
type Validator struct {
	resolver *ref.Resolver
	pool     *SessionPool
	cache    *cache.ValidateCache
}

// NewValidator 构造校验器。
func NewValidator(resolver *ref.Resolver, cache *cache.ValidateCache) *Validator {
	return &Validator{
		resolver: resolver,
		pool:     NewSessionPool(64),
		cache:    cache,
	}
}

// Validate 校验一份数据文档；命中缓存时直接返回缓存结论。
func (v *Validator) Validate(version model.Version, doc map[string]any) (model.ValidationResult, error) {
	key := v.cache.Key(version.Name, version.Number, cache.HashDoc(doc))
	if cached, ok := v.cache.Get(key); ok && cached != nil {
		return *cached, nil
	}
	v.pool.Reclaim()
	session, err := v.pool.Acquire()
	if err != nil {
		return model.ValidationResult{}, err
	}

	var issues []string
	for _, field := range version.RefFields() {
		if !v.resolver.IsRegistered(field.RefName()) {
			issues = append(issues, fmt.Sprintf("ref schema %s is not registered", field.RefName()))
		}
	}
	targets := v.resolver.TargetsFor(version.Name)
	issues = append(issues, ValidateValues(version, doc, targets, v.resolver, 0)...)
	if len(issues) > 0 {
		session.Close()
	}

	result := model.ValidationResult{
		Valid:   len(issues) == 0,
		Errors:  issues,
		Schema:  version.Name,
		Version: version.Number,
	}
	v.cache.Set(key, &result)
	return result, nil
}

// PoolStatus 返回校验器句柄池状态。
func (v *Validator) PoolStatus() HandleStatus {
	return v.pool.Status()
}

// CacheSize 返回校验缓存条目数。
func (v *Validator) CacheSize() int {
	return v.cache.Size()
}
