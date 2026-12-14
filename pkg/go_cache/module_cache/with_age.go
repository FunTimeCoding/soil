package module_cache

import "time"

func (c *Cache) WithAge(d time.Duration) *Cache {
	c.age = d

	return c
}
