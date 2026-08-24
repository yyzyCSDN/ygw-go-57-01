package cache

import "schemaregistry/internal/model"

// ValidateCache 缓存数据校验结果。
type ValidateCache struct {
	inner *Cache
}

// NewValidateCache 构造校验结果缓存。
func NewValidateCache() *ValidateCache {
	return &ValidateCache{inner: NewCache(64)}
}

// Key 生成校验缓存的键。
func (c *ValidateCache) Key(schema string, number int, docHash uint64) string {
	return validateKey(schema, number, docHash)
}

// Get 返回缓存的校验结果；条目不存在时返回 false。
func (c *ValidateCache) Get(key string) (*model.ValidationResult, bool) {
	value, ok := c.inner.Get(key)
	if !ok {
		return nil, false
	}
	result, _ := value.(*model.ValidationResult)
	return result, true
}

// Set 写入校验结果。
func (c *ValidateCache) Set(key string, result *model.ValidationResult) {
	c.inner.Set(key, result)
}

// PurgeTombstones 清理校验缓存的淘汰墓碑。
func (c *ValidateCache) PurgeTombstones() {
	c.inner.PurgeTombstones()
}

// Size 返回缓存条目数量。
func (c *ValidateCache) Size() int {
	return c.inner.Len()
}
