package lifetime_cache

func (c *Cache[V]) forget(
	key string,
	e *entry[V],
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.entries[key] == e {
		delete(c.entries, key)
	}
}
