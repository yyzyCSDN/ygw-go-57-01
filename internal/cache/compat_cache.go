package cache

import "schemaregistry/internal/model"

// CompatCache 缓存兼容性检查结论，注册变更时必须失效。
type CompatCache struct {
	inner *Cache
}

// NewCompatCache 构造兼容性结论缓存。
func NewCompatCache() *CompatCache {
	return &CompatCache{inner: NewCache(128)}
}

// Key 生成兼容性缓存的键。
func (c *CompatCache) Key(schema string, number int, mode model.CompatMode) string {
	return compatKey(schema, number, mode)
}

// Get 返回缓存的兼容性结论。
func (c *CompatCache) Get(key string) (model.CompatResult, bool) {
	value, ok := c.inner.Get(key)
	if !ok {
		return model.CompatResult{}, false
	}
	result, _ := value.(model.CompatResult)
	return result, true
}

// Set 写入兼容性结论。
func (c *CompatCache) Set(key string, result model.CompatResult) {
	c.inner.Set(key, result)
}

// Invalidate 删除指定 schema 的全部兼容性缓存。
// 键形如 compat:<schema>|<hash>，按 schema 前缀删除即可整组失效，
// 保证下一次检查重新计算并返回最新结论。
func (c *CompatCache) Invalidate(schema string) {
	c.inner.DeletePrefix("compat:" + schema + "|")
}

// InvalidateAll 清空全部兼容性缓存。
func (c *CompatCache) InvalidateAll() {
	c.inner.Clear()
}

// Size 返回缓存条目数量。
func (c *CompatCache) Size() int {
	return c.inner.Len()
}
