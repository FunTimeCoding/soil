package lifetime_cache

func (c *Cache[V]) loadOrStore(key string) *entry[V] {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	result, okay := c.entries[key]

	if !okay {
		result = &entry[V]{}
		c.entries[key] = result
	}

	return result
}
