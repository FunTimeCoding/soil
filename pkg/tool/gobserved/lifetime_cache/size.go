package lifetime_cache

func (c *Cache[V]) Size() int {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return len(c.entries)
}
