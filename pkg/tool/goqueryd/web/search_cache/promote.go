package search_cache

func (c *Cache) promote(key string) {
	c.forget(key)
	c.order = append(c.order, key)
}
