package module_cache

func (c *Cache) TrimmedBytes() int64 {
	return c.trimmed.Load()
}
