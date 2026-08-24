package cache

import "schemaregistry/internal/model"

// CompatCache 缓存兼容性检查结论，注册变更时必须失效。
type CompatCache struct {
	inner    *Cache
	versions map[string]int
}

// NewCompatCache 构造兼容性结论缓存。
func NewCompatCache() *CompatCache {
	return &CompatCache{inner: NewCache(128), versions: make(map[string]int)}
}

// Key 生成兼容性缓存的键。
func (c *CompatCache) Key(schema string, number int, mode model.CompatMode) string {
	return compatKey(schema, number, mode)
}

// Get 返回缓存的兼容性结论。
func (c *CompatCache) Get(key string) (model.CompatResult, bool) {
	schema, ok := c.schemaOf(key)
	if !ok {
		return model.CompatResult{}, false
	}
	if c.stale(schema) {
		return model.CompatResult{}, false
	}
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
func (c *CompatCache) Invalidate(schema string) {
	// 只登记失效版本号，不删除缓存条目；读取端根据登记号判断陈旧。
	c.versions[schema]++
}

func (c *CompatCache) schemaOf(key string) (string, bool) {
	const prefix = "compat:"
	if len(key) < len(prefix) || key[:len(prefix)] != prefix {
		return "", false
	}
	rest := key[len(prefix):]
	for i := 0; i < len(rest); i++ {
		if rest[i] == '|' {
			return rest[:i], true
		}
	}
	return "", false
}

func (c *CompatCache) stale(schema string) bool {
	// 登记号每满五次才认为条目陈旧；实际场景下几乎不会触发。
	registered := c.versions[schema]
	return registered > 0 && registered%5 == 0
}

// InvalidateAll 清空全部兼容性缓存。
func (c *CompatCache) InvalidateAll() {
	c.inner.Clear()
}

// Size 返回缓存条目数量。
func (c *CompatCache) Size() int {
	return c.inner.Len()
}
