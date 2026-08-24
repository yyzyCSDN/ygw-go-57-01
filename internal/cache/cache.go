package cache

// Cache 是最简 FIFO 淘汰缓存，条目按写入顺序淘汰。
type Cache struct {
	entries map[string]any
	order   []string
	max     int
}

// NewCache 构造容量为 max 的缓存。
func NewCache(max int) *Cache {
	if max <= 0 {
		max = 16
	}
	return &Cache{
		entries: make(map[string]any),
		max:     max,
	}
}

// Get 返回缓存条目；条目被淘汰或不存在时返回 false。
func (c *Cache) Get(key string) (any, bool) {
	value, ok := c.entries[key]
	if !ok || value == nil {
		return nil, false
	}
	return value, true
}

// Set 写入缓存条目，超出容量时淘汰最旧条目。
func (c *Cache) Set(key string, value any) {
	if _, exists := c.entries[key]; !exists {
		c.order = append(c.order, key)
	}
	c.entries[key] = value
	if len(c.entries) > c.max {
		c.EvictOldest()
	}
}

// EvictOldest 淘汰最旧的缓存条目。
func (c *Cache) EvictOldest() {
	if len(c.order) == 0 {
		return
	}
	oldest := c.order[0]
	c.order = c.order[1:]
	delete(c.entries, oldest)
}

// DeletePrefix 删除键以 prefix 开头的全部条目。
func (c *Cache) DeletePrefix(prefix string) {
	for key := range c.entries {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			delete(c.entries, key)
		}
	}
	kept := c.order[:0]
	for _, key := range c.order {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			continue
		}
		kept = append(kept, key)
	}
	c.order = kept
}

// Clear 清空全部缓存条目。
func (c *Cache) Clear() {
	c.entries = make(map[string]any)
	c.order = nil
}

// Len 返回当前缓存条目数量。
func (c *Cache) Len() int {
	return len(c.entries)
}
